package runtime_test

// P2-12 / R4-P1-02 / R4-P1-03: a Runtime consumer must recover contexts per
// Skill and re-check the full pinned identity tuple (alias + stablePackageId +
// version + publisher) plus dialect / schemaPath / pointer.

import (
	"encoding/json"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

const contextPointer = "#/components/schemas/Subject"

type packageSpec struct {
	alias     string
	packageID string
	version   string
	publisher api2.Publisher
}

func defaultSpec() packageSpec {
	return packageSpec{
		alias: "host-context", packageID: "urn:example:host-context", version: "2.0.0",
		publisher: api2.Publisher{ID: "urn:example:publisher", Kind: "host-context"},
	}
}

func consumerSnapshot(t *testing.T, spec packageSpec) sl16.Snapshot {
	t.Helper()
	pkg := api2.InterfacePackage{
		APIVersion:     api2.InterfacePackageAPIVersion,
		PackageID:      spec.packageID,
		Version:        spec.version,
		LanguageTarget: api2.LanguageTarget,
		Publisher:      spec.publisher,
		Dependencies:   []api2.PackageEdge{},
		Exports: []api2.Export{{
			Kind: "schema", ID: "urn:example:ctx:subject", Owner: "urn:example:publisher",
			Dialect: "g4", Path: "bundle.json", Pointer: contextPointer,
		}},
		Files: []api2.FileEntry{{Path: "manifest.json"}, {Path: "bundle.json"}},
	}
	raw, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	bundle := `{"components":{"schemas":{"Subject":{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}}}}`
	return sl16.Snapshot{
		Alias: spec.alias, StablePackageID: spec.packageID, Version: spec.version,
		Publisher:            spec.publisher,
		InterfacePackagePath: "manifest.json",
		Files:                map[string][]byte{"manifest.json": raw, "bundle.json": []byte(bundle)},
	}
}

func skillFiles(skill, alias, packageID string) map[string]string {
	return map[string]string{
		"skills/" + skill + "/SKILL.md": "---\nname: " + skill + "\ndescription: demo\n---\n",
		"skills/" + skill + "/assurance/contract.yaml": `dependencies:
  ` + alias + `: ` + packageID + `
contexts:
  subject: ` + alias + `::urn:example:ctx:subject
`,
		"skills/" + skill + "/assurance/procedure.yaml": `start: n1
inputs:
  supi: context.subject.supi
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`,
		"skills/" + skill + "/scripts/manifest.yaml": `scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`,
		"skills/" + skill + "/scripts/transform.py":                 "def run(value=None):\n    return {}\n",
		"skills/" + skill + "/schemas/transform-input.schema.yaml":  `{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`,
		"skills/" + skill + "/schemas/transform-output.schema.yaml": `{"type":"object","additionalProperties":false,"properties":{}}`,
	}
}

func buildArtifact(t *testing.T, files map[string]string, specs ...packageSpec) map[string][]byte {
	t.Helper()
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files:                []api2.SourceFile{},
		ResolvedDependencies: []api2.ResolvedDependency{},
	}
	for path, content := range files {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: []byte(content)})
	}
	for _, spec := range specs {
		snapshot := consumerSnapshot(t, spec)
		request.ResolvedDependencies = append(request.ResolvedDependencies, api2.ResolvedDependency{
			DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
			StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
			Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
			InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
		})
	}
	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	return artifact
}

func snapshotFiles(snapshot sl16.Snapshot) []api2.SnapshotFile {
	files := make([]api2.SnapshotFile, 0, len(snapshot.Files))
	for path, data := range snapshot.Files {
		files = append(files, api2.SnapshotFile{Path: path, Bytes: data})
	}
	return files
}

func decodeManifest(t *testing.T, artifact map[string][]byte) api2.ArtifactManifest {
	t.Helper()
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	return manifest
}

func hasCode(diagnostics []api2.Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}

