package runtime_test

// P2-12: a Runtime consumer must recover context.<name> from the Artifact and
// re-check dialect / schemaPath / pointer against the pinned Interface Package.

import (
	"encoding/json"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

const contextPointer = "#/components/schemas/Subject"

func consumerSnapshot(t *testing.T) sl16.Snapshot {
	t.Helper()
	pkg := api2.InterfacePackage{
		APIVersion:     api2.InterfacePackageAPIVersion,
		PackageID:      "urn:example:host-context",
		Version:        "2.0.0",
		LanguageTarget: api2.LanguageTarget,
		Publisher:      api2.Publisher{ID: "urn:example:publisher", Kind: "host-context"},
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
		Alias: "host-context", StablePackageID: "urn:example:host-context", Version: "2.0.0",
		Publisher:            pkg.Publisher,
		InterfacePackagePath: "manifest.json",
		Files:                map[string][]byte{"manifest.json": raw, "bundle.json": []byte(bundle)},
	}
}

func buildContextArtifact(t *testing.T, snapshot sl16.Snapshot) map[string][]byte {
	t.Helper()
	files := map[string][]byte{
		"skills/demo/SKILL.md": []byte("---\nname: demo\ndescription: demo\n---\n"),
		"skills/demo/assurance/contract.yaml": []byte(`dependencies:
  host-context: urn:example:host-context
contexts:
  subject: host-context::urn:example:ctx:subject
`),
		"skills/demo/assurance/procedure.yaml": []byte(`start: n1
inputs:
  supi: context.subject.supi
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`),
	}
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{},
		ResolvedDependencies: []api2.ResolvedDependency{{
			DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
			StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
			Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
			InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
		}},
	}
	for path, data := range files {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: data})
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
	snapshot := consumerSnapshot(t)
	artifact := buildContextArtifact(t, snapshot)
	manifest := decodeManifest(t, artifact)
	if len(manifest.Skills) != 1 || len(manifest.Skills[0].ContextBindings) != 1 {
		t.Fatalf("context binding missing from the artifact: %+v", manifest.Skills)
	}
	recovered, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{snapshot})
	if len(diagnostics) != 0 {
		t.Fatalf("pinned export rejected: %+v", diagnostics)
	}
	context, ok := recovered["subject"]
	if !ok || context.Root == nil {
		t.Fatalf("Context root not recovered: %+v", recovered)
	}
	if context.SchemaID != "urn:example:ctx:subject" || context.Pointer != contextPointer ||
		context.SchemaPath != "bundle.json" || context.Dialect != "g4" {
		t.Fatalf("recovered identity = %+v", context)
	}
}

func TestRuntimeRejectsArtifactThatDisagreesWithPinnedExport(t *testing.T) {
	snapshot := consumerSnapshot(t)
	artifact := buildContextArtifact(t, snapshot)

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
			_, diagnostics := sl16.RecoverContextBindings(manifest, []sl16.Snapshot{snapshot})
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
