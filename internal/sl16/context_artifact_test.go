package sl16

// Artifact-level Context binding self-validation and cross-file OAS3 Context
// fragments (P2-06 / P2-07).

import (
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

func contextArtifact(t *testing.T) map[string][]byte {
	t.Helper()
	request := buildRequestFromFiles(assurancePackage(contextContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": contextProcedure,
	}))
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": hostContextSchema}, hostContextExports())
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
	return artifact
}

func TestArtifactContextBindingSelfValidation(t *testing.T) {
	artifact := contextArtifact(t)
	decode := func(t *testing.T) api2.ArtifactManifest {
		t.Helper()
		manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
		if err != nil {
			t.Fatalf("manifest decode: %v", err)
		}
		return manifest
	}

	// Gate A item 2: one Schema export may back more than one Context name.
	reuse := decode(t)
	original := reuse.Skills[0].ContextBindings[0]
	reuse.Skills[0].ContextBindings = append(reuse.Skills[0].ContextBindings, api2.ContextBinding{
		Name: "other", DependencyID: original.DependencyID, StablePackageID: original.StablePackageID,
		SchemaID: original.SchemaID, Dialect: original.Dialect, SchemaPath: original.SchemaPath,
	})
	if diagnostics := api2.ValidateArtifactManifest(reuse); hasAPICode(diagnostics, "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatalf("two Context names reusing the same Schema were rejected: %+v", diagnostics)
	}

	duplicateName := decode(t)
	duplicate := duplicateName.Skills[0].ContextBindings[0]
	duplicate.SchemaID = "urn:connectionagent:ca:context:other:v1"
	duplicateName.Skills[0].ContextBindings = append(duplicateName.Skills[0].ContextBindings, duplicate)
	if !hasAPICode(api2.ValidateArtifactManifest(duplicateName), "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatal("duplicate Context name inside one Skill was accepted")
	}

	dialect := decode(t)
	dialect.Skills[0].ContextBindings[0].Dialect = "openapi-3.0"
	if !hasAPICode(api2.ValidateArtifactManifest(dialect), "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatal("Context binding dialect that disagrees with dependencyClosure was accepted")
	}

	pointer := decode(t)
	pointer.Skills[0].ContextBindings[0].Pointer = "#/bad~2escape"
	if !hasAPICode(api2.ValidateArtifactManifest(pointer), "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatal("malformed JSON Pointer escape was accepted")
	}
}

func TestOpenAPI3CrossFileFragmentContext(t *testing.T) {
	subject := `{
  "type": "object",
  "additionalProperties": false,
  "properties": {"ue": {"$ref": "common.yaml#/components/schemas/Ue"}}
}`
	common := `{
  "components": {
    "schemas": {
      "Ue": {
        "type": "object",
        "additionalProperties": false,
        "properties": {"supi": {"type": "string"}}
      }
    }
  }
}`
	exports := []api2.Export{
		{Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context", Dialect: "openapi-3.0", Path: "subject.yaml"},
		{Kind: "schema", ID: "urn:connectionagent:ca:context:ue:v1", Owner: "urn:connectionagent:owner:ca-context", Dialect: "openapi-3.0", Path: "common.yaml", Pointer: "#/components/schemas/Ue"},
	}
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
	_, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 || len(contexts) != 1 {
		t.Fatalf("cross-file OAS3 Context rejected: %+v", diagnostics)
	}
	if len(closure) != 1 || len(closure[0].SchemaExports) != 2 {
		t.Fatalf("cross-file OAS3 closure = %+v", closure)
	}
	ids := map[string]bool{}
	for _, export := range closure[0].SchemaExports {
		ids[export.ID] = true
	}
	if !ids[hostContextSubjectID] || !ids["urn:connectionagent:ca:context:ue:v1"] {
		t.Fatalf("cross-file OAS3 export IDs missing: %+v", closure[0].SchemaExports)
	}
}

func TestOpenAPI3CrossFileFragmentMustResolveInsideSnapshot(t *testing.T) {
	subject := `{
  "type": "object",
  "additionalProperties": false,
  "properties": {"ue": {"$ref": "external.yaml#/components/schemas/Ue"}}
}`
	exports := []api2.Export{
		{Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context", Dialect: "openapi-3.0", Path: "subject.yaml"},
	}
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
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0", map[string]string{"subject.yaml": subject}, exports)
	_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if !codes(diagnostics)["CONTEXT_SCHEMA_MISMATCH"] && !codes(diagnostics)["SOURCE_PATH_INVALID"] {
		t.Fatalf("unresolved cross-file fragment accepted: %+v", diagnostics)
	}
}
