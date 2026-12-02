package sl16

// Context binding and dependency identity tests for the /2 remediation round.
// The Host Context package is a Schema-only Interface Package: zero Capability
// and zero Callable exports are legal, and it must enter Build only through an
// exact Contract.contexts Schema export reference.

import (
	"encoding/json"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

const hostContextPackageID = "urn:connectionagent:ca:host-context"
const hostContextSubjectID = "urn:connectionagent:ca:context:subject:v1"
const hostContextSchema = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "urn:connectionagent:ca:context:subject:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "supi": {"type": "string"},
    "psi": {"type": "string"}
  }
}`

func contextSnapshot(t *testing.T, publisher api2.Publisher, version string, files map[string]string, exports []api2.Export) Snapshot {
	t.Helper()
	manifest := api2.InterfacePackage{
		APIVersion:     api2.InterfacePackageAPIVersion,
		PackageID:      hostContextPackageID,
		Version:        version,
		LanguageTarget: api2.LanguageTarget,
		Publisher:      publisher,
		Dependencies:   []api2.PackageEdge{},
		Exports:        exports,
		Files:          []api2.FileEntry{},
	}
	snapshotFiles := map[string][]byte{}
	for path, content := range files {
		snapshotFiles[path] = []byte(content)
		manifest.Files = append(manifest.Files, api2.FileEntry{Path: path})
	}
	manifest.Files = append(manifest.Files, api2.FileEntry{Path: "manifest.json"})
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	snapshotFiles["manifest.json"] = raw
	return Snapshot{
		Alias: "host-context", StablePackageID: hostContextPackageID, Version: version,
		Publisher: publisher, InterfacePackagePath: "manifest.json", Files: snapshotFiles,
	}
}

func hostContextExports() []api2.Export {
	return []api2.Export{{
		Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context",
		Dialect: "g4", Path: "subject.schema.json",
	}}
}

func api2ExportUe() []api2.Export {
	return api2ExportUeAt("common/ue.schema.json")
}

func api2ExportUeAt(path string) []api2.Export {
	return []api2.Export{{
		Kind: "schema", ID: "urn:connectionagent:ca:context:ue:v1",
		Owner: "urn:connectionagent:owner:ca-context", Dialect: "g4", Path: path,
	}}
}

func hostContextExportsAt(subjectPath string) []api2.Export {
	return []api2.Export{{
		Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context",
		Dialect: "g4", Path: subjectPath,
	}}
}

func hostContextPublisher() api2.Publisher {
	return api2.Publisher{ID: "urn:connectionagent:owner:ca-context", Kind: "host-context"}
}

func contextSkill(t *testing.T, contract, procedure string, extra map[string]string) *CheckedSkill {
	t.Helper()
	packageFiles := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": procedure,
	})
	for path, content := range extra {
		packageFiles[path] = []byte(content)
	}
	result, diagnostics := Check(packageFiles)
	if len(diagnostics) != 0 {
		t.Fatalf("context skill rejected before link: %+v", diagnostics)
	}
	if len(result.Skills) != 1 {
		t.Fatalf("no checked skill")
	}
	return result.Skills[0]
}

const contextContract = `dependencies:
  host-context: urn:connectionagent:ca:host-context
contexts:
  subject: host-context::urn:connectionagent:ca:context:subject:v1
`

const contextProcedure = `start: n1
inputs:
  supi: context.subject.supi
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

