package provider

// Real Publisher-produced `connectionagent.io/interface-package/2` consumption.
//
// Unlike TestRealProviderCandidateConsumption (which derives a /2 manifest from
// the legacy v1alpha1 candidate), this gate consumes the Publisher's *native* `/2`
// manifest byte-for-byte. It proves the Compiler side of the Publisher -> Compiler
// hand-off against the frozen `contracts/2/interface-package.schema.json`.
//
// Set PUBLISHER_INTERFACE_PACKAGE to the directory that contains the Publisher's
// `package.json` plus its declared files (e.g.
// `ca-client-tools-release generate --out dist/interface-package-2` produces
// `dist/interface-package-2/interface`, and that `interface` directory is the value
// to pass). Without the variable the test is skipped / NOT_RUN, never PASS.
//
// Passing this gate makes the package consumable, not qualified: Provider 2.0.0
// acceptance and G0-06 stay MISSING.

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

const publisherPackageEnv = "PUBLISHER_INTERFACE_PACKAGE"

func publisherReadFile(t *testing.T, root, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

// schemaExportPath resolves one Schema export id to its package-relative path.
func schemaExportPath(t *testing.T, pkg api2.InterfacePackage, id string) string {
	t.Helper()
	for _, export := range pkg.Exports {
		if export.Kind == "schema" && export.ID == id {
			return export.Path
		}
	}
	t.Fatalf("interface package does not export Schema %s", id)
	return ""
}

func packageRequiredRoot(t *testing.T, path string) []string {
	t.Helper()
	var document struct {
		Type     string   `json:"type"`
		Required []string `json:"required"`
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read schema %s: %v", path, err)
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode schema %s: %v", path, err)
	}
	if document.Type != "object" {
		t.Fatalf("schema %s type = %q, want object", path, document.Type)
	}
	required := append([]string{}, document.Required...)
	sort.Strings(required)
	return required
}

func packageInputName(index int, property string) string {
	sanitized := make([]rune, 0, len(property))
	for _, r := range property {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			sanitized = append(sanitized, r)
		default:
			sanitized = append(sanitized, '_')
		}
	}
	return "in" + pad(index+1) + "_" + string(sanitized)
}

