package api2

// Gate A final directed-review remediation (P1-01 / P1-02 / P2-01):
// - OAS3 locations must not carry the schemaId key at all (presence-aware).
// - OAS3 root/resource pointers are frozen to #/components/schemas/<name>...
// - Context pointer omitted/empty both mean the whole exported file root.

import (
	"encoding/json"
	"strings"
	"testing"
)

func gateAFinalManifest() map[string]any {
	compiled := []string{
		"skills/demo/compiled/procedure.json",
		gateAWhenCheckedPath,
		gateAWhenTypesPath,
	}
	return gateAManifest(gateAOAS3RequestSchema([]any{
		gateAOAS3Resource("#/components/schemas/Root"),
	}), gateAWhen(map[string]any{
		"dependencyId": "tgpp-common",
		"sourceFile":   "root.yaml",
		"pointer":      "#/components/schemas/Root",
	}), compiled)
}

func gateADecode(t *testing.T, manifest map[string]any) error {
	t.Helper()
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	_, decodeErr := DecodeArtifactManifestJSON(raw)
	return decodeErr
}

func TestDecodeRejectsOAS3SchemaIDPresence(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"root non-empty", func(m map[string]any) {
			skill := m["skills"].([]any)[0].(map[string]any)
			skill["requestSchema"].(map[string]any)["rootLocation"].(map[string]any)["schemaId"] = "urn:example:oas3:root"
		}},
		{"root empty string", func(m map[string]any) {
			skill := m["skills"].([]any)[0].(map[string]any)
			skill["requestSchema"].(map[string]any)["rootLocation"].(map[string]any)["schemaId"] = ""
		}},
		{"resource non-empty", func(m map[string]any) {
			skill := m["skills"].([]any)[0].(map[string]any)
			resources := skill["requestSchema"].(map[string]any)["resources"].([]any)
			resources[0].(map[string]any)["schemaId"] = "urn:example:oas3:root"
		}},
		{"resource empty string", func(m map[string]any) {
			skill := m["skills"].([]any)[0].(map[string]any)
			resources := skill["requestSchema"].(map[string]any)["resources"].([]any)
			resources[0].(map[string]any)["schemaId"] = ""
		}},
		{"when resolved non-empty", func(m map[string]any) {
			skill := m["skills"].([]any)[0].(map[string]any)
			skill["when"].(map[string]any)["resolvedRequestSchemaLocation"].(map[string]any)["schemaId"] = "urn:example:oas3:root"
		}},
		{"when resolved empty string", func(m map[string]any) {
			skill := m["skills"].([]any)[0].(map[string]any)
			skill["when"].(map[string]any)["resolvedRequestSchemaLocation"].(map[string]any)["schemaId"] = ""
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			manifest := gateAFinalManifest()
			tc.mutate(manifest)
			if err := gateADecode(t, manifest); err == nil || !strings.Contains(err.Error(), "schemaId") {
				t.Fatalf("OAS3 schemaId presence accepted: err=%v", err)
			}
		})
	}
}

func TestValidateRejectsDirectOAS3SchemaID(t *testing.T) {
	manifest, err := DecodeArtifactManifestJSON(mustJSON(t, gateAFinalManifest()))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if diagnostics := ValidateArtifactManifest(manifest); gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("baseline manifest rejected: %+v", diagnostics)
	}

	rootSchemaID := decodeFinalManifest(t)
	rootSchemaID.Skills[0].RequestSchema.RootLocation.SchemaID = "urn:example:oas3:root"
	if diagnostics := ValidateArtifactManifest(rootSchemaID); !gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("direct OAS3 root schemaId accepted: %+v", diagnostics)
	}

	resourceSchemaID := decodeFinalManifest(t)
	resourceSchemaID.Skills[0].RequestSchema.Resources[0].SchemaID = "urn:example:oas3:root"
	if diagnostics := ValidateArtifactManifest(resourceSchemaID); !gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("direct OAS3 resource schemaId accepted: %+v", diagnostics)
	}

	whenSchemaID := decodeFinalManifest(t)
	whenSchemaID.Skills[0].When.ResolvedRequestSchemaLocation.SchemaID = "urn:example:oas3:root"
	if diagnostics := ValidateArtifactManifest(whenSchemaID); !gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("direct OAS3 when-location schemaId accepted: %+v", diagnostics)
	}
}