func TestContextSchemaOnlyBinding(t *testing.T) {
	skill := contextSkill(t, contextContract, contextProcedure, nil)
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": hostContextSchema}, hostContextExports())
	bindings, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if len(bindings) != 0 {
		t.Fatalf("schema-only dependency produced Capability bindings: %+v", bindings)
	}
	if len(contexts) != 1 || contexts[0].Name != "subject" || contexts[0].SchemaID != hostContextSubjectID {
		t.Fatalf("context bindings = %+v", contexts)
	}
	if len(closure) != 1 || !closure[0].SchemaOnly || len(closure[0].CallableExports) != 0 {
		t.Fatalf("schema-only closure misclassified: %+v", closure)
	}
	request := buildRequestFromFiles(assurancePackage(contextContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": contextProcedure,
	}))
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath,
		Files:                snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("context build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("dependency closure = %+v", manifest.DependencyClosure)
	}
	dependency := manifest.DependencyClosure[0]
	if dependency.DependencyID != "host-context" || dependency.StablePackageID != hostContextPackageID || dependency.Version != "2.0.0" {
		t.Fatalf("dependency closure identity = %+v", dependency)
	}
	if dependency.Publisher != snapshot.Publisher || len(dependency.CallableExports) != 0 {
		t.Fatalf("schema-only dependency must keep publisher identity and zero callables: %+v", dependency)
	}
	if len(dependency.SchemaExports) != 1 || dependency.SchemaExports[0].ID != hostContextSubjectID {
		t.Fatalf("schema exports = %+v", dependency.SchemaExports)
	}
	if len(manifest.Skills[0].CapabilityBindings) != 0 {
		t.Fatalf("schema-only context produced capability bindings: %+v", manifest.Skills[0].CapabilityBindings)
	}
	if len(manifest.Skills[0].ContextBindings) != 1 {
		t.Fatalf("context bindings missing from the artifact: %+v", manifest.Skills[0].ContextBindings)
	}
	contextBinding := manifest.Skills[0].ContextBindings[0]
	if contextBinding.Name != "subject" || contextBinding.DependencyID != "host-context" ||
		contextBinding.SchemaID != hostContextSubjectID || contextBinding.SchemaPath != "subject.schema.json" {
		t.Fatalf("context binding = %+v", contextBinding)
	}
	// Runtime recovery contract: context.<name> -> contextBindings[name] ->
	// dependencyClosure[dependencyId].schemaExports[schemaId].
	dependencyByID := map[string]api2.Dependency{}
	for _, candidate := range manifest.DependencyClosure {
		dependencyByID[candidate.DependencyID] = candidate
	}
	closureEntry, ok := dependencyByID[contextBinding.DependencyID]
	if !ok || closureEntry.StablePackageID != contextBinding.StablePackageID {
		t.Fatalf("Runtime cannot recover the Context dependency: %+v", closureEntry)
	}
	found := false
	for _, export := range closureEntry.SchemaExports {
		if export.ID == contextBinding.SchemaID {
			found = true
		}
	}
	if !found {
		t.Fatalf("Runtime cannot recover context Schema from the artifact: %+v", closureEntry)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("context artifact verify failed: %+v", diagnostics)
	}
}

func snapshotFiles(snapshot Snapshot) []api2.SnapshotFile {
	files := make([]api2.SnapshotFile, 0, len(snapshot.Files))
	for path, bytes := range snapshot.Files {
		files = append(files, api2.SnapshotFile{Path: path, Bytes: bytes})
	}
	return files
}

func TestContextBindingRejections(t *testing.T) {
	baseSnapshot := func() Snapshot {
		return contextSnapshot(t, hostContextPublisher(), "2.0.0",
			map[string]string{"subject.schema.json": hostContextSchema}, hostContextExports())
	}
	cases := []struct {
		name     string
		contract string
		modify   func(*Snapshot)
		wantCode string
	}{
		{
			name:     "undeclared dependency alias",
			contract: "dependencies:\n  other: urn:connectionagent:ca:host-context\ncontexts:\n  subject: host-context::" + hostContextSubjectID + "\n",
			wantCode: "CONTEXT_SCHEMA_UNDECLARED",
		},
		{
			name:     "unknown schema id",
			contract: "dependencies:\n  host-context: urn:connectionagent:ca:host-context\ncontexts:\n  subject: host-context::urn:missing\n",
			wantCode: "CONTEXT_SCHEMA_MISMATCH",
		},
		{
			name:     "publisher mismatch",
			contract: contextContract,
			modify: func(snapshot *Snapshot) {
				snapshot.Publisher = api2.Publisher{ID: "urn:other:publisher", Kind: "host-context"}
			},
			wantCode: "DEPENDENCY_PUBLISHER_MISMATCH",
		},
		{
			name:     "version mismatch",
			contract: contextContract,
			modify: func(snapshot *Snapshot) {
				snapshot.Version = "9.9.9"
			},
			wantCode: "DEPENDENCY_ID_MISMATCH",
		},
		{
			name:     "manifest file missing from snapshot",
			contract: contextContract,
			modify: func(snapshot *Snapshot) {
				delete(snapshot.Files, "subject.schema.json")
			},
			wantCode: "DEPENDENCY_FILE_MISSING",
		},
		{
			name:     "missing snapshot",
			contract: contextContract,
			modify: func(snapshot *Snapshot) {
				snapshot.Alias = "other"
			},
			wantCode: "DEPENDENCY_SNAPSHOT_MISSING",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			skill := contextSkill(t, tc.contract, contextProcedure, nil)
			snapshot := baseSnapshot()
			if tc.modify != nil {
				tc.modify(&snapshot)
			}
			_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
			if !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}
}

func TestDuplicateContextYAMLKeyFailsClosed(t *testing.T) {
	contract := "dependencies:\n  host-context: urn:connectionagent:ca:host-context\ncontexts:\n  subject: host-context::" + hostContextSubjectID + "\n  subject: host-context::" + hostContextSubjectID + "\n"
	files := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": contextProcedure,
	})
	_, diagnostics := Check(files)
	if !codes(diagnostics)["YAML_PARSE_ERROR"] {
		t.Fatalf("duplicate YAML mapping key accepted: %+v", diagnostics)
	}
}