func TestRuntimeRecoversContextFromPinnedExport(t *testing.T) {
	spec := defaultSpec()
	artifact := buildArtifact(t, skillFiles("demo", spec.alias, spec.packageID), spec)
	manifest := decodeManifest(t, artifact)
	recovered, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{consumerSnapshot(t, spec)})
	if len(diagnostics) != 0 {
		t.Fatalf("pinned export rejected: %+v", diagnostics)
	}
	context, ok := recovered["demo"]["subject"]
	if !ok || context.Root == nil {
		t.Fatalf("Context root not recovered: %+v", recovered)
	}
	if context.SchemaID != "urn:example:ctx:subject" || context.Pointer != contextPointer ||
		context.SchemaPath != "bundle.json" || context.Dialect != "g4" ||
		context.Version != "2.0.0" || context.Publisher != spec.publisher {
		t.Fatalf("recovered identity = %+v", context)
	}
}

func TestRuntimeRejectsArtifactThatDisagreesWithPinnedExport(t *testing.T) {
	spec := defaultSpec()
	artifact := buildArtifact(t, skillFiles("demo", spec.alias, spec.packageID), spec)

	cases := []struct {
		name   string
		mutate func(*api2.ArtifactManifest)
	}{
		{"schema path", func(manifest *api2.ArtifactManifest) { manifest.Skills[0].ContextBindings[0].SchemaPath = "other.json" }},
		{"pointer", func(manifest *api2.ArtifactManifest) {
			manifest.Skills[0].ContextBindings[0].Pointer = "#/components/schemas/Other"
		}},
		{"dialect", func(manifest *api2.ArtifactManifest) { manifest.Skills[0].ContextBindings[0].Dialect = "openapi-3.0" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			manifest := decodeManifest(t, artifact)
			tc.mutate(&manifest)
			_, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{consumerSnapshot(t, spec)})
			if !hasCode(diagnostics, "CONTEXT_SCHEMA_MISMATCH") {
				t.Fatalf("artifact/pinned export disagreement accepted: %+v", diagnostics)
			}
		})
	}

	manifest := decodeManifest(t, artifact)
	_, diagnostics := sl16.RecoverContextBindings(manifest, nil)
	if !hasCode(diagnostics, "DEPENDENCY_SNAPSHOT_MISSING") {
		t.Fatalf("missing pinned snapshot accepted: %+v", diagnostics)
	}
}

func TestRuntimeRejectsVersionOrPublisherDrift(t *testing.T) {
	spec := defaultSpec()
	artifact := buildArtifact(t, skillFiles("demo", spec.alias, spec.packageID), spec)
	manifest := decodeManifest(t, artifact)

	versionDrift := spec
	versionDrift.version = "2.0.1"
	if _, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{consumerSnapshot(t, versionDrift)}); !hasCode(diagnostics, "DEPENDENCY_ID_MISMATCH") {
		t.Fatalf("pinned snapshot version drift accepted: %+v", diagnostics)
	}

	publisherDrift := spec
	publisherDrift.publisher = api2.Publisher{ID: "urn:example:other-publisher", Kind: "host-context"}
	if _, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{consumerSnapshot(t, publisherDrift)}); !hasCode(diagnostics, "DEPENDENCY_PUBLISHER_MISMATCH") {
		t.Fatalf("pinned snapshot publisher drift accepted: %+v", diagnostics)
	}
}

func TestRuntimeRecoversSameContextNamePerSkill(t *testing.T) {
	specA := packageSpec{alias: "host-a", packageID: "urn:example:host-a", version: "2.0.0", publisher: api2.Publisher{ID: "urn:example:publisher-a", Kind: "host-context"}}
	specB := packageSpec{alias: "host-b", packageID: "urn:example:host-b", version: "2.0.0", publisher: api2.Publisher{ID: "urn:example:publisher-b", Kind: "host-context"}}
	files := map[string]string{}
	for path, content := range skillFiles("skill-a", specA.alias, specA.packageID) {
		files[path] = content
	}
	for path, content := range skillFiles("skill-b", specB.alias, specB.packageID) {
		files[path] = content
	}
	artifact := buildArtifact(t, files, specA, specB)
	manifest := decodeManifest(t, artifact)
	if len(manifest.Skills) != 2 {
		t.Fatalf("expected two skills, got %+v", manifest.Skills)
	}
	recovered, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{consumerSnapshot(t, specA), consumerSnapshot(t, specB)})
	if len(diagnostics) != 0 {
		t.Fatalf("two Skills with the same Context name rejected: %+v", diagnostics)
	}
	if recovered["skill-a"]["subject"].DependencyID != "host-a" || recovered["skill-b"]["subject"].DependencyID != "host-b" {
		t.Fatalf("Contexts were merged across Skills: %+v", recovered)
	}
}