func TestRealPublisherInterfacePackage(t *testing.T) {
	root := os.Getenv(publisherPackageEnv)
	if root == "" {
		t.Skip(publisherPackageEnv + " is not set: real Publisher /2 package consumption is NOT_RUN in this environment")
	}

	manifestBytes := publisherReadFile(t, root, "package.json")
	pkg, err := api2.DecodeInterfacePackageJSON(manifestBytes)
	if err != nil {
		t.Fatalf("decode Publisher package.json: %v", err)
	}
	if diagnostics := api2.ValidateInterfacePackage(pkg); len(diagnostics) != 0 {
		t.Fatalf("Publisher /2 interface package invalid: %+v", diagnostics)
	}
	if pkg.APIVersion != api2.InterfacePackageAPIVersion {
		t.Fatalf("apiVersion = %q, want %q", pkg.APIVersion, api2.InterfacePackageAPIVersion)
	}
	if pkg.LanguageTarget != api2.LanguageTarget {
		t.Fatalf("languageTarget = %q, want %q", pkg.LanguageTarget, api2.LanguageTarget)
	}
	if pkg.Publisher.ID == "" || pkg.Publisher.Kind == "" {
		t.Fatalf("publisher identity incomplete: %+v", pkg.Publisher)
	}
	t.Logf("Publisher package: %s@%s (%s) publisher=%s/%s, %d exports, %d files",
		pkg.PackageID, pkg.Version, pkg.APIVersion, pkg.Publisher.ID, pkg.Publisher.Kind,
		len(pkg.Exports), len(pkg.Files))

	callables := map[string]api2.Export{}
	schemas := map[string]api2.Export{}
	capabilities := []api2.Export{}
	for _, export := range pkg.Exports {
		switch export.Kind {
		case "callable":
			callables[export.ID] = export
		case "schema":
			schemas[export.ID] = export
		case "capability":
			capabilities = append(capabilities, export)
		case "evidenceGuarantee":
			// No Predicate evidence link is exercised in this gate.
		default:
			t.Fatalf("unexpected export kind %q", export.Kind)
		}
	}
	if len(capabilities) == 0 {
		t.Fatal("Publisher package declares no Skill-facing Capability")
	}
	if len(pkg.Files) == 0 {
		t.Fatal("Publisher package declares no files")
	}

	// Build one node per Capability from the native manifest only.
	type nodeFixture struct {
		kind       string
		capability string
		owner      string
		callable   api2.Export
		required   []string
	}
	nodes := []nodeFixture{}
	contractBuilder := strings.Builder{}
	contractBuilder.WriteString("dependencies:\n  provider: " + pkg.PackageID + "\ncontexts:\n")
	for index, capability := range capabilities {
		if len(capability.Callables) != 1 {
			t.Fatalf("capability %s must name exactly one Callable", capability.ID)
		}
		callable, ok := callables[capability.Callables[0]]
		if !ok {
			t.Fatalf("capability %s names an undeclared Callable %s", capability.ID, capability.Callables[0])
		}
		if callable.CallableKind != "operation" && callable.CallableKind != "observation" {
			t.Fatalf("callable %s has unsupported kind %q", callable.ID, callable.CallableKind)
		}
		if callable.Effect != "READ" && callable.Effect != "MUTATION" {
			t.Fatalf("callable %s has unsupported effect %q", callable.ID, callable.Effect)
		}
		if callable.CallableKind == "observation" && callable.Effect != "READ" {
			t.Fatalf("observation %s must be READ", callable.ID)
		}
		inputSchema, ok := schemas[callable.InputSchemaRef]
		if !ok {
			t.Fatalf("callable %s inputSchemaRef %s is not exported", callable.ID, callable.InputSchemaRef)
		}
		if _, ok := schemas[callable.OutputSchemaRef]; !ok {
			t.Fatalf("callable %s outputSchemaRef %s is not exported", callable.ID, callable.OutputSchemaRef)
		}
		contractBuilder.WriteString("  c" + pad(index+1) + ": provider::" + inputSchema.ID + "\n")
		nodes = append(nodes, nodeFixture{
			kind: callable.CallableKind, capability: capability.ID, owner: callable.Owner,
			callable: callable,
			required: packageRequiredRoot(t, filepath.Join(root, filepath.FromSlash(schemaExportPath(t, pkg, inputSchema.ID)))),
		})
	}
	contractBuilder.WriteString("capabilities:\n")
	for _, capability := range capabilities {
		contractBuilder.WriteString("  - " + capability.ID + "\n")
	}

	procedureBuilder := strings.Builder{}
	procedureBuilder.WriteString("start: n01\ninputs:\n")
	for index, node := range nodes {
		for _, property := range node.required {
			procedureBuilder.WriteString("  " + packageInputName(index, property) + ": context.c" + pad(index+1) + "." + property + "\n")
		}
	}
	procedureBuilder.WriteString("nodes:\n")
	for index, node := range nodes {
		procedureBuilder.WriteString("  n" + pad(index+1) + ":\n    " + node.kind + ":\n      capability: " + node.capability + "\n")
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

	snapshot := []api2.SnapshotFile{{Path: "manifest.json", Bytes: manifestBytes}}
	for _, file := range pkg.Files {
		if file.Path == "manifest.json" {
			continue
		}
		snapshot = append(snapshot, api2.SnapshotFile{Path: file.Path, Bytes: publisherReadFile(t, root, file.Path)})
	}

	request := api2.BuildRequest{
		APIVersion:     api2.BuildRequestAPIVersion,
		LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{
			{Path: "skills/demo/SKILL.md", Bytes: []byte("---\nname: demo\ndescription: demo\n---\n")},
			{Path: "skills/demo/assurance/contract.yaml", Bytes: []byte(contractBuilder.String())},
			{Path: "skills/demo/assurance/procedure.yaml", Bytes: []byte(procedureBuilder.String())},
		},
		ResolvedDependencies: []api2.ResolvedDependency{{
			DependencyID:         "provider",
			Kind:                 api2.DependencyKindInterfacePackage,
			StablePackageID:      pkg.PackageID,
			Version:              pkg.Version,
			Publisher:            pkg.Publisher,
			LanguageTarget:       api2.LanguageTarget,
			InterfacePackagePath: "manifest.json",
			Files:                snapshot,
		}},
	}

	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("native Publisher package build failed: %+v", result.Diagnostics)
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

	skill := manifest.Skills[0]
	if len(skill.CapabilityBindings) != len(capabilities) {
		t.Fatalf("capability bindings = %d, want %d", len(skill.CapabilityBindings), len(capabilities))
	}
	bindingByCapability := map[string]api2.CapabilityBinding{}
	for _, binding := range skill.CapabilityBindings {
		bindingByCapability[binding.CapabilityID] = binding
	}
	for _, node := range nodes {
		binding, ok := bindingByCapability[node.capability]
		if !ok {
			t.Fatalf("missing capability binding: %s", node.capability)
		}
		if binding.CallableID != node.callable.ID || binding.Kind != node.callable.CallableKind ||
			binding.Effect != node.callable.Effect || binding.Owner != node.owner {
			t.Fatalf("binding disagrees with the native Publisher export: %+v", binding)
		}
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("dependency closure = %+v", manifest.DependencyClosure)
	}
	closure := manifest.DependencyClosure[0]
	if closure.DependencyID != "provider" || closure.StablePackageID != pkg.PackageID || closure.Version != pkg.Version {
		t.Fatalf("closure identity = %+v", closure)
	}
	if len(closure.CallableExports) < len(capabilities) {
		t.Fatalf("closure callables = %d, want at least %d", len(closure.CallableExports), len(capabilities))
	}
	if len(closure.SchemaExports) == 0 {
		t.Fatal("closure carries no Schema exports")
	}
	if strings.Contains(string(artifact["manifest.json"]), "sha256") || strings.Contains(string(artifact["manifest.json"]), "digest") {
		t.Fatal("artifact manifest must not contain digest fields")
	}
}
