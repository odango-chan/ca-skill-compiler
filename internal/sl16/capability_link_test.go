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
