package provider

// Cross-producer `/2` consumption loop: one Skill that consumes BOTH a real
// Publisher-native `connectionagent.io/interface-package/2` package (Capability
// + Callable + Schema exports) AND the interim SR-031 Schema-only `/2` bridge
// package (external OpenAPI 3.0 requestSchema root).
//
// This is the combined consumer evidence for the Compiler / Publisher /
// Source-Bundle loop. Set PUBLISHER_INTERFACE_PACKAGE and
// SR031_INTERFACE_PACKAGE; without both the test is skipped / NOT_RUN (the 3GPP
// YAML and the staged Publisher package are not redistributed here).
//
// The Skill's external requestSchema root comes from the SR-031 bridge, while its
// Operation binds a Publisher Capability. Passing this gate proves the two
// dependency kinds can be consumed by the same Build/Verify; it is not Provider
// 2.0.0 acceptance, not SR-031 acceptance and not an AC PASS.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

func TestCrossProducerAPIConsumptionLoop(t *testing.T) {
	publisherRoot := os.Getenv(publisherPackageEnv)
	sr031Root := os.Getenv(sr031PackageEnv)
	if publisherRoot == "" || sr031Root == "" {
		t.Skip(publisherPackageEnv + " and " + sr031PackageEnv + " are required: cross-producer /2 loop is NOT_RUN in this environment")
	}

	publisherManifest := publisherReadFile(t, publisherRoot, "package.json")
	publisherPackage, err := api2.DecodeInterfacePackageJSON(publisherManifest)
	if err != nil {
		t.Fatalf("decode Publisher package.json: %v", err)
	}
	if diagnostics := api2.ValidateInterfacePackage(publisherPackage); len(diagnostics) != 0 {
		t.Fatalf("Publisher /2 package invalid: %+v", diagnostics)
	}
	sr031Manifest := sr031ReadFile(t, sr031Root, "package.json")
	sr031Package, err := api2.DecodeInterfacePackageJSON(sr031Manifest)
	if err != nil {
		t.Fatalf("decode SR-031 package.json: %v", err)
	}
	if diagnostics := api2.ValidateInterfacePackage(sr031Package); len(diagnostics) != 0 {
		t.Fatalf("SR-031 /2 bridge package invalid: %+v", diagnostics)
	}
	if len(sr031Package.Exports) != 1 || sr031Package.Exports[0].Kind != "schema" {
		t.Fatalf("SR-031 bridge package must be Schema-only: %+v", sr031Package.Exports)
	}
	sr031RootExport := sr031Package.Exports[0]
	t.Logf("cross-producer loop: publisher=%s@%s sr031=%s@%s",
		publisherPackage.PackageID, publisherPackage.Version, sr031Package.PackageID, sr031Package.Version)

	// Resolve the Publisher exports: one Capability per node with its Callable.
	callables := map[string]api2.Export{}
	schemas := map[string]api2.Export{}
	capabilities := []api2.Export{}
	for _, export := range publisherPackage.Exports {
		switch export.Kind {
		case "callable":
			callables[export.ID] = export
		case "schema":
			schemas[export.ID] = export
		case "capability":
			capabilities = append(capabilities, export)
		}
	}
	if len(capabilities) == 0 {
		t.Fatal("Publisher package declares no Skill-facing Capability")
	}

	contractBuilder := strings.Builder{}
	contractBuilder.WriteString("dependencies:\n  provider: " + publisherPackage.PackageID +
		"\n  tgpp-common: " + sr031Package.PackageID +
		"\nrequestSchema: schemas/req.schema.yaml\ncapabilities:\n")
	for _, capability := range capabilities {
		contractBuilder.WriteString("  - " + capability.ID + "\n")
	}
	contractBuilder.WriteString("contexts:\n")
	procedureBuilder := strings.Builder{}
	procedureBuilder.WriteString("start: n01\ninputs:\n")
	type nodeFixture struct {
		capability string
		callable   api2.Export
		required   []string
	}
	nodes := []nodeFixture{}
	for index, capability := range capabilities {
		if len(capability.Callables) != 1 {
			t.Fatalf("capability %s must name exactly one Callable", capability.ID)
		}
		callable, ok := callables[capability.Callables[0]]
		if !ok {
			t.Fatalf("capability %s names an undeclared Callable", capability.ID)
		}
		inputSchema, ok := schemas[callable.InputSchemaRef]
		if !ok {
			t.Fatalf("callable %s inputSchemaRef is not exported", callable.ID)
		}
		contractBuilder.WriteString("  c" + pad(index+1) + ": provider::" + inputSchema.ID + "\n")
		required := packageRequiredRoot(t, filepath.Join(publisherRoot, filepath.FromSlash(inputSchema.Path)))
		for _, property := range required {
			procedureBuilder.WriteString("  " + packageInputName(index, property) + ": context.c" + pad(index+1) + "." + property + "\n")
		}
		nodes = append(nodes, nodeFixture{capability: capability.ID, callable: callable, required: required})
	}
	procedureBuilder.WriteString("nodes:\n")
	for index, node := range nodes {
		procedureBuilder.WriteString("  n" + pad(index+1) + ":\n    " + node.callable.CallableKind + ":\n      capability: " + node.capability + "\n")
		if len(node.required) == 0 {
			procedureBuilder.WriteString("      arguments: {}\n")
		} else {
			procedureBuilder.WriteString("      arguments:\n")
			for _, property := range node.required {
				procedureBuilder.WriteString("        " + property + ": inputs." + packageInputName(index, property) + "\n")
			}
		}
		procedureBuilder.WriteString("      routes:\n        SUCCEEDED: SUCCEEDED\n")
	}

	request := api2.BuildRequest{
		APIVersion:     api2.BuildRequestAPIVersion,
		LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{
			{Path: "skills/demo/SKILL.md", Bytes: []byte("---\nname: demo\ndescription: demo\n---\n")},
			{Path: "skills/demo/assurance/contract.yaml", Bytes: []byte(contractBuilder.String())},
			{Path: "skills/demo/assurance/procedure.yaml", Bytes: []byte(procedureBuilder.String())},
			{Path: "skills/demo/schemas/req.schema.yaml", Bytes: []byte("$ref: tgpp-common::" + sr031RootExport.ID + "\n")},
		},
		ResolvedDependencies: []api2.ResolvedDependency{
			{
				DependencyID: "provider", Kind: api2.DependencyKindInterfacePackage,
				StablePackageID: publisherPackage.PackageID, Version: publisherPackage.Version,
				Publisher: publisherPackage.Publisher, LanguageTarget: api2.LanguageTarget,
				InterfacePackagePath: "manifest.json",
				Files:                publisherSnapshotFiles(t, publisherRoot, publisherManifest, publisherPackage),
			},
			{
				DependencyID: "tgpp-common", Kind: api2.DependencyKindInterfacePackage,
				StablePackageID: sr031Package.PackageID, Version: sr031Package.Version,
				Publisher: sr031Package.Publisher, LanguageTarget: api2.LanguageTarget,
				InterfacePackagePath: "manifest.json",
				Files:                sr031SnapshotFiles(t, sr031Root, sr031Manifest, sr031Package),
			},
		},
	}

	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("cross-producer /2 build failed: %+v", result.Diagnostics)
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
	if handoffDir := os.Getenv("ARTIFACT_HANDOFF_DIR"); handoffDir != "" {
		emitArtifactHandoff(t, handoffDir, artifact, manifest)
	}

	skill := manifest.Skills[0]
	if len(skill.CapabilityBindings) != len(capabilities) {
		t.Fatalf("capability bindings = %d, want %d", len(skill.CapabilityBindings), len(capabilities))
	}
	if skill.RequestSchema == nil || skill.RequestSchema.RootDialect != "openapi-3.0" {
		t.Fatalf("artifact requestSchema = %+v, want external openapi-3.0 root", skill.RequestSchema)
	}
	if len(skill.RequestSchema.Resources) == 0 {
		t.Fatal("artifact requestSchema carries no pinned resources")
	}
	if len(manifest.DependencyClosure) != 2 {
		t.Fatalf("dependency closure = %d entries, want 2 (provider + tgpp-common)", len(manifest.DependencyClosure))
	}
	byDependency := map[string]api2.Dependency{}
	for _, dependency := range manifest.DependencyClosure {
		byDependency[dependency.DependencyID] = dependency
	}
	providerClosure, ok := byDependency["provider"]
	if !ok || len(providerClosure.CallableExports) < len(capabilities) {
		t.Fatalf("provider closure = %+v", providerClosure)
	}
	sourceBundleClosure, ok := byDependency["tgpp-common"]
	if !ok {
		t.Fatalf("tgpp-common closure missing: %+v", manifest.DependencyClosure)
	}
	if len(sourceBundleClosure.CallableExports) != 0 {
		t.Fatalf("schema-only dependency produced Callable exports: %+v", sourceBundleClosure.CallableExports)
	}
	for _, file := range manifest.OutputFiles {
		if strings.Contains(file.Path, "openapi-source") {
			t.Fatalf("original OAS3 document leaked into artifact outputs: %s", file.Path)
		}
	}
	if strings.Contains(string(artifact["manifest.json"]), "sha256") || strings.Contains(string(artifact["manifest.json"]), "digest") {
		t.Fatal("artifact manifest must not contain digest fields")
	}
}

