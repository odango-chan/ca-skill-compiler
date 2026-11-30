package sl16

// P2-11: one strict RFC 6901 parser for Context export Pointers and $ref
// fragments.

import (
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

func TestJSONPointerIsStrictRFC6901(t *testing.T) {
	root, err := yaml.Parse([]byte(`{"a":[{"b":1}],"x/y":2,"t~u":3}`))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	valid := []string{"", "/a/0/b", "/x~1y", "/t~0u"}
	for _, fragment := range valid {
		if _, problem := jsonPointer(root, fragment); problem != "" {
			t.Fatalf("valid pointer %q rejected: %s", fragment, problem)
		}
	}
	invalid := []string{
		"a/0",        // missing leading '/'
		"/a/00/b",    // non-canonical array index
		"/a/+1/b",    // signed array index
		"/a/01",      // non-canonical array index
		"/a/1",       // out of range
		"/a/~2",      // invalid escape
		"/t~",        // dangling escape
		"/a/0/b/c",   // traverses a scalar
		"/missing/0", // missing key
	}
	for _, fragment := range invalid {
		if _, problem := jsonPointer(root, fragment); problem == "" {
			t.Fatalf("invalid pointer %q accepted", fragment)
		}
	}
}

func TestContextExportPointerRejectsNonCanonicalForms(t *testing.T) {
	snapshot := Snapshot{Files: map[string][]byte{
		"bundle.json": []byte(`{"components":{"schemas":{"Subject":{"type":"object","additionalProperties":false,"properties":{}}}}}`),
	}}
	index := newSnapshotSchemaIndex(snapshot, nil, nil)
	if _, problem := index.exportedRoot("bundle.json", "#/components/schemas/Subject"); problem != "" {
		t.Fatalf("valid export pointer rejected: %s", problem)
	}
	for _, pointer := range []string{
		"#components/schemas/Subject",
		"components/schemas/Subject",
		"#/components~2/schemas/Subject",
		"#/components/schemas/Subject/",
	} {
		if _, problem := index.exportedRoot("bundle.json", pointer); problem == "" {
			t.Fatalf("invalid export pointer %q accepted", pointer)
		}
	}
}

func TestCrossFileRefFragmentMustBeJSONPointer(t *testing.T) {
	subject := `{
  "type": "object",
  "additionalProperties": false,
  "properties": {"ue": {"$ref": "common.yaml#components/schemas/Ue"}}
}`
	common := `{"components":{"schemas":{"Ue":{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}}}}`
	exports := []api2.Export{{
		Kind: "schema", ID: hostContextSubjectID, Owner: "o", Dialect: "openapi-3.0", Path: "subject.yaml",
	}}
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
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.yaml": subject, "common.yaml": common}, exports)
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot}); !codes(diagnostics)["CONTEXT_SCHEMA_MISMATCH"] && !codes(diagnostics)["SOURCE_PATH_INVALID"] {
		t.Fatalf("non-pointer cross-file fragment accepted: %+v", diagnostics)
	}
}
