package runtime_test

// AC-013-06 / AC-013-07 consumer evidence: a Runtime holding only the Artifact
// bytes plus the pinned dependency snapshots must be able to recover an external
// OpenAPI 3.0 requestSchema root from the original pinned bytes, and must reject
// any artifact that disagrees with the pinned dependency identity, source file,
// JSON Pointer or dialect.

import (
	"encoding/json"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

const (
	oas3Alias      = "tgpp-common"
	oas3PackageID  = "urn:example:3gpp:common"
	oas3SourceFile = "TS29502.json"
	oas3Pointer    = "#/components/schemas/SmContextCreateData"
	oas3RootID     = "urn:example:3gpp:SmContextCreateData"
	oas3NestedID   = "urn:example:3gpp:Ue"
	oas3Owner      = "urn:example:publisher:3gpp"
)

const oas3Source = `{
  "openapi": "3.0.3",
  "info": {"title": "SM Context", "version": "1.0.0"},
  "paths": {},
  "components": {
    "schemas": {
      "SmContextCreateData": {
        "type": "object",
        "required": ["supi"],
        "properties": {
          "supi": {"type": "string"},
          "ue": {"$ref": "#/components/schemas/Ue"}
        }
      },
      "Ue": {"type": "object", "properties": {"supi": {"type": "string"}}}
    }
  }
}`

func oas3Spec() packageSpec {
	return packageSpec{
		alias: oas3Alias, packageID: oas3PackageID, version: "1.0.0",
		publisher: api2.Publisher{ID: oas3Owner, Kind: "3gpp-common"},
	}
}

func oas3Snapshot(t *testing.T, spec packageSpec) sl16.Snapshot {
	t.Helper()
	pkg := api2.InterfacePackage{
		APIVersion:     api2.InterfacePackageAPIVersion,
		PackageID:      spec.packageID,
		Version:        spec.version,
		LanguageTarget: api2.LanguageTarget,
		Publisher:      spec.publisher,
		Dependencies:   []api2.PackageEdge{},
		Exports: []api2.Export{
			{Kind: "schema", ID: oas3RootID, Owner: oas3Owner, Dialect: "openapi-3.0", Path: oas3SourceFile, Pointer: oas3Pointer},
			{Kind: "schema", ID: oas3NestedID, Owner: oas3Owner, Dialect: "openapi-3.0", Path: oas3SourceFile, Pointer: "#/components/schemas/Ue"},
		},
		Files: []api2.FileEntry{{Path: "manifest.json"}, {Path: oas3SourceFile}},
	}
	raw, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	return sl16.Snapshot{
		Alias: spec.alias, StablePackageID: spec.packageID, Version: spec.version,
		Publisher:            spec.publisher,
		InterfacePackagePath: "manifest.json",
		Files:                map[string][]byte{"manifest.json": raw, oas3SourceFile: []byte(oas3Source)},
	}
}

func oas3SkillFiles() map[string]string {
	return map[string]string{
		"skills/demo/SKILL.md": "---\nname: demo\ndescription: demo\n---\n",
		"skills/demo/assurance/contract.yaml": `dependencies:
  ` + oas3Alias + `: ` + oas3PackageID + `
requestSchema: schemas/req.schema.yaml
when: "event.type == 'nsmf.create-sm-context'"
`,
		"skills/demo/assurance/procedure.yaml": `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`,
		"skills/demo/scripts/manifest.yaml": `scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`,
		"skills/demo/scripts/transform.py":                 "def run(value=None):\n    return {}\n",
		"skills/demo/schemas/transform-input.schema.yaml":  `{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`,
		"skills/demo/schemas/transform-output.schema.yaml": `{"type":"object","additionalProperties":false,"properties":{}}`,
		"skills/demo/schemas/req.schema.yaml":              "$ref: " + oas3Alias + "::" + oas3RootID + "\n",
	}
}

func buildOAS3Artifact(t *testing.T, files map[string]string, spec packageSpec) map[string][]byte {
	t.Helper()
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files:                []api2.SourceFile{},
		ResolvedDependencies: []api2.ResolvedDependency{},
	}
	for path, content := range files {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: []byte(content)})
	}
	snapshot := oas3Snapshot(t, spec)
	request.ResolvedDependencies = append(request.ResolvedDependencies, api2.ResolvedDependency{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	})
	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	return artifact
}