func TestContextInputPathBinding(t *testing.T) {
	skill := contextSkill(t, contextContract, `start: n1
inputs:
  supi: context.subject.supi
  missing: context.subject.unknown
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`, nil)
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": hostContextSchema}, hostContextExports())
	_, contexts, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(contexts) != 1 {
		t.Fatalf("context bindings = %+v", contexts)
	}
	if !codes(diagnostics)["SOURCE_PATH_INVALID"] {
		t.Fatalf("missing context path accepted: %+v", diagnostics)
	}
}

func TestProcedureInputCannotNameUndeclaredContext(t *testing.T) {
	procedure := `start: n1
inputs:
  supi: context.unknown.supi
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	files := assurancePackage(contextContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": procedure,
	})
	_, diagnostics := Check(files)
	if !codes(diagnostics)["SOURCE_PATH_INVALID"] {
		t.Fatalf("undeclared Context source accepted: %+v", diagnostics)
	}
}

func TestContextFailureProducesNoArtifact(t *testing.T) {
	contract := "dependencies:\n  host-context: urn:connectionagent:ca:host-context\ncontexts:\n  subject: host-context::urn:missing\n"
	request := buildRequestFromFiles(assurancePackage(contract, map[string]string{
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
	files, result := BuildFiles(request)
	if result.Success || len(files) != 0 {
		t.Fatalf("invalid Context produced an artifact: %+v", result)
	}
	if !containsCode(result.Diagnostics, "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatalf("expected CONTEXT_SCHEMA_MISMATCH, got %+v", result.Diagnostics)
	}
}

func TestContextLocalRefSourcePath(t *testing.T) {
	subject := `{
  "$id": "urn:connectionagent:ca:context:subject:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "ue": {"$ref": "ue.schema.json"}
  }
}`
	ue := `{
  "$id": "urn:connectionagent:ca:context:ue:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "supi": {"type": "string"}
  }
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
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": subject, "ue.schema.json": ue},
		append(hostContextExports(), api2.Export{
			Kind: "schema", ID: "urn:connectionagent:ca:context:ue:v1",
			Owner: "urn:connectionagent:owner:ca-context", Dialect: "g4", Path: "ue.schema.json",
		}))
	_, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 || len(contexts) != 1 {
		t.Fatalf("local $ref context SourcePath rejected: %+v", diagnostics)
	}
	if len(closure) != 1 || len(closure[0].SchemaExports) != 2 {
		t.Fatalf("context $ref closure was not preserved in the dependency closure: %+v", closure)
	}
}

func TestContextRequiresNoCapabilityExport(t *testing.T) {
	// The fixture already exports only one Schema. Assert explicitly that no
	// validation path demands a Capability or Callable export for contexts.
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": hostContextSchema}, hostContextExports())
	if diagnostics := api2.ValidateInterfacePackage(mustManifest(t, snapshot)); len(diagnostics) != 0 {
		t.Fatalf("schema-only Interface Package rejected: %+v", diagnostics)
	}
}

func mustManifest(t *testing.T, snapshot Snapshot) api2.InterfacePackage {
	t.Helper()
	manifest, err := api2.DecodeInterfacePackageJSON(snapshot.Files[snapshot.InterfacePackagePath])
	if err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	return manifest
}

