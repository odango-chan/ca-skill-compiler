package provider

// Real SR-031 Source Bundle consumption through the interim Schema-only
// `connectionagent.io/interface-package/2` bridge.
//
// The SR-031 publisher (ca-skills) can derive a Schema-only Interface Package
// from a built Source Bundle: one `schema` export selects the audited requestBody
// root via `dialect: openapi-3.0` + `pointer`, and every audited YAML document is
// declared in `files[]` byte-for-byte (see
// ca-skills `scripts/sr031_schema_only_package.py`).
//
// Set SR031_INTERFACE_PACKAGE to that package directory (containing package.json
// and openapi-source/). Without the variable this test is skipped / NOT_RUN: the
// 3GPP YAML documents are not redistributed in this repository. A passing gate
// proves the interim bridge is consumable, not SR-031 / Compiler / Provider
// acceptance, and does not change any AC.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

const sr031PackageEnv = "SR031_INTERFACE_PACKAGE"

func sr031ReadFile(t *testing.T, root, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

// TestRealSR031SchemaOnlyPackage consumes a real SR-031 -> /2 bridge package and
// proves the external OpenAPI 3.0 requestSchema root links through the pinned
// snapshot and builds a deterministic artifact.
func TestRealSR031SchemaOnlyPackage(t *testing.T) {
	root := os.Getenv(sr031PackageEnv)
	if root == "" {
		t.Skip(sr031PackageEnv + " is not set: SR-031 bridge package consumption is NOT_RUN in this environment")
	}

	manifestBytes := sr031ReadFile(t, root, "package.json")
	pkg, err := api2.DecodeInterfacePackageJSON(manifestBytes)
	if err != nil {
		t.Fatalf("decode SR-031 bridge package.json: %v", err)
	}
	if diagnostics := api2.ValidateInterfacePackage(pkg); len(diagnostics) != 0 {
		t.Fatalf("SR-031 bridge package invalid: %+v", diagnostics)
	}
	if pkg.APIVersion != api2.InterfacePackageAPIVersion || pkg.LanguageTarget != api2.LanguageTarget {
		t.Fatalf("unexpected bridge package identity: %s / %s", pkg.APIVersion, pkg.LanguageTarget)
	}
	if pkg.Publisher.Kind != "3gpp-common" {
		t.Fatalf("bridge publisher kind = %q, want 3gpp-common", pkg.Publisher.Kind)
	}
	if len(pkg.Exports) != 1 || pkg.Exports[0].Kind != "schema" {
		t.Fatalf("bridge package must be Schema-only with exactly one root export: %+v", pkg.Exports)
	}
	rootExport := pkg.Exports[0]
	if rootExport.Dialect != "openapi-3.0" {
		t.Fatalf("root export dialect = %q", rootExport.Dialect)
	}
	if !strings.HasPrefix(rootExport.Pointer, "#/components/schemas/") {
		t.Fatalf("root export pointer = %q, want an exact #/components/schemas/... pointer", rootExport.Pointer)
	}
	if len(pkg.Files) < 1 {
		t.Fatal("bridge package declares no files")
	}
	if strings.Contains(string(manifestBytes), "sha256") || strings.Contains(string(manifestBytes), "digest") {
		t.Fatal("bridge package must not contain digest fields")
	}
	t.Logf("SR-031 bridge package: %s@%s owner=%s root=%s%s (%d files)",
		pkg.PackageID, pkg.Version, rootExport.Owner, rootExport.Path, rootExport.Pointer, len(pkg.Files))

	// The bridge package is a declared dependency; the requestSchema root is a
	// pure `$ref` alias to the exact Schema export, never a rewritten copy.
	alias := "tgpp-common"
	contract := "dependencies:\n  " + alias + ": " + pkg.PackageID + "\nrequestSchema: schemas/req.schema.yaml\n"
	request := api2.BuildRequest{
		APIVersion:     api2.BuildRequestAPIVersion,
		LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{
			{Path: "skills/demo/SKILL.md", Bytes: []byte("---\nname: demo\ndescription: demo\n---\n")},
			{Path: "skills/demo/assurance/contract.yaml", Bytes: []byte(contract)},
			{Path: "skills/demo/schemas/req.schema.yaml", Bytes: []byte("$ref: " + alias + "::" + rootExport.ID + "\n")},
		},
		ResolvedDependencies: []api2.ResolvedDependency{{
			DependencyID:         alias,
			Kind:                 api2.DependencyKindInterfacePackage,
			StablePackageID:      pkg.PackageID,
			Version:              pkg.Version,
			Publisher:            pkg.Publisher,
			LanguageTarget:       api2.LanguageTarget,
			InterfacePackagePath: "manifest.json",
			Files:                sr031SnapshotFiles(t, root, manifestBytes, pkg),
		}},
	}

	checkResult, diagnostics := sl16.CheckRequest(request)
	if checkResult == nil {
		t.Fatalf("check returned no result: %+v", diagnostics)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == "error" {
			t.Fatalf("SR-031 bridge package failed static admission: %+v", diagnostics)
		}
	}
	if len(checkResult.Skills) != 1 {
		t.Fatalf("checked skills = %d, want 1", len(checkResult.Skills))
	}
	linked := checkResult.Skills[0]
	if linked.ExternalRequestSchema == nil {
		t.Fatal("external requestSchema root alias was not linked")
	}
	if linked.ExternalRequestSchema.DependencyID != alias || linked.ExternalRequestSchema.ExportID != rootExport.ID {
		t.Fatalf("external requestSchema link = %+v", linked.ExternalRequestSchema)
	}

	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("SR-031 bridge package build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("decode artifact manifest: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("artifact manifest invalid: %+v", diagnostics)
	}
	if diagnostics := sl16.VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("verify failed: %+v", diagnostics)
	}
	if len(manifest.Skills) != 1 || len(manifest.Skills[0].CapabilityBindings) != 0 {
		t.Fatalf("schema-only root skill must carry no capability bindings: %+v", manifest.Skills)
	}
	schema := manifest.Skills[0].RequestSchema
	if schema == nil {
		t.Fatal("artifact has no requestSchema descriptor")
	}
	if schema.RootDialect != "openapi-3.0" {
		t.Fatalf("artifact requestSchema rootDialect = %q", schema.RootDialect)
	}
	if len(schema.Resources) == 0 {
		t.Fatal("artifact requestSchema carries no pinned resources")
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("dependency closure = %+v", manifest.DependencyClosure)
	}
	closure := manifest.DependencyClosure[0]
	if closure.DependencyID != alias || closure.StablePackageID != pkg.PackageID || closure.Version != pkg.Version {
		t.Fatalf("closure identity = %+v", closure)
	}
	if len(closure.SchemaExports) == 0 {
		t.Fatal("closure carries no Schema exports")
	}
	if len(closure.CallableExports) != 0 {
		t.Fatalf("schema-only dependency produced Callable exports: %+v", closure.CallableExports)
	}
	// The original OAS3 bytes are snapshot inputs, never artifact outputs.
	for _, file := range manifest.OutputFiles {
		if strings.Contains(file.Path, "openapi-source") {
			t.Fatalf("original OAS3 document leaked into artifact outputs: %s", file.Path)
		}
	}
	if strings.Contains(string(artifact["manifest.json"]), "sha256") || strings.Contains(string(artifact["manifest.json"]), "digest") {
		t.Fatal("artifact manifest must not contain digest fields")
	}
}

func sr031SnapshotFiles(t *testing.T, root string, manifestBytes []byte, pkg api2.InterfacePackage) []api2.SnapshotFile {
	t.Helper()
	files := []api2.SnapshotFile{{Path: "manifest.json", Bytes: manifestBytes}}
	for _, file := range pkg.Files {
		if file.Path == "manifest.json" {
			continue
		}
		files = append(files, api2.SnapshotFile{Path: file.Path, Bytes: sr031ReadFile(t, root, file.Path)})
	}
	return files
}