func decodeFinalManifest(t *testing.T) ArtifactManifest {
	t.Helper()
	manifest, err := DecodeArtifactManifestJSON(mustJSON(t, gateAFinalManifest()))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return manifest
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return raw
}

func TestG4SchemaIDRemainsAllowed(t *testing.T) {
	compiled := []string{
		"skills/demo/compiled/procedure.json",
		gateAG4RootPath,
		"skills/demo/compiled/request-schema/g4/resources/1.json",
	}
	requestSchema := map[string]any{
		"sourceRef":   "schemas/req.schema.yaml",
		"rootDialect": "g4",
		"rootLocation": map[string]any{
			"artifactPath": gateAG4RootPath,
			"schemaId":     "urn:example:g4:root",
		},
		"resources": []any{
			map[string]any{
				"dialect":      "g4",
				"artifactPath": "skills/demo/compiled/request-schema/g4/resources/1.json",
				"schemaId":     "urn:example:g4:resource",
			},
		},
	}
	manifest := gateAManifest(requestSchema, nil, compiled)
	if err := gateADecode(t, manifest); err != nil {
		t.Fatalf("G.4 schemaId presence rejected: %v", err)
	}
	decoded, err := DecodeArtifactManifestJSON(mustJSON(t, manifest))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if diagnostics := ValidateArtifactManifest(decoded); gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("G.4 schemaId rejected by validator: %+v", diagnostics)
	}
}

func TestOAS3RootPointerFreezeRule(t *testing.T) {
	cases := []struct {
		pointer string
		wantOK  bool
	}{
		{"#/components/schemas/Foo", true},
		{"#/components/schemas/Foo/properties/bar", true},
		{"#/components/schemas/Foo~0", true},
		{"#/components/schemas/Foo~1", true},
		{"#/components/schemas/Foo~01", true},
		{"#/components/schemas/Foo~2", false},
		{"#/components/schemas/Foo~", false},
		{"#/components/schemas/Foo/", false},
		{"#/components/schemas/Foo//properties/bar", false},
		{"#/components/schemas/Foo/properties/", false},
		{"#/paths/~1sm-contexts", false},
		{"#/components/responses/Problem", false},
		{"#/components/schemas/", false},
		{"#/components/", false},
		{"", false},
	}
	for _, tc := range cases {
		t.Run(tc.pointer, func(t *testing.T) {
			manifest := gateAManifest(gateAOAS3RequestSchema([]any{
				gateAOAS3Resource(tc.pointer),
			}), nil, []string{"skills/demo/compiled/procedure.json"})
			skill := manifest["skills"].([]any)[0].(map[string]any)
			skill["requestSchema"].(map[string]any)["rootLocation"].(map[string]any)["pointer"] = tc.pointer
			decoded, err := DecodeArtifactManifestJSON(mustJSON(t, manifest))
			if err != nil {
				if tc.wantOK {
					t.Fatalf("decode rejected valid pointer %q: %v", tc.pointer, err)
				}
				return
			}
			diagnostics := ValidateArtifactManifest(decoded)
			rejected := gateAHas(diagnostics, "SCHEMA_INVALID")
			if tc.wantOK && rejected {
				t.Fatalf("valid pointer %q rejected: %+v", tc.pointer, diagnostics)
			}
			if !tc.wantOK && !rejected {
				t.Fatalf("invalid pointer %q accepted: %+v", tc.pointer, diagnostics)
			}
		})
	}
}

func TestContextPointerEmptyStringAccepted(t *testing.T) {
	manifest := gateAFinalManifest()
	skill := manifest["skills"].([]any)[0].(map[string]any)
	binding := fixtureContextBindingMap()
	binding["pointer"] = ""
	skill["contextBindings"] = []any{binding}
	decoded, err := DecodeArtifactManifestJSON(mustJSON(t, manifest))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if diagnostics := ValidateArtifactManifest(decoded); gateAHas(diagnostics, "CONTEXT_SCHEMA_MISMATCH") {
		t.Fatalf("empty Context pointer rejected: %+v", diagnostics)
	}
}

func fixtureContextBindingMap() map[string]any {
	return map[string]any{
		"name":            "subject",
		"dependencyId":    "tgpp-common",
		"stablePackageId": "urn:example:3gpp:common",
		"schemaId":        "urn:example:ctx:subject",
		"dialect":         "g4",
		"schemaPath":      "bundle.json",
	}
}