func TestContextExportWithoutRootIDStillEntersClosure(t *testing.T) {
	schema := `{
  "type": "object",
  "additionalProperties": false,
  "properties": {"supi": {"type": "string"}}
}`
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": schema}, hostContextExports())
	skill := contextSkill(t, contextContract, contextProcedure, nil)
	_, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 || len(contexts) != 1 {
		t.Fatalf("schema without root $id rejected: %+v", diagnostics)
	}
	if len(closure) != 1 || len(closure[0].SchemaExports) != 1 || closure[0].SchemaExports[0].ID != hostContextSubjectID {
		t.Fatalf("manifest export id was not kept in closure: %+v", closure)
	}

	request := buildRequestFromFiles(assurancePackage(contextContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": contextProcedure,
	}))
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build without root $id failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if len(manifest.DependencyClosure) != 1 || len(manifest.DependencyClosure[0].SchemaExports) != 1 ||
		manifest.DependencyClosure[0].SchemaExports[0].ID != hostContextSubjectID {
		t.Fatalf("manifest closure omitted the Context Schema: %+v", manifest.DependencyClosure)
	}
}

func TestContextExportRootIDMismatchRejected(t *testing.T) {
	schema := `{
  "$id": "urn:connectionagent:ca:context:other:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {"supi": {"type": "string"}}
}`
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": schema}, hostContextExports())
	skill := contextSkill(t, contextContract, contextProcedure, nil)
	_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if !codes(diagnostics)["CONTEXT_SCHEMA_MISMATCH"] {
		t.Fatalf("export/root $id mismatch accepted: %+v", diagnostics)
	}
}

func TestContextExportPointerSelectsSubschema(t *testing.T) {
	bundle := `{
  "components": {
    "schemas": {
      "Subject": {
        "type": "object",
        "additionalProperties": false,
        "properties": {"supi": {"type": "string"}}
      }
    }
  }
}`
	exports := []api2.Export{
		{
			Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context",
			Dialect: "g4", Path: "bundle.json", Pointer: "#/components/schemas/Subject",
		},
		{
			Kind: "schema", ID: "urn:connectionagent:ca:context:whole-bundle:v1", Owner: "urn:connectionagent:owner:ca-context",
			Dialect: "g4", Path: "bundle.json",
		},
	}
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"bundle.json": bundle}, exports)
	skill := contextSkill(t, contextContract, contextProcedure, nil)
	_, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 || len(contexts) != 1 || contexts[0].Pointer != "#/components/schemas/Subject" {
		t.Fatalf("valid export pointer rejected: contexts=%+v diagnostics=%+v", contexts, diagnostics)
	}
	if len(closure) != 1 || len(closure[0].SchemaExports) != 1 || closure[0].SchemaExports[0].ID != hostContextSubjectID {
		t.Fatalf("pointer export closure must not over-include the whole-file export: %+v", closure)
	}
}

func TestContextExportInvalidPointerRejected(t *testing.T) {
	bundle := `{"components": {"schemas": {}}}`
	exports := []api2.Export{{
		Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context",
		Dialect: "g4", Path: "bundle.json", Pointer: "#/components/schemas/Missing",
	}}
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"bundle.json": bundle}, exports)
	skill := contextSkill(t, contextContract, contextProcedure, nil)
	_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if !codes(diagnostics)["CONTEXT_SCHEMA_MISMATCH"] {
		t.Fatalf("dangling export pointer accepted: %+v", diagnostics)
	}
}

func TestContextBindingMustBeCoveredByDependencyClosure(t *testing.T) {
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
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	manifest.Skills[0].ContextBindings[0].SchemaID = "urn:missing"
	if !hasAPICode(api2.ValidateArtifactManifest(manifest), "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatal("context binding outside dependency closure accepted")
	}

	manifest, err = api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	manifest.Skills[0].ContextBindings[0].DependencyID = "missing"
	if !hasAPICode(api2.ValidateArtifactManifest(manifest), "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatal("context binding with unknown dependency accepted")
	}
}

