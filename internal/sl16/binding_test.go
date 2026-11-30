package sl16

// All Interface Packages below are synthetic TEST_FIXTURE_ONLY inputs. They are
// not Provider 2.0.0 and must never be reported as G0-06 evidence.

import (
	"encoding/json"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

func testInterfaceManifest(t *testing.T, packageID string, exports []api2.Export, schemaFiles ...string) []byte {
	t.Helper()
	return testInterfaceManifestWithPublisher(t, packageID, api2.Publisher{ID: "urn:example:publisher", Kind: "owner"}, exports, schemaFiles...)
}

func testInterfaceManifestWithPublisher(t *testing.T, packageID string, publisher api2.Publisher, exports []api2.Export, schemaFiles ...string) []byte {
	t.Helper()
	pkg := api2.InterfacePackage{
		APIVersion:     api2.InterfacePackageAPIVersion,
		PackageID:      packageID,
		Version:        "1.6.0",
		LanguageTarget: api2.LanguageTarget,
		Publisher:      publisher,
		Dependencies:   []api2.PackageEdge{},
		Exports:        exports,
		Files:          []api2.FileEntry{{Path: "manifest.json"}},
	}
	for _, name := range schemaFiles {
		pkg.Files = append(pkg.Files, api2.FileEntry{Path: name})
	}
	raw, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	return raw
}

func testSnapshot(t *testing.T, alias, packageID string, exports []api2.Export, schemaFiles ...string) Snapshot {
	t.Helper()
	files := map[string][]byte{"manifest.json": testInterfaceManifest(t, packageID, exports, schemaFiles...)}
	for _, name := range schemaFiles {
		// A real Publisher Schema has an explicit JSON Schema type; an empty
		// document would leave argument typing undefined and is rejected by the
		// argument pass.
		files[name] = []byte(`{"type":"object","properties":{},"additionalProperties":true}`)
	}
	return Snapshot{
		Alias: alias, StablePackageID: packageID, Version: "1.6.0",
		Publisher:            api2.Publisher{ID: "urn:example:publisher", Kind: "owner"},
		InterfacePackagePath: "manifest.json", Files: files,
	}
}

func checkedSkillForLink(t *testing.T, capability, stage string) *CheckedSkill {
	t.Helper()
	procedure := ""
	switch stage {
	case "operation":
		procedure = `start: n1
nodes:
  n1:
    operation:
      capability: ` + capability + `
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	case "observation":
		procedure = `start: n1
nodes:
  n1:
    observation:
      capability: ` + capability + `
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	}
	files := assurancePackage(
		"dependencies:\n  mas: urn:example:mas\ncapabilities:\n  - "+capability+"\n",
		map[string]string{"skills/demo/assurance/procedure.yaml": procedure},
	)
	result, diagnostics := Check(files)
	if len(diagnostics) != 0 {
		t.Fatalf("skill package rejected before link: %+v", diagnostics)
	}
	if len(result.Skills) != 1 {
		t.Fatalf("no checked skill")
	}
	return result.Skills[0]
}

func capabilityFixture() []api2.Export {
	return []api2.Export{
		{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
		{Kind: "callable", ID: "C", Owner: "o", CallableKind: "operation", Effect: "MUTATION", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
		{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
		{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
	}
}

func TestLinkCapabilitiesOneToOne(t *testing.T) {
	skill := checkedSkillForLink(t, "mas.x", "operation")
	snapshot := testSnapshot(t, "mas", "urn:example:mas", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	bindings, _, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if len(bindings) != 1 {
		t.Fatalf("bindings = %+v", bindings)
	}
	binding := bindings[0]
	if binding.CapabilityID != "mas.x" || binding.CallableID != "C" || binding.Effect != "MUTATION" || binding.Owner != "o" {
		t.Fatalf("binding = %+v", binding)
	}
	if len(closure) != 1 || closure[0].SchemaOnly {
		t.Fatalf("closure = %+v", closure)
	}
}

func TestLinkCapabilitiesRejections(t *testing.T) {
	cases := []struct {
		name     string
		exports  []api2.Export
		extra    []string
		wantCode string
	}{
		{
			name: "one capability two callables",
			exports: []api2.Export{
				{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C", "D"}},
				{Kind: "callable", ID: "C", Owner: "o", CallableKind: "operation", Effect: "READ", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
			},
			extra:    []string{"schemas/in.json", "schemas/out.json"},
			wantCode: "CAPABILITY_CALLABLE_CARDINALITY_INVALID",
		},
		{
			name: "callable in two capabilities",
			exports: []api2.Export{
				{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
				{Kind: "capability", ID: "mas.y", Owner: "o", Callables: []string{"C"}},
				{Kind: "callable", ID: "C", Owner: "o", CallableKind: "operation", Effect: "READ", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
				{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
				{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
			},
			extra:    []string{"schemas/in.json", "schemas/out.json"},
			wantCode: "CALLABLE_CAPABILITY_CARDINALITY_INVALID",
		},
		{
			name: "owner mismatch",
			exports: []api2.Export{
				{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
				{Kind: "callable", ID: "C", Owner: "other", CallableKind: "operation", Effect: "READ", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
				{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
				{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
			},
			extra:    []string{"schemas/in.json", "schemas/out.json"},
			wantCode: "DEPENDENCY_OWNER_MISMATCH",
		},
		{
			name: "observation bound to operation",
			exports: []api2.Export{
				{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
				{Kind: "callable", ID: "C", Owner: "o", CallableKind: "operation", Effect: "MUTATION", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
				{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
				{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
			},
			extra:    []string{"schemas/in.json", "schemas/out.json"},
			wantCode: "CAPABILITY_PHASE_KIND_MISMATCH",
		},
		{
			name: "schema reference unresolved",
			exports: []api2.Export{
				{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
				{Kind: "callable", ID: "C", Owner: "o", CallableKind: "operation", Effect: "READ", InputSchemaRef: "urn:missing", OutputSchemaRef: "urn:out"},
				{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
			},
			extra:    []string{"schemas/out.json"},
			wantCode: "CAPABILITY_SCHEMA_MISMATCH",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stage := "operation"
			if tc.name == "observation bound to operation" {
				stage = "observation"
			}
			skill := checkedSkillForLink(t, "mas.x", stage)
			snapshot := testSnapshot(t, "mas", "urn:example:mas", tc.exports, tc.extra...)
			_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
			if !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}
}

func TestLinkCapabilitiesMissingDependencyAndSchemaOnly(t *testing.T) {
	skill := checkedSkillForLink(t, "mas.x", "operation")
	_, _, _, diagnostics := LinkCapabilities(skill, nil)
	if !codes(diagnostics)["DEPENDENCY_SNAPSHOT_MISSING"] {
		t.Fatalf("expected DEPENDENCY_SNAPSHOT_MISSING, got %+v", diagnostics)
	}

	schemaOnly := testSnapshot(t, "mas", "urn:example:mas", []api2.Export{
		{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
	}, "schemas/in.json")
	_, _, closure, diagnostics := LinkCapabilities(skill, []Snapshot{schemaOnly})
	if !codes(diagnostics)["CAPABILITY_UNRESOLVED"] {
		t.Fatalf("schema-only capability use must not resolve, got %+v", diagnostics)
	}
	if len(closure) != 0 {
		t.Fatalf("an unreferenced declared package must not enter the artifact closure: %+v", closure)
	}
}
