package sl16

// Capability/Callable one-to-one and per-use stage checks. A Capability may be
// emitted only once per Skill artifact, but every Procedure use must still pass
// its stage-kind check; a first successful use may never mask a later conflict.

import (
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

func checkedSkillWithProcedure(t *testing.T, contract, procedure string) *CheckedSkill {
	t.Helper()
	files := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": procedure,
	})
	result, diagnostics := Check(files)
	if len(diagnostics) != 0 {
		t.Fatalf("skill rejected before link: %+v", diagnostics)
	}
	if len(result.Skills) != 1 {
		t.Fatalf("expected one checked skill")
	}
	return result.Skills[0]
}

const twoStageProcedure = `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: n2
  n2:
    observation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

const twoOperationProcedure = `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: n2
  n2:
    operation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

const observationThenOperationProcedure = `start: n1
nodes:
  n1:
    observation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: n2
  n2:
    operation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

const capabilityContract = "dependencies:\n  mas: urn:example:mas\ncapabilities:\n  - mas.x\n"

func TestCapabilityAmbiguousAcrossDependencies(t *testing.T) {
	// EC02 §10.2 step 2: exactly one dependency package may export the Capability.
	// Two declared packages exporting the same Capability id is ambiguous and must
	// fail closed instead of silently selecting the first package.
	contract := "dependencies:\n  mas-a: urn:example:mas-a\n  mas-b: urn:example:mas-b\ncapabilities:\n  - mas.x\n"
	skill := checkedSkillWithProcedure(t, contract, `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`)
	first := testSnapshot(t, "mas-a", "urn:example:mas-a", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	second := testSnapshot(t, "mas-b", "urn:example:mas-b", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{first, second})
	if !codes(diagnostics)["CAPABILITY_AMBIGUOUS"] {
		t.Fatalf("ambiguous Capability export accepted: %+v", diagnostics)
	}
}

func TestCapabilityStageConflictOnSecondUse(t *testing.T) {
	skill := checkedSkillWithProcedure(t, capabilityContract, twoStageProcedure)
	snapshot := testSnapshot(t, "mas", "urn:example:mas", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	bindings, contexts, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if !codes(diagnostics)["CAPABILITY_PHASE_KIND_MISMATCH"] {
		t.Fatalf("observation reuse of an operation Capability was not checked: %+v", diagnostics)
	}
	if len(contexts) != 0 {
		t.Fatalf("unexpected contexts: %+v", contexts)
	}
	// The operation use itself is valid and materializes at most one binding.
	if len(bindings) > 1 {
		t.Fatalf("duplicate binding emitted: %+v", bindings)
	}
}

func TestCapabilityBindingUniqueForRepeatedOperationUse(t *testing.T) {
	skill := checkedSkillWithProcedure(t, capabilityContract, twoOperationProcedure)
	snapshot := testSnapshot(t, "mas", "urn:example:mas", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	bindings, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 {
		t.Fatalf("repeated operation use rejected: %+v", diagnostics)
	}
	if len(bindings) != 1 || bindings[0].CapabilityID != "mas.x" || bindings[0].CallableID != "C" {
		t.Fatalf("bindings = %+v", bindings)
	}
}

func TestObservationCapabilityUsedByOperationFailsClosed(t *testing.T) {
	skill := checkedSkillWithProcedure(t, capabilityContract, observationThenOperationProcedure)
	exports := []api2.Export{
		{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
		{Kind: "callable", ID: "C", Owner: "o", CallableKind: "observation", Effect: "READ", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
		{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
		{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
	}
	snapshot := testSnapshot(t, "mas", "urn:example:mas", exports, "schemas/in.json", "schemas/out.json")
	_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if !codes(diagnostics)["CAPABILITY_PHASE_KIND_MISMATCH"] {
		t.Fatalf("operation use of an observation Capability was not checked: %+v", diagnostics)
	}
}

func TestBuildStageConflictProducesNoArtifact(t *testing.T) {
	request := buildRequestFromFiles(assurancePackage(capabilityContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": twoStageProcedure,
	}))
	snapshot := testSnapshot(t, "mas", "urn:example:mas", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	files, result := BuildFiles(request)
	if result.Success || len(files) != 0 {
		t.Fatalf("stage conflict produced an artifact: %+v", result)
	}
	if !containsCode(result.Diagnostics, "CAPABILITY_PHASE_KIND_MISMATCH") {
		t.Fatalf("stage conflict diagnostic missing: %+v", result.Diagnostics)
	}
}
func TestBuildDeduplicatesSharedDependencyClosure(t *testing.T) {
	files := assurancePackage(capabilityContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": twoOperationProcedure,
	})
	secondContract := "dependencies:\n  mas: urn:example:mas\ncapabilities:\n  - mas.x\n"
	secondProcedure := "start: n1\nnodes:\n  n1:\n    operation:\n      capability: mas.x\n      arguments: {}\n      routes:\n        SUCCEEDED: SUCCEEDED\n"
	files["skills/second/SKILL.md"] = []byte("---\nname: second\ndescription: second\n---\n")
	files["skills/second/assurance/contract.yaml"] = []byte(secondContract)
	files["skills/second/assurance/procedure.yaml"] = []byte(secondProcedure)
	request := buildRequestFromFiles(files)
	snapshot := testSnapshot(t, "mas", "urn:example:mas", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("shared-dependency build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if len(manifest.Skills) != 2 {
		t.Fatalf("skills = %+v", manifest.Skills)
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("dependency closure duplicated across Skills: %+v", manifest.DependencyClosure)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest invalid: %+v", diagnostics)
	}
}

func twoCapabilityFixture() []api2.Export {
	return []api2.Export{
		{Kind: "capability", ID: "mas.a", Owner: "o", Callables: []string{"A"}},
		{Kind: "capability", ID: "mas.b", Owner: "o", Callables: []string{"B"}},
		{Kind: "callable", ID: "A", Owner: "o", CallableKind: "operation", Effect: "MUTATION", InputSchemaRef: "urn:a-in", OutputSchemaRef: "urn:a-out"},
		{Kind: "callable", ID: "B", Owner: "o", CallableKind: "operation", Effect: "MUTATION", InputSchemaRef: "urn:b-in", OutputSchemaRef: "urn:b-out"},
		{Kind: "schema", ID: "urn:a-in", Owner: "o", Dialect: "g4", Path: "schemas/a-in.json"},
		{Kind: "schema", ID: "urn:a-out", Owner: "o", Dialect: "g4", Path: "schemas/a-out.json"},
		{Kind: "schema", ID: "urn:b-in", Owner: "o", Dialect: "g4", Path: "schemas/b-in.json"},
		{Kind: "schema", ID: "urn:b-out", Owner: "o", Dialect: "g4", Path: "schemas/b-out.json"},
	}
}

func operationProcedureFor(capability string) string {
	return "start: n1\nnodes:\n  n1:\n    operation:\n      capability: " + capability + "\n      arguments: {}\n      routes:\n        SUCCEEDED: SUCCEEDED\n"
}

func TestBuildMergesDifferentCapabilitiesFromSharedDependency(t *testing.T) {
	files := assurancePackage("dependencies:\n  mas: urn:example:mas\ncapabilities:\n  - mas.a\n", map[string]string{
		"skills/demo/assurance/procedure.yaml": operationProcedureFor("mas.a"),
	})
	files["skills/second/SKILL.md"] = []byte("---\nname: second\ndescription: second\n---\n")
	files["skills/second/assurance/contract.yaml"] = []byte("dependencies:\n  mas: urn:example:mas\ncapabilities:\n  - mas.b\n")
	files["skills/second/assurance/procedure.yaml"] = []byte(operationProcedureFor("mas.b"))
	request := buildRequestFromFiles(files)
	snapshot := testSnapshot(t, "mas", "urn:example:mas", twoCapabilityFixture(),
		"schemas/a-in.json", "schemas/a-out.json", "schemas/b-in.json", "schemas/b-out.json")
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("shared dependency build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("dependency closure = %+v", manifest.DependencyClosure)
	}
	closure := manifest.DependencyClosure[0]
	if len(closure.CallableExports) != 2 || len(closure.SchemaExports) != 4 {
		t.Fatalf("merged exports lost later Skill: %+v", closure)
	}
	callables := map[string]bool{}
	for _, export := range closure.CallableExports {
		callables[export.ID] = true
	}
	if !callables["A"] || !callables["B"] {
		t.Fatalf("merged Callable allowlist = %+v", closure.CallableExports)
	}
	if len(manifest.Skills) != 2 || len(manifest.Skills[0].CapabilityBindings) != 1 || len(manifest.Skills[1].CapabilityBindings) != 1 {
		t.Fatalf("bindings = %+v", manifest.Skills)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("merged manifest invalid: %+v", diagnostics)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("merged artifact verify failed: %+v", diagnostics)
	}
}

func TestMergeDependenciesIdentityConflictFailsClosed(t *testing.T) {
	dependencies := []api2.Dependency{
		{
			DependencyID: "mas", StablePackageID: "urn:example:mas", Version: "1.6.0",
			Publisher:       api2.Publisher{ID: "urn:p1", Kind: "owner"},
			CallableExports: []api2.CallableExportRef{{Kind: "operation", ID: "A", Owner: "o"}},
			SchemaExports:   []api2.SchemaExportRef{{ID: "urn:a", Dialect: "g4"}},
		},
		{
			DependencyID: "mas", StablePackageID: "urn:example:mas", Version: "1.6.0",
			Publisher:       api2.Publisher{ID: "urn:p2", Kind: "owner"},
			CallableExports: []api2.CallableExportRef{{Kind: "operation", ID: "B", Owner: "o"}},
			SchemaExports:   []api2.SchemaExportRef{{ID: "urn:b", Dialect: "g4"}},
		},
	}
	_, diagnostics := mergeDependencies(dependencies)
	if !containsCode(diagnostics, "DEPENDENCY_ID_MISMATCH") {
		t.Fatalf("identity conflict accepted: %+v", diagnostics)
	}
}

func TestMergeDependenciesUnionsExports(t *testing.T) {
	dependencies := []api2.Dependency{
		{
			DependencyID: "mas", StablePackageID: "urn:example:mas", Version: "1.6.0",
			Publisher:       api2.Publisher{ID: "urn:p", Kind: "owner"},
			CallableExports: []api2.CallableExportRef{{Kind: "operation", ID: "B", Owner: "o"}},
			SchemaExports:   []api2.SchemaExportRef{{ID: "urn:b", Dialect: "g4"}},
		},
		{
			DependencyID: "mas", StablePackageID: "urn:example:mas", Version: "1.6.0",
			Publisher:       api2.Publisher{ID: "urn:p", Kind: "owner"},
			CallableExports: []api2.CallableExportRef{{Kind: "operation", ID: "A", Owner: "o"}},
			SchemaExports:   []api2.SchemaExportRef{{ID: "urn:a", Dialect: "g4"}},
		},
	}
	merged, diagnostics := mergeDependencies(dependencies)
	if len(diagnostics) != 0 {
		t.Fatalf("merge diagnostics: %+v", diagnostics)
	}
	if len(merged) != 1 || len(merged[0].CallableExports) != 2 || len(merged[0].SchemaExports) != 2 {
		t.Fatalf("merged = %+v", merged)
	}
	if merged[0].CallableExports[0].ID != "A" || merged[0].SchemaExports[0].ID != "urn:a" {
		t.Fatalf("merged exports are not sorted: %+v", merged[0])
	}
}

func TestValidateArtifactManifestRejectsBindingOutsideClosure(t *testing.T) {
	request := buildRequestFromFiles(assurancePackage(capabilityContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": twoOperationProcedure,
	}))
	snapshot := testSnapshot(t, "mas", "urn:example:mas", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	manifest.DependencyClosure[0].CallableExports = nil
	if !hasAPICode(api2.ValidateArtifactManifest(manifest), "CAPABILITY_BINDING_MISSING") {
		t.Fatalf("binding without Callable allowlist accepted")
	}

	manifest, err = api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	manifest.DependencyClosure[0].SchemaExports = nil
	if !hasAPICode(api2.ValidateArtifactManifest(manifest), "CAPABILITY_SCHEMA_MISMATCH") {
		t.Fatalf("binding without Schema export accepted")
	}
}

func hasAPICode(diagnostics []api2.Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}
