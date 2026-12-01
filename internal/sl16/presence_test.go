package sl16

// P1-09 / P2-10 / P1-11 tests: SourcePath presence, explicit null and the
// source-side Schema index.

import (
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

const presenceContract = `dependencies:
  mas: urn:example:mas
  host-context: urn:example:host-context
contexts:
  subject: host-context::urn:example:ctx:subject
capabilities:
  - mas.x
`

const masOnlyContract = `dependencies:
  mas: urn:example:mas
capabilities:
  - mas.x
`

func presenceContextExport(dialect string) []api2.Export {
	return []api2.Export{{
		Kind: "schema", ID: "urn:example:ctx:subject", Owner: "urn:example:publisher",
		Dialect: dialect, Path: "subject.schema.json",
	}}
}

func presenceContextSnapshot(t *testing.T, dialect string, files map[string]string) Snapshot {
	t.Helper()
	return argumentSnapshot(t, "host-context", "urn:example:host-context", presenceContextExport(dialect), files)
}

func runArgumentSkill(t *testing.T, contract, procedure string, snapshots ...Snapshot) []Diagnostic {
	t.Helper()
	skill := argumentSkill(t, contract, procedure, "")
	_, _, _, diagnostics := LinkCapabilities(skill, snapshots)
	return diagnostics
}

func operationWithArguments(arguments string) string {
	return `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        ` + arguments + `
      routes:
        SUCCEEDED: SUCCEEDED
`
}

func TestSourcePathPresenceIsRequired(t *testing.T) {
	cases := []struct {
		name      string
		schema    string
		arguments string
		wantCode  string
	}{
		{
			name:      "optional field is not guaranteed",
			schema:    `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}}}`,
			arguments: "supi: context.subject.supi",
			wantCode:  "SOURCE_NOT_AVAILABLE",
		},
		{
			name:      "required field is guaranteed",
			schema:    `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}`,
			arguments: "supi: context.subject.supi",
			wantCode:  "",
		},
		{
			name:      "optional nested ancestor is not guaranteed",
			schema:    `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"ue":{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}}}`,
			arguments: "supi: context.subject.ue.supi",
			wantCode:  "SOURCE_NOT_AVAILABLE",
		},
		{
			name:      "required nested ancestor is guaranteed",
			schema:    `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"ue":{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}},"required":["ue"]}`,
			arguments: "supi: context.subject.ue.supi",
			wantCode:  "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics := runArgumentSkill(t, presenceContract, operationWithArguments(tc.arguments),
				argumentSnapshotDefault(t), presenceContextSnapshot(t, "g4", map[string]string{"subject.schema.json": tc.schema}))
			if tc.wantCode == "" {
				if len(diagnostics) != 0 {
					t.Fatalf("expected no diagnostics, got %+v", diagnostics)
				}
				return
			}
			if !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}
}

func TestSourcePathRejectsNullableAncestor(t *testing.T) {
	cases := []struct {
		name    string
		dialect string
		schema  string
	}{
		{
			name:    "G.4 required but nullable object",
			dialect: "g4",
			schema:  `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"ue":{"type":["object","null"],"additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}},"required":["ue"]}`,
		},
		{
			name:    "OAS3 required but nullable object",
			dialect: "openapi-3.0",
			schema:  `{"$id":"urn:example:ctx:subject","type":"object","properties":{"ue":{"type":"object","nullable":true,"properties":{"supi":{"type":"string"}},"required":["supi"]}},"required":["ue"]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics := runArgumentSkill(t, presenceContract, operationWithArguments("supi: context.subject.ue.supi"),
				argumentSnapshotDefault(t), presenceContextSnapshot(t, tc.dialect, map[string]string{"subject.schema.json": tc.schema}))
			if !codes(diagnostics)["SOURCE_NOT_AVAILABLE"] {
				t.Fatalf("nullable ancestor was dereferenced without a guard: %+v", diagnostics)
			}
		})
	}
}

func TestInputsDerivedPathRejectsNullableAncestor(t *testing.T) {
	procedure := `start: n1
inputs:
  ue: context.subject.ue
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: inputs.ue.supi
      routes:
        SUCCEEDED: SUCCEEDED
`
	schema := `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"ue":{"type":["object","null"],"additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}},"required":["ue"]}`
	diagnostics := runArgumentSkill(t, presenceContract, procedure,
		argumentSnapshotDefault(t), presenceContextSnapshot(t, "g4", map[string]string{"subject.schema.json": schema}))
	if !codes(diagnostics)["SOURCE_NOT_AVAILABLE"] {
		t.Fatalf("inputs.<name> derived path dereferenced a nullable ancestor: %+v", diagnostics)
	}
}

func TestInputsDerivedPathResolves(t *testing.T) {
	procedure := `start: n1
inputs:
  ue: context.subject.ue
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: inputs.ue.supi
      routes:
        SUCCEEDED: SUCCEEDED
`
	schema := `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"ue":{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}},"required":["ue"]}`
	diagnostics := runArgumentSkill(t, presenceContract, procedure,
		argumentSnapshotDefault(t), presenceContextSnapshot(t, "g4", map[string]string{"subject.schema.json": schema}))
	if len(diagnostics) != 0 {
		t.Fatalf("inputs.<name> derived path rejected: %+v", diagnostics)
	}
}

func TestSourcePathHonoursOAS3Nullable(t *testing.T) {
	schema := `{
  "$id": "urn:example:ctx:subject",
  "type": "object",
  "properties": {"maybe": {"type": "string", "nullable": true}},
  "required": ["maybe"]
}`
	snapshot := presenceContextSnapshot(t, "openapi-3.0", map[string]string{"subject.schema.json": schema})

	if diagnostics := runArgumentSkill(t, presenceContract, operationWithArguments("supi: context.subject.maybe"),
		argumentSnapshotDefault(t), snapshot); !codes(diagnostics)["INPUT_NULLABILITY_MISMATCH"] {
		t.Fatalf("OAS3 nullable SourcePath accepted for a non-nullable argument: %+v", diagnostics)
	}
	if diagnostics := runArgumentSkill(t, presenceContract, operationWithArguments("supi: abc\n        note: context.subject.maybe"),
		argumentSnapshotDefault(t), snapshot); len(diagnostics) != 0 {
		t.Fatalf("OAS3 nullable SourcePath rejected for a nullable argument: %+v", diagnostics)
	}
}

func TestExplicitNullOnlyForNullableTarget(t *testing.T) {
	if diagnostics := runArgumentSkill(t, masOnlyContract, operationWithArguments("supi: abc\n        note: null"),
		argumentSnapshotDefault(t)); len(diagnostics) != 0 {
		t.Fatalf("explicit null rejected for a nullable target: %+v", diagnostics)
	}
	for _, field := range []string{"supi", "flag", "count"} {
		arguments := "supi: abc\n        " + field + ": null"
		if field == "supi" {
			arguments = "supi: null"
		}
		if diagnostics := runArgumentSkill(t, masOnlyContract, operationWithArguments(arguments),
			argumentSnapshotDefault(t)); !codes(diagnostics)["INPUT_TYPE_MISMATCH"] {
			t.Fatalf("explicit null accepted for non-nullable %s: %+v", field, diagnostics)
		}
	}
}

func TestProducerOutputUsesSourceSchemaIndex(t *testing.T) {
	producerExports := []api2.Export{
		{Kind: "capability", ID: "mas.obs", Owner: "o", Callables: []string{"O"}},
		{Kind: "callable", ID: "O", Owner: "o", CallableKind: "observation", Effect: "READ", InputSchemaRef: "urn:o-in", OutputSchemaRef: "urn:o-out"},
		{Kind: "schema", ID: "urn:o-in", Owner: "o", Dialect: "g4", Path: "schemas/o-in.json"},
		{Kind: "schema", ID: "urn:o-out", Owner: "o", Dialect: "g4", Path: "schemas/o-out.json"},
	}
	producerFiles := map[string]string{
		"schemas/o-in.json":       `{"type":"object","additionalProperties":false,"properties":{},"required":[]}`,
		"schemas/o-out.json":      `{"$id":"urn:o-out","type":"object","additionalProperties":false,"properties":{"result":{"$ref":"out-common.json"}},"required":["result"]}`,
		"schemas/out-common.json": `{"$id":"urn:o-common","type":"string"}`,
	}
	masExports := []api2.Export{
		{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
		{Kind: "callable", ID: "C", Owner: "o", CallableKind: "operation", Effect: "MUTATION", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
		{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
		{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
	}
	masSnapshot := argumentSnapshot(t, "mas", "urn:example:mas", masExports, map[string]string{
		"schemas/in.json":         argumentInputSchema,
		"schemas/out.json":        argumentOutputSchema,
		"schemas/out-common.json": `{"$id":"urn:example:decoy","type":"integer"}`,
	})
	producerSnapshot := argumentSnapshot(t, "producer-pkg", "urn:example:producer", producerExports, producerFiles)

	contract := `dependencies:
  mas: urn:example:mas
  producer-pkg: urn:example:producer
capabilities:
  - mas.x
  - mas.obs
`
	procedure := `start: n1
nodes:
  n1:
    observation:
      capability: mas.obs
      arguments: {}
      routes:
        SUCCEEDED: n2
  n2:
    operation:
      capability: mas.x
      arguments:
        supi: n1.observation.output.result
      routes:
        SUCCEEDED: SUCCEEDED
`
	if diagnostics := runArgumentSkill(t, contract, procedure, masSnapshot, producerSnapshot); len(diagnostics) != 0 {
		t.Fatalf("Producer output $ref was not resolved with the source index: %+v", diagnostics)
	}

	producerFiles["schemas/out-common.json"] = `{"$id":"urn:o-common","type":"boolean"}`
	booleanProducer := argumentSnapshot(t, "producer-pkg", "urn:example:producer", producerExports, producerFiles)
	if diagnostics := runArgumentSkill(t, contract, procedure, masSnapshot, booleanProducer); !codes(diagnostics)["INPUT_TYPE_MISMATCH"] {
		t.Fatalf("target index was used for the Producer output $ref: %+v", diagnostics)
	}
}

func TestSourcePathUsesSourceSchemaIndex(t *testing.T) {
	decoy := argumentSnapshot(t, "mas", "urn:example:mas", argumentCapabilityExports(), map[string]string{
		"schemas/in.json":    argumentInputSchema,
		"schemas/out.json":   argumentOutputSchema,
		"common.schema.json": `{"$id":"urn:example:decoy","type":"integer"}`,
	})
	subject := `{"$id":"urn:example:ctx:subject","type":"object","additionalProperties":false,"properties":{"address":{"$ref":"common.schema.json"}},"required":["address"]}`

	// The Context package's common.schema.json is a string; the decoy in the
	// Callable package is an integer. Using the target index would fail here.
	contextSnapshotString := presenceContextSnapshot(t, "g4", map[string]string{
		"subject.schema.json": subject,
		"common.schema.json":  `{"$id":"urn:example:addr","type":"string"}`,
	})
	if diagnostics := runArgumentSkill(t, presenceContract, operationWithArguments("supi: context.subject.address"),
		decoy, contextSnapshotString); len(diagnostics) != 0 {
		t.Fatalf("final $ref was not resolved with the source index: %+v", diagnostics)
	}

	// The Context package now says boolean while the decoy says string: using
	// the target index would incorrectly accept this for a string argument.
	contextSnapshotBool := presenceContextSnapshot(t, "g4", map[string]string{
		"subject.schema.json": subject,
		"common.schema.json":  `{"$id":"urn:example:addr","type":"boolean"}`,
	})
	if diagnostics := runArgumentSkill(t, presenceContract, operationWithArguments("supi: context.subject.address"),
		decoy, contextSnapshotBool); !codes(diagnostics)["INPUT_TYPE_MISMATCH"] {
		t.Fatalf("target index was used for the final $ref: %+v", diagnostics)
	}
}