func publisherSnapshotFiles(t *testing.T, root string, manifestBytes []byte, pkg api2.InterfacePackage) []api2.SnapshotFile {
	t.Helper()
	files := []api2.SnapshotFile{{Path: "manifest.json", Bytes: manifestBytes}}
	for _, file := range pkg.Files {
		if file.Path == "manifest.json" {
			continue
		}
		files = append(files, api2.SnapshotFile{Path: file.Path, Bytes: publisherReadFile(t, root, file.Path)})
	}
	return files
}

// emitArtifactHandoff writes the deterministic Build/Verify artifact tree plus a
// provenance note. It exists so the Runtime consumer can be exercised against a
// real Compiler-produced `/2` artifact. ARTIFACT_HANDOFF_DIR is never set in CI
// by default; the emitted tree is TEST_FIXTURE_ONLY and must not be cited as a
// Compiler Golden or product release evidence.
func emitArtifactHandoff(t *testing.T, dir string, artifact map[string][]byte, manifest api2.ArtifactManifest) {
	t.Helper()
	artifactDir := filepath.Join(dir, "artifact")
	if err := os.MkdirAll(artifactDir, 0o755); err != nil {
		t.Fatalf("create handoff artifact dir: %v", err)
	}
	paths := make([]string, 0, len(artifact))
	for path := range artifact {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		target := filepath.Join(artifactDir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("create handoff artifact subdir: %v", err)
		}
		if err := os.WriteFile(target, artifact[path], 0o644); err != nil {
			t.Fatalf("write handoff artifact file: %v", err)
		}
	}
	provenance := map[string]any{
		"note":           "TEST_FIXTURE_ONLY: Compiler-produced /2 artifact handoff for the Runtime consumer; not a Compiler Golden, not a release.",
		"apiVersion":     manifest.APIVersion,
		"languageTarget": manifest.LanguageTarget,
		"generator":      manifest.Generator,
		"skills":         len(manifest.Skills),
		"dependencies":   manifest.DependencyClosure,
		"outputFiles":    manifest.OutputFiles,
		"requestSchema":  manifest.Skills[0].RequestSchema,
	}
	// COMPILER_COMMIT pins which Compiler contract commit produced this handoff.
	// CI sets it explicitly so the Runtime drift guard remains deterministic even
	// though a pull-request run executes on the PR head commit.
	if commit := strings.TrimSpace(os.Getenv("COMPILER_COMMIT")); commit != "" {
		provenance["compilerCommit"] = commit
	}
	raw, err := json.MarshalIndent(provenance, "", "  ")
	if err != nil {
		t.Fatalf("marshal handoff provenance: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "provenance.json"), append(raw, '\n'), 0o644); err != nil {
		t.Fatalf("write handoff provenance: %v", err)
	}
}
