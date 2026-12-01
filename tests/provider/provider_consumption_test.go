package provider

// Real ca-client-tools Provider 2.0.0-rc.1 candidate consumption.
//
// The current Publisher candidate is still emitted as
// `connectionagent.io/interface-package/v1alpha1` (languageTarget v1alpha5,
// toolcatalog/v1alpha4). Compiler /2 has no compatibility path for that shape,
// so this test derives a TEST_FIXTURE_ONLY `interface-package/2` manifest from
// the real staged candidate files and then consumes it through the real /2
// pipeline: Check -> Capability Link -> Build -> Verify.
//
// What is real: the Provider candidate's capability membership, callable
// identities, kind/effect and the exact query/output Schema bytes.
// What is derived: only the /2 manifest wrapper (the Publisher does not emit
// /2 yet). This is not Provider 2.0.0 acceptance, it does not change G0-06, and
// it never substitutes for a released Publisher Interface Package.
//
// Set PROVIDER_RC_PACKAGE to the staged `.../interface` directory. Without it
// the test is skipped / NOT_RUN, exactly like the real Owner gate.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

const providerEnv = "PROVIDER_RC_PACKAGE"

// v1Package is the subset of the staged v1alpha1 Publisher manifest this test
// reads.
type v1Package struct {
	APIVersion     string `json:"apiVersion"`
	PackageID      string `json:"packageId"`
	Version        string `json:"version"`
	LanguageTarget string `json:"languageTarget"`
	Publisher      string `json:"publisher"`
	Exports        []struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
		Path string `json:"path"`
	} `json:"exports"`
	Files []struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
}

type v1Capabilities struct {
	Capabilities []struct {
		ID      string `json:"id"`
		Members []struct {
			CallableID string `json:"callableId"`
		} `json:"members"`
	} `json:"capabilities"`
}

type v1Contract struct {
	Kind               string
	ID                 string
	Effect             string
	QueryContextSchema string
	OutputSchema       string
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func decodeJSON(t *testing.T, path string, out any) {
	t.Helper()
	if err := json.Unmarshal(readFile(t, path), out); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
}

func yamlChild(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Value == key {
			return node.Content[index+1]
		}
	}
	return nil
}

func yamlScalar(node *yaml.Node) string {
	if node == nil || node.Kind != yaml.ScalarNode {
		return ""
	}
	return node.Value
}

func yamlSequence(node *yaml.Node) []*yaml.Node {
	if node == nil || node.Kind != yaml.SequenceNode {
		return nil
	}
	return node.Content
}

// parseToolCatalog reads the v1alpha4 tool catalog and returns its contracts in
// file order.
func parseToolCatalog(t *testing.T, path string) (string, []v1Contract) {
	t.Helper()
	root, err := yaml.Parse(readFile(t, path))
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	owner := yamlScalar(yamlChild(yamlChild(root, "metadata"), "owner"))
	contracts := []v1Contract{}
	for _, node := range yamlSequence(yamlChild(yamlChild(root, "spec"), "contracts")) {
		contracts = append(contracts, v1Contract{
			Kind:               yamlScalar(yamlChild(node, "kind")),
			ID:                 yamlScalar(yamlChild(node, "id")),
			Effect:             yamlScalar(yamlChild(node, "effect")),
			QueryContextSchema: yamlScalar(yamlChild(yamlChild(node, "queryContextSchema"), "$ref")),
			OutputSchema:       yamlScalar(yamlChild(yamlChild(node, "outputSchema"), "$ref")),
		})
	}
	return owner, contracts
}

// requiredRootProperties returns the sorted root `required` property names of
// one Provider Schema. CA-SL 1.6.0 §5.3/§6.2 requires the Operation/Observation
// arguments map to match the target Callable Input Schema.
func requiredRootProperties(t *testing.T, path string) []string {
	t.Helper()
	var document struct {
		Type     string   `json:"type"`
		Required []string `json:"required"`
	}
	decodeJSON(t, path, &document)
	required := append([]string{}, document.Required...)
	sort.Strings(required)
	return required
}

