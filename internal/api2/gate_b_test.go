package api2

// Gate B: freeze-candidate decode invariants shared by every `/2` document.
//
// The published JSON Schemas are the canonical wire form. Every Compiler decoder
// must additionally reject JSON null and case-insensitive duplicate object
// members before returning a DTO, so a typed view can never diverge from the raw
// bytes and the presence hardening cannot be bypassed by a different decoder
// entry point.

import (
	"encoding/json"
	"testing"
)

func TestDecodeRejectsNestedNullInArtifactManifest(t *testing.T) {
	manifest := gateAFinalManifest()
	skill := manifest["skills"].([]any)[0].(map[string]any)
	skill["when"] = nil
	if _, err := DecodeArtifactManifestJSON(mustJSON(t, manifest)); err == nil {
		t.Fatal("manifest with a nested null accepted")
	}

	manifest = gateAFinalManifest()
	skill = manifest["skills"].([]any)[0].(map[string]any)
	skill["requestSchema"] = nil
	if _, err := DecodeArtifactManifestJSON(mustJSON(t, manifest)); err == nil {
		t.Fatal("manifest with a null requestSchema accepted")
	}
}

func TestDecodeRejectsNestedNullInBuildRequest(t *testing.T) {
	document := `{"apiVersion":"` + BuildRequestAPIVersion + `","languageTarget":"` + LanguageTarget + `","files":[` +
		`{"path":"skills/demo/SKILL.md","bytes":"eA=="}],"resolvedDependencies":[{"dependencyId":"dep","kind":"interface-package",` +
		`"stablePackageId":"urn:example:dep","version":"1.0.0","publisher":{"id":"urn:example:owner","kind":"owner"},` +
		`"languageTarget":"` + LanguageTarget + `","interfacePackagePath":"manifest.json","files":[{"path":"manifest.json","bytes":null}]}]}`
	if _, err := DecodeBuildRequestJSON([]byte(document)); err == nil {
		t.Fatal("build request with a nested null accepted")
	}
}

const gateBInterfacePackageJSON = `{
	"apiVersion": "` + InterfacePackageAPIVersion + `",
	"packageId": "urn:example:pkg",
	"version": "1.0.0",
	"languageTarget": "` + LanguageTarget + `",
	"publisher": {"id": "urn:example:owner", "kind": "owner"},
	"dependencies": [],
	"exports": [
		{"kind": "schema", "id": "urn:example:schema", "owner": "urn:example:owner", "dialect": "openapi-3.0", "path": "schemas/root.yaml", "pointer": "#/components/schemas/Foo"}
	],
	"files": [{"path": "schemas/root.yaml"}]
}`

func TestInterfacePackagePointerGrammarMatchesCanonicalForm(t *testing.T) {
	// Omitted or explicit empty pointer means the whole exported file root, which
	// is what the Compiler accepts and what the package schema now describes.
	var pkgObject map[string]any
	if err := json.Unmarshal([]byte(gateBInterfacePackageJSON), &pkgObject); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	exports := pkgObject["exports"].([]any)
	exports[0].(map[string]any)["pointer"] = ""
	if _, err := DecodeInterfacePackageJSON(mustJSON(t, pkgObject)); err != nil {
		t.Fatalf("explicit empty export pointer rejected: %v", err)
	}
	if diagnostics := ValidateInterfacePackage(mustPackage(t, mustJSON(t, pkgObject))); len(diagnostics) != 0 {
		t.Fatalf("explicit empty export pointer diagnostics: %+v", diagnostics)
	}

	exports[0].(map[string]any)["pointer"] = "#/a~2"
	malformed, err := DecodeInterfacePackageJSON(mustJSON(t, pkgObject))
	if err != nil {
		t.Fatalf("decode malformed pointer fixture: %v", err)
	}
	if diagnostics := ValidateInterfacePackage(malformed); len(diagnostics) == 0 {
		t.Fatal("malformed ~ escape export pointer accepted by the package validator")
	}
}

func TestDecodeInterfacePackageRejectsDuplicateKeys(t *testing.T) {
	// A duplicate object member can make a schema validator and a typed decoder
	// observe different package identities; the identity tuple is the only
	// dependency identity in `/2`, so it must fail closed.
	document := `{
		"apiVersion": "` + InterfacePackageAPIVersion + `",
		"packageId": "urn:example:pkg",
		"version": "1.0.0",
		"version": "9.9.9",
		"languageTarget": "` + LanguageTarget + `",
		"publisher": {"id": "urn:example:owner", "kind": "owner"},
		"dependencies": [],
		"exports": [],
		"files": [{"path": "manifest.json"}]
	}`
	if _, err := DecodeInterfacePackageJSON([]byte(document)); err == nil {
		t.Fatal("interface package with duplicate case-insensitive keys accepted")
	}
}

func TestDecodeInterfacePackageRejectsUnicodeSimpleFoldDuplicateKeys(t *testing.T) {
	document := `{
		"apiVersion": "` + InterfacePackageAPIVersion + `",
		"packageId": "urn:example:pkg",
		"verſion": "1.0.0",
		"version": "9.9.9",
		"languageTarget": "` + LanguageTarget + `",
		"publisher": {"id": "urn:example:owner", "kind": "owner"},
		"dependencies": [],
		"exports": [],
		"files": [{"path": "manifest.json"}]
	}`
	if _, err := DecodeInterfacePackageJSON([]byte(document)); err == nil {
		t.Fatal("interface package with Unicode simple-fold duplicate keys accepted")
	}
}

func mustPackage(t *testing.T, data []byte) InterfacePackage {
	t.Helper()
	pkg, err := DecodeInterfacePackageJSON(data)
	if err != nil {
		t.Fatalf("decode interface package: %v", err)
	}
	return pkg
}

