package sl16

// P1-12: a Predicate parameter's PackageSchemaPath must pass the same G.4
// validator / closure gate as Contract.requestSchema.

import "testing"

func predicateLocalSchemaDiagnostics(t *testing.T, schema string) []Diagnostic {
	t.Helper()
	predicates := `predicates:
  typed:
    parameters:
      - subject: schemas/bad.schema.yaml
    evaluator:
      type: cel
      expression: "subject.supi != ''"
`
	procedure := `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: typed
          arguments: [context.subject.ue]
    operation:
      script: transform
      arguments: {}
`
	contract := `dependencies:
  host-context: urn:connectionagent:ca:host-context
contexts:
  subject: host-context::urn:connectionagent:ca:context:subject:v1
`
	files := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml":  procedure,
		"skills/demo/assurance/predicates.yaml": predicates,
		"skills/demo/schemas/bad.schema.yaml":   schema,
	})
	result, diagnostics := Check(files)
	if len(diagnostics) != 0 {
		t.Fatalf("package rejected before link: %+v", diagnostics)
	}
	contextSchema := `{"$id":"urn:connectionagent:ca:context:subject:v1","type":"object","additionalProperties":false,"properties":{"ue":{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}},"required":["ue"]}`
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0", map[string]string{"subject.schema.json": contextSchema}, hostContextExports())
	_, _, _, linkDiagnostics := LinkCapabilities(result.Skills[0], []Snapshot{snapshot})
	return linkDiagnostics
}

func TestPredicateLocalSchemaRequiresG4Validation(t *testing.T) {
	cases := []struct {
		name   string
		schema string
	}{
		{"open object", `{"type":"object","properties":{"supi":{"type":"string"}}}`},
		{"forbidden keyword", `{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"],"allOf":[]}`},
		{"unresolved ref", `{"type":"object","additionalProperties":false,"properties":{"supi":{"$ref":"missing.schema.yaml"}},"required":["supi"]}`},
		{"escape ref", `{"type":"object","additionalProperties":false,"properties":{"supi":{"$ref":"../outside.schema.yaml"}},"required":["supi"]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics := predicateLocalSchemaDiagnostics(t, tc.schema)
			if !codes(diagnostics)["PREDICATE_TYPE_MISMATCH"] {
				t.Fatalf("invalid Predicate local Schema was accepted: %+v", diagnostics)
			}
		})
	}

	valid := `{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}`
	if diagnostics := predicateLocalSchemaDiagnostics(t, valid); len(diagnostics) != 0 {
		t.Fatalf("valid closed Predicate local Schema rejected: %+v", diagnostics)
	}
}
