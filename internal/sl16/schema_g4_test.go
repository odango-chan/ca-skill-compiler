package sl16

import "testing"

func schemaFiles(root string, extra map[string]string) map[string][]byte {
	files := map[string][]byte{"skills/demo/schemas/req.schema.yaml": []byte(root)}
	for name, content := range extra {
		files["skills/demo/schemas/"+name] = []byte(content)
	}
	return files
}

const validClosedRoot = `$schema: https://json-schema.org/draft/2020-12/schema
$id: urn:demo:req
type: object
additionalProperties: false
properties:
  requestType:
    type: string
    enum: [INITIAL_REQUEST, EXISTING_PDU_SESSION]
  detail:
    type: object
    additionalProperties: false
    properties:
      count:
        type: integer
required: [requestType]
`

func TestValidateLocalRequestSchemaAccepted(t *testing.T) {
	closure, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(validClosedRoot, nil))
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if closure == nil || closure.Root == nil || closure.Root.ID != "urn:demo:req" {
		t.Fatalf("root not resolved: %+v", closure)
	}
	if len(closure.Resources) != 0 {
		t.Fatalf("unexpected resources: %+v", closure.Resources)
	}
}

func TestValidateLocalRequestSchemaRejections(t *testing.T) {
	cases := []struct {
		name    string
		root    string
		wantBad string
	}{
		{"open object", "type: object\nproperties:\n  a:\n    type: string\n", "SCHEMA_INVALID"},
		{"allOf forbidden", "type: object\nadditionalProperties: false\nallOf:\n  - type: object\n", "SCHEMA_INVALID"},
		{"pattern forbidden", "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: string\n    pattern: ^x\n", "SCHEMA_INVALID"},
		{"two non-null types", "type: [string, integer]\n", "SCHEMA_INVALID"},
		{"null alone", "type: null\n", "SCHEMA_INVALID"},
		{"tuple items", "type: array\nitems:\n  - type: string\n", "SCHEMA_INVALID"},
		{"required undeclared", "type: object\nadditionalProperties: false\nrequired: [a]\nproperties: {}\n", "SCHEMA_INVALID"},
		{"nested open object", "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: object\n    properties:\n      b:\n        type: string\n", "SCHEMA_INVALID"},
		{"additionalProperties true", "type: object\nadditionalProperties: true\n", "SCHEMA_INVALID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(tc.root, nil))
			if !codes(diagnostics)[tc.wantBad] {
				t.Fatalf("expected %s, got %+v", tc.wantBad, diagnostics)
			}
		})
	}
}

func TestValidateLocalRequestSchemaNullableUnion(t *testing.T) {
	root := "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [string, \"null\"]\n"
	if _, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, nil)); len(diagnostics) != 0 {
		t.Fatalf("nullable union rejected: %+v", diagnostics)
	}
}

func TestValidateLocalRequestSchemaClosure(t *testing.T) {
	root := "type: object\nadditionalProperties: false\nproperties:\n  common:\n    $ref: schemas/common.schema.yaml\n"
	common := "type: object\nadditionalProperties: false\nproperties:\n  value:\n    type: string\n"
	closure, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, map[string]string{"common.schema.yaml": common}))
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if len(closure.Resources) != 1 || closure.Resources[0].Path != "skills/demo/schemas/common.schema.yaml" {
		t.Fatalf("closure = %+v", closure.Resources)
	}
}

func TestValidateLocalRequestSchemaCycle(t *testing.T) {
	root := "$id: urn:demo:req\ntype: object\nadditionalProperties: false\nproperties:\n  common:\n    $ref: schemas/common.schema.yaml\n"
	common := "$id: urn:demo:common\ntype: object\nadditionalProperties: false\nproperties:\n  back:\n    $ref: urn:demo:req\n"
	_, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, map[string]string{"common.schema.yaml": common}))
	if !codes(diagnostics)["SCHEMA_INVALID"] {
		t.Fatalf("expected SCHEMA_INVALID cycle, got %+v", diagnostics)
	}
}

func TestValidateLocalRequestSchemaMissingAndExternal(t *testing.T) {
	_, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", map[string][]byte{})
	if !codes(diagnostics)["REQUEST_SCHEMA_MISSING"] {
		t.Fatalf("expected REQUEST_SCHEMA_MISSING, got %+v", diagnostics)
	}

	alias := "{\"$ref\": \"openapi:TS29502#/components/schemas/SmContextCreateData\"}"
	_, diagnostics = ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(alias, nil))
	if !codes(diagnostics)["SCHEMA_INVALID"] {
		t.Fatalf("external OAS3 alias must fail closed, got %+v", diagnostics)
	}
}