func TestRealProviderCandidateConsumption(t *testing.T) {
	root := os.Getenv(providerEnv)
	if root == "" {
		t.Skip(providerEnv + " is not set: real Provider candidate consumption is NOT_RUN in this environment")
	}

	var candidate v1Package
	decodeJSON(t, filepath.Join(root, "package.json"), &candidate)
	if candidate.APIVersion != "connectionagent.io/interface-package/v1alpha1" ||
		candidate.LanguageTarget != "connectionagent.io/v1alpha5" {
		t.Fatalf("unexpected staged candidate identity: %+v", candidate)
	}
	var capabilities v1Capabilities
	decodeJSON(t, filepath.Join(root, "capabilities.json"), &capabilities)
	catalogOwner, contracts := parseToolCatalog(t, filepath.Join(root, "tool-catalog.yaml"))
	contractByID := map[string]v1Contract{}
	for _, contract := range contracts {
		contractByID[contract.ID] = contract
	}
	if len(capabilities.Capabilities) == 0 {
		t.Fatal("staged candidate declares no capabilities")
	}
	t.Logf("provider candidate: %s@%s (%s), %d capabilities, %d catalog contracts, %d schema exports",
		candidate.PackageID, candidate.Version, candidate.APIVersion,
		len(capabilities.Capabilities), len(contracts), len(candidate.Exports))

	// Derive the /2 Interface Package wrapper from the real candidate files.
	files := map[string]bool{"manifest.json": true}
	schemaExports := []api2.Export{}
	for _, export := range candidate.Exports {
		if export.Kind != "Schema" {
			continue
		}
		schemaExports = append(schemaExports, api2.Export{
			Kind: "schema", ID: export.ID, Owner: catalogOwner, Dialect: "g4", Path: export.Path,
		})
		files[export.Path] = true
	}
	for _, file := range candidate.Files {
		files[file.Path] = true
	}

	derived := api2.InterfacePackage{
		APIVersion: api2.InterfacePackageAPIVersion, PackageID: candidate.PackageID,
		Version: candidate.Version, LanguageTarget: api2.LanguageTarget,
		Publisher:    api2.Publisher{ID: candidate.PackageID, Kind: "provider"},
		Dependencies: []api2.PackageEdge{},
		Exports:      []api2.Export{},
		Files:        []api2.FileEntry{},
	}
	callableIDs := map[string]bool{}
	for _, capability := range capabilities.Capabilities {
		if len(capability.Members) != 1 {
			t.Fatalf("candidate capability %s does not have exactly one callable", capability.ID)
		}
		callableID := capability.Members[0].CallableID
		callableIDs[callableID] = true
		derived.Exports = append(derived.Exports,
			api2.Export{Kind: "capability", ID: capability.ID, Owner: catalogOwner, Callables: []string{callableID}},
		)
	}
	for _, contract := range contracts {
		if !callableIDs[contract.ID] {
			continue
		}
		if contract.Kind != "operation" && contract.Kind != "observation" {
			t.Fatalf("candidate callable %s has unsupported kind %q", contract.ID, contract.Kind)
		}
		if contract.Effect != "READ" && contract.Effect != "MUTATION" {
			t.Fatalf("candidate callable %s has unsupported effect %q", contract.ID, contract.Effect)
		}
		if contract.Kind == "observation" && contract.Effect != "READ" {
			t.Fatalf("candidate observation %s must be READ", contract.ID)
		}
		derived.Exports = append(derived.Exports, api2.Export{
			Kind: "callable", ID: contract.ID, Owner: catalogOwner,
			CallableKind: contract.Kind, Effect: contract.Effect,
			InputSchemaRef: contract.QueryContextSchema, OutputSchemaRef: contract.OutputSchema,
		})
	}
	derived.Exports = append(derived.Exports, schemaExports...)
	filePaths := make([]string, 0, len(files))
	for path := range files {
		filePaths = append(filePaths, path)
	}
	sort.Strings(filePaths)
	for _, path := range filePaths {
		derived.Files = append(derived.Files, api2.FileEntry{Path: path})
	}
	if diagnostics := api2.ValidateInterfacePackage(derived); len(diagnostics) != 0 {
		t.Fatalf("derived /2 interface package invalid: %+v", diagnostics)
	}
	manifestBytes, err := json.Marshal(derived)
	if err != nil {
		t.Fatalf("marshal derived manifest: %v", err)
	}

	// Build the Skill side: one node per candidate Capability. Required Callable
	// inputs are bound from the exact candidate Schema exports through Host
	// Context, so the arguments maps satisfy CA-SL 1.6.0 §5.3/§6.2.
	contractBuilder := strings.Builder{}
	contractBuilder.WriteString("dependencies:\n  provider: " + candidate.PackageID + "\ncontexts:\n")
	procedureBuilder := strings.Builder{}
	type nodeFixture struct {
		kind       string
		capability string
		required   []string
	}
	nodes := []nodeFixture{}
	for index, capability := range capabilities.Capabilities {
		callableID := capability.Members[0].CallableID
		contract, ok := contractByID[callableID]
		if !ok {
			t.Fatalf("candidate capability %s names a callable absent from the tool catalog: %s", capability.ID, callableID)
		}
		contextName := "c" + pad(index+1)
		contractBuilder.WriteString("  " + contextName + ": provider::" + contract.QueryContextSchema + "\n")
		inputSchemaPath := schemaPathForRef(t, &candidate, contract.QueryContextSchema)
		nodes = append(nodes, nodeFixture{
			kind: contract.Kind, capability: capability.ID,
			required: requiredRootProperties(t, filepath.Join(root, filepath.FromSlash(inputSchemaPath))),
		})
	}
	contractBuilder.WriteString("capabilities:\n")
	for _, capability := range capabilities.Capabilities {
		contractBuilder.WriteString("  - " + capability.ID + "\n")
	}

	procedureBuilder.WriteString("start: n01\ninputs:\n")
	for index, node := range nodes {
		for _, property := range node.required {
			procedureBuilder.WriteString("  " + providerInputName(index, property) + ": context.c" + pad(index+1) + "." + property + "\n")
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
				procedureBuilder.WriteString("        " + property + ": inputs." + providerInputName(index, property) + "\n")
			}
		}
		procedureBuilder.WriteString("      routes:\n        SUCCEEDED: SUCCEEDED\n")
	}

	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{
			{Path: "skills/demo/SKILL.md", Bytes: []byte("---\nname: demo\ndescription: demo\n---\n")},
			{Path: "skills/demo/assurance/contract.yaml", Bytes: []byte(contractBuilder.String())},
			{Path: "skills/demo/assurance/procedure.yaml", Bytes: []byte(procedureBuilder.String())},
		},
		ResolvedDependencies: []api2.ResolvedDependency{{
			DependencyID: "provider", Kind: api2.DependencyKindInterfacePackage,
			StablePackageID: candidate.PackageID, Version: candidate.Version,
			Publisher:            api2.Publisher{ID: candidate.PackageID, Kind: "provider"},
			LanguageTarget:       api2.LanguageTarget,
			InterfacePackagePath: "manifest.json",
			Files:                snapshotFiles(t, root, manifestBytes, filePaths),
		}},
	}

	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("provider candidate build failed: %+v", result.Diagnostics)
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
	if len(skill.CapabilityBindings) != len(capabilities.Capabilities) {
		t.Fatalf("capability bindings = %d, want %d", len(skill.CapabilityBindings), len(capabilities.Capabilities))
	}
	bindingByCapability := map[string]api2.CapabilityBinding{}
	for _, binding := range skill.CapabilityBindings {
		bindingByCapability[binding.CapabilityID] = binding
	}
	for _, capability := range capabilities.Capabilities {
		binding, ok := bindingByCapability[capability.ID]
		if !ok {
			t.Fatalf("missing capability binding: %s", capability.ID)
		}
		callableID := capability.Members[0].CallableID
		contract := contractByID[callableID]
		if binding.CallableID != callableID || binding.Kind != contract.Kind ||
			binding.Effect != contract.Effect || binding.Owner != catalogOwner {
			t.Fatalf("binding disagrees with the candidate contract: %+v", binding)
		}
		if contract.Kind == "observation" && binding.Effect != "READ" {
			t.Fatalf("observation binding is not READ: %+v", binding)
		}
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("dependency closure = %+v", manifest.DependencyClosure)
	}
	closure := manifest.DependencyClosure[0]
	if closure.DependencyID != "provider" || closure.StablePackageID != candidate.PackageID || closure.Version != candidate.Version {
		t.Fatalf("closure identity = %+v", closure)
	}
	if len(closure.CallableExports) != len(capabilities.Capabilities) {
		t.Fatalf("closure callables = %d, want %d", len(closure.CallableExports), len(capabilities.Capabilities))
	}
	if len(closure.SchemaExports) != len(schemaExports) {
		t.Fatalf("closure schemas = %d, want %d", len(closure.SchemaExports), len(schemaExports))
	}
	if strings.Contains(string(artifact["manifest.json"]), "sha256") || strings.Contains(string(artifact["manifest.json"]), "digest") {
		t.Fatal("artifact manifest must not contain digest fields")
	}
}

// schemaPathForRef resolves one candidate Schema export id to its package path.
func schemaPathForRef(t *testing.T, candidate *v1Package, ref string) string {
	t.Helper()
	for _, export := range candidate.Exports {
		if export.Kind == "Schema" && export.ID == ref {
			return export.Path
		}
	}
	t.Fatalf("candidate Schema export does not resolve: %s", ref)
	return ""
}

func providerInputName(index int, property string) string {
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

func pad(value int) string {
	if value < 10 {
		return "0" + string(rune('0'+value))
	}
	return string(rune('0'+value/10)) + string(rune('0'+value%10))
}

func snapshotFiles(t *testing.T, root string, manifestBytes []byte, filePaths []string) []api2.SnapshotFile {
	t.Helper()
	files := []api2.SnapshotFile{{Path: "manifest.json", Bytes: manifestBytes}}
	for _, path := range filePaths {
		if path == "manifest.json" {
			continue
		}
		files = append(files, api2.SnapshotFile{Path: path, Bytes: readFile(t, filepath.Join(root, filepath.FromSlash(path)))})
	}
	return files
}
