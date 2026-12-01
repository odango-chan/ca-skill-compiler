package owner

// Real MAS Owner 1.6.0 consumption gate.
//
// This is a Compiler-side TEST_FIXTURE_ONLY derivation: the published Owner
// package is real, but the connectionagent.io/interface-package/2 manifest is
// normalized here because the Publisher (ca-client-tools) 1.6.0 Interface
// Package is not released yet. It therefore proves Compiler binding against the
// real Owner release, not a formal Publisher Interface Package acceptance.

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

type capabilityContract struct {
	ID       string
	Owner    string
	Callable string
	Kind     string
	Effect   string
}

type callableContract struct {
	ID              string
	Effect          string
	InputSchemaRef  string
	OutputSchemaRef string
}

func deref(node *yaml.Node) *yaml.Node {
	for node != nil && node.Alias != nil {
		node = node.Alias
	}
	return node
}

func child(node *yaml.Node, key string) *yaml.Node {
	node = deref(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(node.Content); index += 2 {
		keyNode := deref(node.Content[index])
		if keyNode != nil && keyNode.Value == key {
			return deref(node.Content[index+1])
		}
	}
	return nil
}

func entries(node *yaml.Node) [][2]*yaml.Node {
	node = deref(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	result := [][2]*yaml.Node{}
	for index := 0; index+1 < len(node.Content); index += 2 {
		result = append(result, [2]*yaml.Node{deref(node.Content[index]), deref(node.Content[index+1])})
	}
	return result
}

func scalar(node *yaml.Node) string {
	node = deref(node)
	if node == nil || node.Kind != yaml.ScalarNode {
		return ""
	}
	return node.Value
}

func sequence(node *yaml.Node) []*yaml.Node {
	node = deref(node)
	if node == nil || node.Kind != yaml.SequenceNode {
		return nil
	}
	result := make([]*yaml.Node, 0, len(node.Content))
	for _, item := range node.Content {
		result = append(result, deref(item))
	}
	return result
}

func parseYAML(t *testing.T, path string) *yaml.Node {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	node, err := yaml.Parse(raw)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return node
}

func nested(root *yaml.Node, keys ...string) *yaml.Node {
	node := root
	for _, key := range keys {
		node = child(node, key)
	}
	return node
}

func schemaPath(callable, suffix string) string {
	lowered := strings.ToLower(strings.ReplaceAll(callable, ".", "-"))
	return "schemas/" + lowered + "." + suffix + ".schema.json"
}

// ownerCapabilityFixture is one real Owner Capability together with the exact
// input Schema export its Callable consumes.
type ownerCapabilityFixture struct {
	capability capabilityContract
	inputRef   string
	inputPath  string
	required   []string
}

// requiredRootProperties returns the root `required` property names of one real
// Owner input Schema. CA-SL 1.6.0 §5.3/§6.2 requires every Operation arguments
// map to match the target Callable Input Schema, so the derived Procedure has to
// bind exactly these properties.
func requiredRootProperties(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read owner input schema %s: %v", path, err)
	}
	var document struct {
		Type       string                     `json:"type"`
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("decode owner input schema %s: %v", path, err)
	}
	if document.Type != "object" {
		t.Fatalf("owner input schema %s is not an object", path)
	}
	required := append([]string{}, document.Required...)
	sort.Strings(required)
	for _, name := range required {
		if _, ok := document.Properties[name]; !ok {
			t.Fatalf("owner input schema %s declares required property %q without a Schema", path, name)
		}
	}
	return required
}

// ownerInputName derives one Procedure-local input name that is unique per node.
func ownerInputName(index int, property string) string {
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

// ownerContextName derives the Host Context name that binds one Callable input
// Schema export.
func ownerContextName(index int) string {
	return "c" + pad(index+1)
}

func TestRealOwner16Binding(t *testing.T) {
	root := os.Getenv("OWNER_MAS_PACKAGE")
	if root == "" {
		t.Skip("OWNER_MAS_PACKAGE is not set: real Owner package consumption is NOT_RUN in this environment")
	}

	manifestRaw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		t.Fatalf("read owner manifest: %v", err)
	}
	var ownerManifest struct {
		SchemaVersion  string `json:"schemaVersion"`
		APIVersion     string `json:"apiVersion"`
		LanguageTarget string `json:"languageTarget"`
		Package        struct {
			StableID string `json:"stableId"`
			Version  string `json:"version"`
		} `json:"package"`
		PublicCount struct {
			Callables    int `json:"callables"`
			Capabilities int `json:"capabilities"`
		} `json:"publicCount"`
	}
	if err := json.Unmarshal(manifestRaw, &ownerManifest); err != nil {
		t.Fatalf("decode owner manifest: %v", err)
	}
	if ownerManifest.SchemaVersion != "openamsm.mas-publication/v2" || ownerManifest.APIVersion != "connectionagent.io/toolcatalog/2" || ownerManifest.LanguageTarget != api2.LanguageTarget {
		t.Fatalf("unexpected owner publication identity: %+v", ownerManifest)
	}
	if ownerManifest.PublicCount.Capabilities != 22 || ownerManifest.PublicCount.Callables != 22 {
		t.Fatalf("owner public counts = %+v", ownerManifest.PublicCount)
	}
	stableID := ownerManifest.Package.StableID

	capabilityRoot := parseYAML(t, filepath.Join(root, "capability-contracts.yaml"))
	capabilityNodes := sequence(nested(capabilityRoot, "spec", "capabilities"))
	capabilities := []capabilityContract{}
	for _, node := range capabilityNodes {
		callables := sequence(child(node, "callables"))
		if len(callables) != 1 {
			t.Fatalf("owner capability does not have exactly one callable: %s", scalar(child(node, "id")))
		}
		capabilities = append(capabilities, capabilityContract{
			ID: scalar(child(node, "id")), Owner: scalar(child(node, "owner")),
			Callable: scalar(child(callables[0], "id")), Kind: scalar(child(callables[0], "kind")),
			Effect: scalar(child(callables[0], "effect")),
		})
	}
	if len(capabilities) != 22 {
		t.Fatalf("owner capability count = %d", len(capabilities))
	}

	toolRoot := parseYAML(t, filepath.Join(root, "tool-catalog.yaml"))
	callables := map[string]callableContract{}
	for _, node := range sequence(nested(toolRoot, "spec", "contracts")) {
		id := scalar(child(node, "id"))
		callables[id] = callableContract{
			ID: id, Effect: scalar(child(node, "effect")),
			InputSchemaRef:  scalar(child(child(node, "inputSchema"), "$ref")),
			OutputSchemaRef: scalar(child(child(node, "outputSchema"), "$ref")),
		}
	}
	// The catalog also carries the Runtime-internal Reconcile contract, which is
	// deliberately not Skill-facing and therefore not exported.
	if len(callables) < 22 {
		t.Fatalf("owner tool-catalog callable count = %d", len(callables))
	}

	exports := []api2.Export{}
	schemaPaths := map[string]bool{"manifest.json": true}
	schemaByRef := map[string]string{}
	fixtures := []ownerCapabilityFixture{}
	for _, capability := range capabilities {
		callable, ok := callables[capability.Callable]
		if !ok {
			t.Fatalf("capability %s references unknown callable %s", capability.ID, capability.Callable)
		}
		if callable.Effect != capability.Effect || capability.Kind != "operation" {
			t.Fatalf("callable %s effect/kind disagrees with capability %s", capability.Callable, capability.ID)
		}
		exports = append(exports,
			api2.Export{Kind: "capability", ID: capability.ID, Owner: capability.Owner, Callables: []string{capability.Callable}},
			api2.Export{
				Kind: "callable", ID: capability.Callable, Owner: capability.Owner,
				CallableKind: "operation", Effect: callable.Effect,
				InputSchemaRef: callable.InputSchemaRef, OutputSchemaRef: callable.OutputSchemaRef,
			},
		)
		inputPath := schemaPath(capability.Callable, "input")
		outputPath := schemaPath(capability.Callable, "output")
		for _, path := range []string{inputPath, outputPath} {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err != nil {
				t.Fatalf("owner schema file missing for %s: %v", capability.Callable, err)
			}
			schemaPaths[path] = true
		}
		schemaByRef[callable.InputSchemaRef] = inputPath
		schemaByRef[callable.OutputSchemaRef] = outputPath
		fixtures = append(fixtures, ownerCapabilityFixture{
			capability: capability, inputRef: callable.InputSchemaRef, inputPath: inputPath,
			required: requiredRootProperties(t, filepath.Join(root, filepath.FromSlash(inputPath))),
		})
	}
	for ref, path := range schemaByRef {
		exports = append(exports, api2.Export{Kind: "schema", ID: ref, Owner: "openamsm.smf.mas", Dialect: "g4", Path: path})
	}

	interfacePackage := api2.InterfacePackage{
		APIVersion: api2.InterfacePackageAPIVersion, PackageID: stableID, Version: ownerManifest.Package.Version,
		LanguageTarget: api2.LanguageTarget,
		Publisher:      api2.Publisher{ID: stableID, Kind: "owner"},
		Dependencies:   []api2.PackageEdge{}, Exports: exports, Files: []api2.FileEntry{},
	}
	filePaths := make([]string, 0, len(schemaPaths))
	for path := range schemaPaths {
		filePaths = append(filePaths, path)
	}
	sort.Strings(filePaths)
	for _, path := range filePaths {
		interfacePackage.Files = append(interfacePackage.Files, api2.FileEntry{Path: path})
	}
	if diagnostics := api2.ValidateInterfacePackage(interfacePackage); len(diagnostics) != 0 {
		t.Fatalf("derived interface package invalid: %+v", diagnostics)
	}
	packageBytes, err := json.Marshal(interfacePackage)
	if err != nil {
		t.Fatalf("marshal interface package: %v", err)
	}
	snapshotFiles := []api2.SnapshotFile{{Path: "manifest.json", Bytes: packageBytes}}
	for _, path := range filePaths {
		if path == "manifest.json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatalf("read schema %s: %v", path, err)
		}
		snapshotFiles = append(snapshotFiles, api2.SnapshotFile{Path: path, Bytes: data})
	}

	// CA-SL 1.6.0 §5.3/§6.2: every Operation arguments map must match the target
	// Callable Input Schema. Each real Owner input Schema root is therefore bound
	// as a Host Context Schema export, and every root `required` property is
	// passed as its exact typed SourcePath (`context.<name>.<property>`) through a
	// Procedure-local input.
	contract := strings.Builder{}
	contract.WriteString("dependencies:\n  mas: " + stableID + "\ncontexts:\n")
	for index, fixture := range fixtures {
		if len(fixture.required) == 0 {
			continue
		}
		contract.WriteString("  " + ownerContextName(index) + ": mas::" + fixture.inputRef + "\n")
	}
	contract.WriteString("capabilities:\n")
	for _, capability := range capabilities {
		contract.WriteString("  - " + capability.ID + "\n")
	}
	procedure := strings.Builder{}
	procedure.WriteString("start: n01\n")
	inputNames := map[string]string{}
	if len(fixtures) > 0 {
		procedure.WriteString("inputs:\n")
		for index, fixture := range fixtures {
			for _, property := range fixture.required {
				name := ownerInputName(index, property)
				inputNames[ownerContextName(index)+"."+property] = name
				procedure.WriteString("  " + name + ": context." + ownerContextName(index) + "." + property + "\n")
			}
		}
	}
	procedure.WriteString("nodes:\n")
	for index, fixture := range fixtures {
		id := "n" + pad(index+1)
		procedure.WriteString("  " + id + ":\n    operation:\n      capability: " + fixture.capability.ID + "\n")
		if len(fixture.required) == 0 {
			procedure.WriteString("      arguments: {}\n")
		} else {
			procedure.WriteString("      arguments:\n")
			for _, property := range fixture.required {
				procedure.WriteString("        " + property + ": inputs." + inputNames[ownerContextName(index)+"."+property] + "\n")
			}
		}
		procedure.WriteString("      routes:\n        SUCCEEDED: SUCCEEDED\n")
	}

	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{
			{Path: "skills/demo/SKILL.md", Bytes: []byte("---\nname: demo\ndescription: demo\n---\n")},
			{Path: "skills/demo/assurance/contract.yaml", Bytes: []byte(contract.String())},
			{Path: "skills/demo/assurance/procedure.yaml", Bytes: []byte(procedure.String())},
		},
		ResolvedDependencies: []api2.ResolvedDependency{{
			DependencyID: "mas", Kind: api2.DependencyKindInterfacePackage,
			StablePackageID: stableID, Version: ownerManifest.Package.Version,
			Publisher:            api2.Publisher{ID: stableID, Kind: "owner"},
			LanguageTarget:       api2.LanguageTarget,
			InterfacePackagePath: "manifest.json", Files: snapshotFiles,
		}},
	}
	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("real-owner build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("decode artifact manifest: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("artifact manifest invalid: %+v", diagnostics)
	}
	if len(manifest.Skills) != 1 || len(manifest.Skills[0].CapabilityBindings) != 22 {
		t.Fatalf("capability bindings = %d, want 22", len(manifest.Skills[0].CapabilityBindings))
	}
	expected := map[string]capabilityContract{}
	for _, capability := range capabilities {
		expected[capability.ID] = capability
	}
	for _, binding := range manifest.Skills[0].CapabilityBindings {
		capability, ok := expected[binding.CapabilityID]
		if !ok {
			t.Fatalf("unexpected binding capability: %s", binding.CapabilityID)
		}
		if binding.CallableID != capability.Callable || binding.Effect != capability.Effect || binding.Owner != capability.Owner {
			t.Fatalf("binding disagrees with owner contract: %+v", binding)
		}
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("closure = %+v", manifest.DependencyClosure)
	}
	if len(manifest.DependencyClosure[0].CallableExports) != 22 || len(manifest.DependencyClosure[0].SchemaExports) != 44 {
		t.Fatalf("closure exports = %d callables / %d schemas", len(manifest.DependencyClosure[0].CallableExports), len(manifest.DependencyClosure[0].SchemaExports))
	}
	if strings.Contains(string(artifact["manifest.json"]), "sha256") || strings.Contains(string(artifact["manifest.json"]), "digest") {
		t.Fatal("manifest must not contain digest fields")
	}
	if diagnostics := sl16.VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("verify failed: %+v", diagnostics)
	}
}

func pad(value int) string {
	if value < 10 {
		return "0" + string(rune('0'+value))
	}
	return string(rune('0'+value/10)) + string(rune('0'+value%10))
}
