package api2

// Self-description guard for the Compiler `/2` contract package.
//
// `contracts/2/contract-package.json` is the single machine-readable index of
// the `/2` contract family that a Provider 2.0.0 Publisher pins. This test keeps
// the index, the schemas and the Go constants in agreement, and keeps the
// no-digest rule fail-closed and guards the Gate B frozen state.
// It does not authorize a product release.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

const contractPackageDir = "../../contracts/2/"

type contractEntry struct {
	Name       string `json:"name"`
	APIVersion string `json:"apiVersion"`
	SchemaID   string `json:"schemaId"`
	Schema     string `json:"schema"`
}

type contractPackage struct {
	PackageID      string          `json:"packageId"`
	Version        string          `json:"version"`
	APIFamily      string          `json:"apiFamily"`
	LanguageTarget string          `json:"languageTarget"`
	Status         string          `json:"status"`
	Contracts      []contractEntry `json:"contracts"`
	ConsumerNotes  []string        `json:"consumerNotes"`
}

func readContractPackage(t *testing.T) contractPackage {
	t.Helper()
	raw, err := os.ReadFile(contractPackageDir + "contract-package.json")
	if err != nil {
		t.Fatalf("read contract package: %v", err)
	}
	var pkg contractPackage
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&pkg); err != nil {
		t.Fatalf("decode contract package: %v", err)
	}
	return pkg
}

func TestContractPackageDescribesTheFrozenFamily(t *testing.T) {
	pkg := readContractPackage(t)
	if pkg.PackageID != "urn:connectionagent:ca-skill-compiler:compiler-api" {
		t.Fatalf("packageId = %q", pkg.PackageID)
	}
	if pkg.Version != CompilerVersion {
		t.Fatalf("version = %q, want CompilerVersion %q", pkg.Version, CompilerVersion)
	}
	if pkg.APIFamily != "2" {
		t.Fatalf("apiFamily = %q", pkg.APIFamily)
	}
	if pkg.LanguageTarget != LanguageTarget {
		t.Fatalf("languageTarget = %q, want %q", pkg.LanguageTarget, LanguageTarget)
	}
	// Flipping this status is a reviewed contract-freeze decision, not an edit.
	if pkg.Status != "FROZEN" {
		t.Fatalf("status = %q; the /2 family must be FROZEN on the Gate B freeze branch", pkg.Status)
	}
	if len(pkg.ConsumerNotes) == 0 {
		t.Fatal("contract package must describe how a consumer may use it")
	}

	expected := map[string]string{
		"BuildRequest":            BuildRequestAPIVersion,
		"BuildResult":             BuildResultAPIVersion,
		"DependencyInspection":    DependencyInspectionAPIVersion,
		"RuntimeArtifactManifest": ArtifactManifestAPIVersion,
		"InterfacePackage":        InterfacePackageAPIVersion,
	}
	if len(pkg.Contracts) != len(expected) {
		t.Fatalf("contract count = %d, want %d", len(pkg.Contracts), len(expected))
	}
	seen := map[string]bool{}
	for _, entry := range pkg.Contracts {
		want, ok := expected[entry.Name]
		if !ok {
			t.Fatalf("unexpected contract %q", entry.Name)
		}
		if seen[entry.Name] {
			t.Fatalf("duplicate contract %q", entry.Name)
		}
		seen[entry.Name] = true
		if entry.APIVersion != want {
			t.Fatalf("%s apiVersion = %q, want %q", entry.Name, entry.APIVersion, want)
		}
		if !strings.HasPrefix(entry.SchemaID, "urn:connectionagent:ca-skill-compiler:compiler-api:") {
			t.Fatalf("%s schemaId = %q", entry.Name, entry.SchemaID)
		}
	}
	for name := range expected {
		if !seen[name] {
			t.Fatalf("contract %q is missing from the package", name)
		}
	}
}

func TestContractPackageSchemasMatchTheirIdentity(t *testing.T) {
	pkg := readContractPackage(t)
	for _, entry := range pkg.Contracts {
		t.Run(entry.Name, func(t *testing.T) {
			raw, err := os.ReadFile(contractPackageDir + entry.Schema)
			if err != nil {
				t.Fatalf("read schema: %v", err)
			}
			var schema map[string]any
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.UseNumber()
			if err := decoder.Decode(&schema); err != nil {
				t.Fatalf("decode schema: %v", err)
			}
			if id, _ := schema["$id"].(string); id != entry.SchemaID {
				t.Fatalf("schema $id = %q, want %q", id, entry.SchemaID)
			}
			compiler := jsonschema.NewCompiler()
			compiler.DefaultDraft(jsonschema.Draft2020)
			if err := compiler.AddResource("urn:test:contract-package", schema); err != nil {
				t.Fatalf("register schema: %v", err)
			}
			if _, err := compiler.Compile("urn:test:contract-package"); err != nil {
				t.Fatalf("compile schema: %v", err)
			}
		})
	}
}

func TestContractPackageListsEverySchemaOnDisk(t *testing.T) {
	pkg := readContractPackage(t)
	listed := map[string]bool{}
	for _, entry := range pkg.Contracts {
		listed[entry.Schema] = true
	}
	matches, err := filepath.Glob(contractPackageDir + "*.schema.json")
	if err != nil {
		t.Fatalf("glob schemas: %v", err)
	}
	onDisk := []string{}
	for _, match := range matches {
		name := filepath.Base(match)
		onDisk = append(onDisk, name)
		if !listed[name] {
			t.Fatalf("schema %q is not described by the contract package", name)
		}
	}
	sort.Strings(onDisk)
	if len(onDisk) != len(pkg.Contracts) {
		t.Fatalf("schemas on disk = %v, package contracts = %d", onDisk, len(pkg.Contracts))
	}
}

func TestContractPackageDefinesNoDigestMechanism(t *testing.T) {
	raw, err := os.ReadFile(contractPackageDir + "contract-package.json")
	if err != nil {
		t.Fatalf("read contract package: %v", err)
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("decode contract package: %v", err)
	}
	forbidden := []string{"sha256", "digest", "checksum", "signature"}
	var walk func(value any, path string)
	walk = func(value any, path string) {
		switch node := value.(type) {
		case map[string]any:
			for key, child := range node {
				lower := strings.ToLower(key)
				for _, banned := range forbidden {
					if strings.Contains(lower, banned) {
						t.Fatalf("contract package defines a digest mechanism at %s.%s", path, key)
					}
				}
				walk(child, path+"."+key)
			}
		case []any:
			for _, child := range node {
				walk(child, path)
			}
		}
	}
	walk(document, "$")
}