func TestRuntimeRejectsDuplicatePinnedSnapshotAlias(t *testing.T) {
	spec := defaultSpec()
	artifact := buildArtifact(t, skillFiles("demo", spec.alias, spec.packageID), spec)
	manifest := decodeManifest(t, artifact)

	// A second snapshot with the same alias but a different version must be
	// rejected regardless of input order instead of last-one-wins.
	drifted := spec
	drifted.version = "2.0.1"
	first := consumerSnapshot(t, spec)
	second := consumerSnapshot(t, drifted)
	for _, snapshots := range [][]sl16.Snapshot{{first, second}, {second, first}} {
		_, diagnostics := sl16.RecoverContextBindings(manifest, snapshots)
		if !hasCode(diagnostics, "DEPENDENCY_ID_MISMATCH") {
			t.Fatalf("duplicate pinned snapshot alias accepted: %+v", diagnostics)
		}
	}
}

func TestRuntimeRejectsDuplicateContextBinding(t *testing.T) {
	spec := defaultSpec()
	artifact := buildArtifact(t, skillFiles("demo", spec.alias, spec.packageID), spec)
	manifest := decodeManifest(t, artifact)
	original := manifest.Skills[0].ContextBindings[0]

	cases := []struct {
		name      string
		duplicate api2.ContextBinding
	}{
		{"identical binding", original},
		{"same identity, different pointer", func() api2.ContextBinding {
			copy := original
			copy.Pointer = "#/components/schemas/Other"
			return copy
		}()},
		{"same identity, different path", func() api2.ContextBinding {
			copy := original
			copy.SchemaPath = "other.json"
			return copy
		}()},
		{"same identity, different dialect", func() api2.ContextBinding {
			copy := original
			copy.Dialect = "openapi-3.0"
			return copy
		}()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := decodeManifest(t, artifact)
			candidate.Skills[0].ContextBindings = append(candidate.Skills[0].ContextBindings, tc.duplicate)
			if _, diagnostics := sl16.RecoverContextBindings(candidate, []sl16.Snapshot{consumerSnapshot(t, spec)}); !hasCode(diagnostics, "CONTEXT_SCHEMA_MISMATCH") {
				t.Fatalf("duplicate Context binding accepted: %+v", diagnostics)
			}
		})
	}
}

func TestRuntimeRejectsDuplicateDependencyClosure(t *testing.T) {
	spec := defaultSpec()
	artifact := buildArtifact(t, skillFiles("demo", spec.alias, spec.packageID), spec)
	manifest := decodeManifest(t, artifact)
	duplicate := manifest.DependencyClosure[0]
	duplicate.Version = "2.0.1"
	manifest.DependencyClosure = append(manifest.DependencyClosure, duplicate)
	if _, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{consumerSnapshot(t, spec)}); !hasCode(diagnostics, "DEPENDENCY_DUPLICATE") {
		t.Fatalf("duplicate dependencyClosure entry accepted: %+v", diagnostics)
	}
}

func TestRuntimeRejectsDuplicateContextInsideSkill(t *testing.T) {
	spec := defaultSpec()
	artifact := buildArtifact(t, skillFiles("demo", spec.alias, spec.packageID), spec)
	manifest := decodeManifest(t, artifact)
	original := manifest.Skills[0].ContextBindings[0]
	duplicate := original
	duplicate.SchemaID = "urn:example:ctx:other"
	manifest.Skills[0].ContextBindings = append(manifest.Skills[0].ContextBindings, duplicate)
	if _, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{consumerSnapshot(t, spec)}); !hasCode(diagnostics, "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatalf("duplicate Context name inside one Skill accepted: %+v", diagnostics)
	}
}
