package sl16

// P1-03: the three local resolvers must use one RFC 3986 / POSIX path
// normalization and must keep every target inside its declared package root.

import "testing"

func TestParentRelativeRefPicksParentNotDecoy(t *testing.T) {
	parent := `type: object
additionalProperties: false
properties:
  parentField:
    type: string
`
	decoy := `type: object
additionalProperties: false
properties:
  decoyField:
    type: string
`
	root := `type: object
additionalProperties: false
properties:
  detail:
    $ref: ../common.schema.yaml
`
	files := map[string][]byte{
		"skills/demo/schemas/req.schema.yaml":    []byte(root),
		"skills/demo/common.schema.yaml":         []byte(parent),
		"skills/demo/schemas/common.schema.yaml": []byte(decoy),
	}
	closure, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", files)
	if len(diagnostics) != 0 {
		t.Fatalf("parent-relative ref rejected: %+v", diagnostics)
	}
	if len(closure.Resources) != 1 || closure.Resources[0].Path != "skills/demo/common.schema.yaml" {
		t.Fatalf("resolved the wrong decoy Schema: %+v", closure.Resources)
	}
	_, _, fields, typeDiagnostics := buildInputType(closure, "demo")
	if len(typeDiagnostics) != 0 {
		t.Fatalf("parent Schema lowering failed: %+v", typeDiagnostics)
	}
	if _, ok := fields["input.detail.parentField"]; !ok {
		t.Fatalf("parent Schema field missing: %v", fields)
	}
	if _, ok := fields["input.detail.decoyField"]; ok {
		t.Fatalf("decoy Schema was bound: %v", fields)
	}
}

func TestMultiLevelRelativeRefResolvesWithinSkillRoot(t *testing.T) {
	root := `type: object
additionalProperties: false
properties:
  detail:
    $ref: schemas/sub/inner.schema.yaml
`
	inner := `type: object
additionalProperties: false
properties:
  inner:
    $ref: ../../common.schema.yaml
`
	common := `type: object
additionalProperties: false
properties:
  leaf:
    type: string
`
	files := map[string][]byte{
		"skills/demo/schemas/req.schema.yaml":       []byte(root),
		"skills/demo/schemas/sub/inner.schema.yaml": []byte(inner),
		"skills/demo/common.schema.yaml":            []byte(common),
	}
	closure, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", files)
	if len(diagnostics) != 0 {
		t.Fatalf("multi-level relative ref rejected: %+v", diagnostics)
	}
	paths := map[string]bool{}
	for _, resource := range closure.Resources {
		paths[resource.Path] = true
	}
	if !paths["skills/demo/schemas/sub/inner.schema.yaml"] || !paths["skills/demo/common.schema.yaml"] {
		t.Fatalf("multi-level closure = %+v", closure.Resources)
	}
	_, _, fields, typeDiagnostics := buildInputType(closure, "demo")
	if len(typeDiagnostics) != 0 {
		t.Fatalf("multi-level lowering failed: %+v", typeDiagnostics)
	}
	if _, ok := fields["input.detail.inner.leaf"]; !ok {
		t.Fatalf("multi-level ref path missing: %v", fields)
	}
}

func TestRelativeRefCannotEscapeSkillRoot(t *testing.T) {
	root := `type: object
additionalProperties: false
properties:
  detail:
    $ref: ../../../other/common.schema.yaml
`
	files := map[string][]byte{
		"skills/demo/schemas/req.schema.yaml": []byte(root),
		"other/common.schema.yaml":            []byte("type: object\nadditionalProperties: false\n"),
	}
	_, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", files)
	if !codes(diagnostics)["SCHEMA_INVALID"] {
		t.Fatalf("escaping relative reference accepted: %+v", diagnostics)
	}
}

func TestContextParentRelativeRefPicksParentNotDecoy(t *testing.T) {
	subject := `{
  "$id": "urn:connectionagent:ca:context:subject:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "ue": {"$ref": "../common/ue.schema.json"}
  }
}`
	parentUe := `{
  "$id": "urn:connectionagent:ca:context:ue:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {"supi": {"type": "string"}}
}`
	decoyUe := `{
  "$id": "urn:connectionagent:ca:context:ue-decoy:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {"decoy": {"type": "string"}}
}`
	procedure := `start: n1
inputs:
  supi: context.subject.ue.supi
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := contextSkill(t, contextContract, procedure, nil)
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0", map[string]string{
		"contexts/subject.schema.json":   subject,
		"common/ue.schema.json":          parentUe,
		"contexts/common/ue.schema.json": decoyUe,
	}, append(hostContextExportsAt("contexts/subject.schema.json"), api2ExportUeAt("common/ue.schema.json")...))
	_, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 || len(contexts) != 1 {
		t.Fatalf("context parent-relative ref rejected: %+v", diagnostics)
	}
	if len(closure) != 1 {
		t.Fatalf("context closure = %+v", closure)
	}
	ids := map[string]bool{}
	for _, export := range closure[0].SchemaExports {
		ids[export.ID] = true
	}
	if !ids["urn:connectionagent:ca:context:ue:v1"] || ids["urn:connectionagent:ca:context:ue-decoy:v1"] {
		t.Fatalf("context closure picked decoy: %+v", closure[0].SchemaExports)
	}
}

func TestReferenceCandidatesRejectNonLocalForms(t *testing.T) {
	cases := []struct {
		reference string
		root      string
	}{
		{"https://example.test/schema.yaml", "skills/demo"},
		{"//example.test/schema.yaml", "skills/demo"},
		{"/absolute/schema.yaml", "skills/demo"},
		{"../../escape.schema.yaml", "skills/demo"},
		{"schema.yaml?query=1", "skills/demo"},
		{"schema.yaml#fragment", "skills/demo"},
	}
	for _, tc := range cases {
		if _, err := referenceCandidates("skills/demo/schemas/req.schema.yaml", tc.root, tc.reference); err == nil {
			t.Fatalf("non-local reference accepted: %s", tc.reference)
		}
	}
}