func TestContextExportPointerHashSelectsRoot(t *testing.T) {
	exports := []api2.Export{{
		Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context",
		Dialect: "g4", Path: "subject.schema.json", Pointer: "#",
	}}
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": hostContextSchema}, exports)
	skill := contextSkill(t, contextContract, contextProcedure, nil)
	_, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 || len(contexts) != 1 {
		t.Fatalf("pointer # rejected: %+v", diagnostics)
	}
	if len(closure) != 1 || len(closure[0].SchemaExports) != 1 {
		t.Fatalf("pointer # closure = %+v", closure)
	}
}

func TestContextPointerRefClosureKeepsExportedSubschemas(t *testing.T) {
	bundle := `{
  "components": {
    "schemas": {
      "Subject": {
        "type": "object",
        "additionalProperties": false,
        "properties": {"ue": {"$ref": "#/components/schemas/Ue"}}
      },
      "Ue": {
        "type": "object",
        "additionalProperties": false,
        "properties": {"supi": {"type": "string"}}
      }
    }
  }
}`
	exports := []api2.Export{
		{Kind: "schema", ID: hostContextSubjectID, Owner: "urn:connectionagent:owner:ca-context", Dialect: "g4", Path: "bundle.json", Pointer: "#/components/schemas/Subject"},
		{Kind: "schema", ID: "urn:connectionagent:ca:context:ue:v1", Owner: "urn:connectionagent:owner:ca-context", Dialect: "g4", Path: "bundle.json", Pointer: "#/components/schemas/Ue"},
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
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0", map[string]string{"bundle.json": bundle}, exports)
	_, contexts, closure, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 || len(contexts) != 1 {
		t.Fatalf("pointer ref context rejected: %+v", diagnostics)
	}
	if len(closure) != 1 || len(closure[0].SchemaExports) != 2 {
		t.Fatalf("pointer ref closure = %+v", closure)
	}
	ids := map[string]bool{}
	for _, export := range closure[0].SchemaExports {
		ids[export.ID] = true
	}
	if !ids[hostContextSubjectID] || !ids["urn:connectionagent:ca:context:ue:v1"] {
		t.Fatalf("pointer ref export IDs missing: %+v", closure[0].SchemaExports)
	}
}

func TestContextRefCannotUseUndeclaredSnapshotFile(t *testing.T) {
	subject := `{
  "$id": "urn:connectionagent:ca:context:subject:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {"ue": {"$ref": "hidden.schema.json"}}
}`
	hidden := `{
  "$id": "urn:connectionagent:ca:context:ue:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {"supi": {"type": "string"}}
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
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": subject}, hostContextExports())
	snapshot.Files["hidden.schema.json"] = []byte(hidden)
	_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if !codes(diagnostics)["DEPENDENCY_FILE_UNEXPECTED"] {
		t.Fatalf("undeclared snapshot file was reachable by $ref: %+v", diagnostics)
	}
}

func TestContextBindingAllowsSchemaReuseAcrossContextNames(t *testing.T) {
	// Gate A item 2: Context name is the value/context entry identity, not the
	// Schema type identity. Two Context names may legitimately reuse one Schema
	// export; only Context names must be unique inside a Skill.
	contract := contextContract + "  peer: host-context::" + hostContextSubjectID + "\n"
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": hostContextSchema}, hostContextExports())
	skill := contextSkill(t, contract, contextProcedure, nil)
	_, contexts, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
	if len(diagnostics) != 0 {
		t.Fatalf("Schema reuse across Context names was rejected: %+v", diagnostics)
	}
	if len(contexts) != 2 {
		t.Fatalf("contexts = %+v, want 2", contexts)
	}
	seenNames := map[string]bool{}
	for _, binding := range contexts {
		seenNames[binding.Name] = true
		if binding.SchemaID != hostContextSubjectID || binding.Pointer != "" {
			t.Fatalf("context binding = %+v, want the same Schema export", binding)
		}
	}
	if !seenNames["subject"] || !seenNames["peer"] {
		t.Fatalf("context names = %+v", seenNames)
	}

	request := buildRequestFromFiles(assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": contextProcedure,
	}))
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
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest rejected legitimate Schema reuse: %+v", diagnostics)
	}
	if len(manifest.Skills[0].ContextBindings) != 2 {
		t.Fatalf("artifact context bindings = %+v", manifest.Skills[0].ContextBindings)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("artifact verify failed: %+v", diagnostics)
	}
}
