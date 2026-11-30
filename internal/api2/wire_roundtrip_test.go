package api2

// Wire round-trip guard: every DTO that decodes a valid /2 document must
// re-marshal into a document the published /2 JSON Schema accepts. This keeps
// the Go DTO and the machine contract from drifting apart.

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

func compileSchema(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	raw, err := os.ReadFile("../../contracts/2/" + name)
	if err != nil {
		t.Fatalf("read schema %s: %v", name, err)
	}
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("decode schema %s: %v", name, err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	if err := compiler.AddResource("urn:test:api2-wire:v1", value); err != nil {
		t.Fatalf("register schema %s: %v", name, err)
	}
	schema, err := compiler.Compile("urn:test:api2-wire:v1")
	if err != nil {
		t.Fatalf("compile schema %s: %v", name, err)
	}
	return schema
}

func reencode(t *testing.T, value any) any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal DTO: %v", err)
	}
	var decoded any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("decode re-encoded DTO: %v", err)
	}
	return decoded
}

func TestWireRoundTripMatchesPublishedSchemas(t *testing.T) {
	request, err := DecodeBuildRequestJSON([]byte(buildRequestDocWithDependency(ownerDependencyDoc("manifest.json", "interface-package"))))
	if err != nil {
		t.Fatalf("decode request: %v", err)
	}
	if diagnostics := ValidateBuildRequest(request); len(diagnostics) != 0 {
		t.Fatalf("request rejected: %+v", diagnostics)
	}
	if err := compileSchema(t, "build-request.schema.json").Validate(reencode(t, request)); err != nil {
		t.Fatalf("re-encoded BuildRequest violates schema: %v", err)
	}

	result, err := DecodeBuildResultJSON([]byte(`{"apiVersion":"` + BuildResultAPIVersion + `","success":true,"diagnostics":[],"dependencyClosure":[],"outputFiles":[{"path":"skills/demo/compiled/procedure.json","role":"procedure"}]}`))
	if err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if err := compileSchema(t, "build-result.schema.json").Validate(reencode(t, result)); err != nil {
		t.Fatalf("re-encoded BuildResult violates schema: %v", err)
	}

	pkg, err := DecodeInterfacePackageJSON([]byte(validInterfacePackage))
	if err != nil {
		t.Fatalf("decode package: %v", err)
	}
	if err := compileSchema(t, "interface-package.schema.json").Validate(reencode(t, pkg)); err != nil {
		t.Fatalf("re-encoded InterfacePackage violates schema: %v", err)
	}

	manifest, err := DecodeArtifactManifestJSON([]byte(manifestDoc("", validWhen)))
	if err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if err := compileSchema(t, "artifact-manifest.schema.json").Validate(reencode(t, manifest)); err != nil {
		t.Fatalf("re-encoded ArtifactManifest violates schema: %v", err)
	}
}