func TestRuntimeRecoversExternalOAS3RequestSchema(t *testing.T) {
	spec := oas3Spec()
	artifact := buildOAS3Artifact(t, oas3SkillFiles(), spec)
	manifest := decodeManifest(t, artifact)
	recovered, diagnostics := sl16.RecoverRequestSchemaRoots(manifest, []sl16.Snapshot{oas3Snapshot(t, spec)})
	if len(diagnostics) != 0 {
		t.Fatalf("pinned OAS3 root rejected: %+v", diagnostics)
	}
	request, ok := recovered["demo"]
	if !ok {
		t.Fatalf("requestSchema not recovered: %+v", recovered)
	}
	if request.Dialect != "openapi-3.0" || request.DependencyID != oas3Alias ||
		request.StablePackageID != oas3PackageID || request.Version != "1.0.0" ||
		request.Publisher != spec.publisher || request.SourceFile != oas3SourceFile ||
		request.Pointer != oas3Pointer || request.ArtifactPath != "" {
		t.Fatalf("recovered requestSchema = %+v", request)
	}
	if request.Root == nil {
		t.Fatal("recovered OAS3 root is nil")
	}
	if len(manifest.OutputFiles) == 0 {
		t.Fatal("artifact has no output files")
	}
	for _, file := range manifest.OutputFiles {
		if file.Path == oas3SourceFile {
			t.Fatalf("pinned OAS3 bytes were listed as a Compiler output file: %s", file.Path)
		}
	}
}

func TestRuntimeRejectsExternalOAS3ArtifactDrift(t *testing.T) {
	spec := oas3Spec()
	artifact := buildOAS3Artifact(t, oas3SkillFiles(), spec)

	driftedVersion := spec
	driftedVersion.version = "2.0.0"

	driftedPublisher := spec
	driftedPublisher.publisher = api2.Publisher{ID: "urn:example:other", Kind: "3gpp-common"}

	cases := []struct {
		name      string
		mutate    func(*api2.ArtifactManifest)
		snapshots func(*testing.T) []sl16.Snapshot
	}{
		{
			name: "root source file",
			mutate: func(manifest *api2.ArtifactManifest) {
				manifest.Skills[0].RequestSchema.RootLocation.SourceFile = "other.json"
			},
		},
		{
			name: "root pointer",
			mutate: func(manifest *api2.ArtifactManifest) {
				manifest.Skills[0].RequestSchema.RootLocation.Pointer = "#/components/schemas/Other"
			},
		},
		{
			name: "root dependency",
			mutate: func(manifest *api2.ArtifactManifest) {
				manifest.Skills[0].RequestSchema.RootLocation.DependencyID = "missing"
			},
		},
		{
			name: "resource source file",
			mutate: func(manifest *api2.ArtifactManifest) {
				manifest.Skills[0].RequestSchema.Resources[1].SourceFile = "other.json"
			},
		},
		{
			name: "resource pointer",
			mutate: func(manifest *api2.ArtifactManifest) {
				manifest.Skills[0].RequestSchema.Resources[0].Pointer = "#/components/schemas/Missing"
			},
		},
		{
			name:      "pinned version drift",
			snapshots: func(t *testing.T) []sl16.Snapshot { return []sl16.Snapshot{oas3Snapshot(t, driftedVersion)} },
		},
		{
			name:      "pinned publisher drift",
			snapshots: func(t *testing.T) []sl16.Snapshot { return []sl16.Snapshot{oas3Snapshot(t, driftedPublisher)} },
		},
		{
			name:      "missing pinned snapshot",
			snapshots: func(t *testing.T) []sl16.Snapshot { return nil },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			manifest := decodeManifest(t, artifact)
			if tc.mutate != nil {
				tc.mutate(&manifest)
			}
			snapshots := []sl16.Snapshot{oas3Snapshot(t, spec)}
			if tc.snapshots != nil {
				snapshots = tc.snapshots(t)
			}
			_, diagnostics := sl16.RecoverRequestSchemaRoots(manifest, snapshots)
			if len(diagnostics) == 0 {
				t.Fatal("artifact/pinned snapshot disagreement was accepted")
			}
		})
	}
}

func TestRuntimeRejectsExternalOAS3ClosureWithoutExport(t *testing.T) {
	spec := oas3Spec()
	artifact := buildOAS3Artifact(t, oas3SkillFiles(), spec)
	manifest := decodeManifest(t, artifact)
	manifest.DependencyClosure[0].SchemaExports = []api2.SchemaExportRef{{ID: oas3RootID, Dialect: "g4"}}
	if _, diagnostics := sl16.RecoverRequestSchemaRoots(manifest, []sl16.Snapshot{oas3Snapshot(t, spec)}); len(diagnostics) == 0 {
		t.Fatal("OAS3 root over a G.4-only closure was accepted")
	}
}
