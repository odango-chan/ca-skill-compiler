package api2

// Gate A R2 (Compiler): case-insensitive schemaId presence bypass and duplicate
// case-insensitive JSON keys must fail closed; malformed RFC 6901 escapes in the
// frozen OAS3 pointer must be rejected.

import (
	"encoding/json"
	"strings"
	"testing"
)

func gateAR2BaseJSON(t *testing.T) string {
	t.Helper()
	raw, err := json.Marshal(gateAFinalManifest())
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	return string(raw)
}

func gateAR2InjectAfter(t *testing.T, document, marker, insertion string) string {
	t.Helper()
	if strings.Count(document, marker) != 1 {
		t.Fatalf("marker %q appears %d times", marker, strings.Count(document, marker))
	}
	return strings.Replace(document, marker, marker+insertion, 1)
}

func gateAR2DecodeErr(t *testing.T, document string) error {
	t.Helper()
	_, err := DecodeArtifactManifestJSON([]byte(document))
	return err
}

func TestDecodeRejectsOAS3SchemaIDCaseAndDuplicateVariants(t *testing.T) {
	rootMarker := `"rootLocation":{`
	resourceMarker := `"resources":[{`
	whenMarker := `"resolvedRequestSchemaLocation":{`

	cases := []struct {
		name   string
		mutate func(t *testing.T, document string) string
	}{
		{"root SchemaID empty", func(t *testing.T, document string) string {
			return gateAR2InjectAfter(t, document, rootMarker, `"SchemaID":"",`)
		}},
		{"root SchemaId empty", func(t *testing.T, document string) string {
			return gateAR2InjectAfter(t, document, rootMarker, `"SchemaId":"",`)
		}},
		{"root SCHEMAID empty", func(t *testing.T, document string) string {
			return gateAR2InjectAfter(t, document, rootMarker, `"SCHEMAID":"",`)
		}},
		{"resource SchemaID empty", func(t *testing.T, document string) string {
			return gateAR2InjectAfter(t, document, resourceMarker, `"SchemaID":"",`)
		}},
		{"resource SchemaId empty", func(t *testing.T, document string) string {
			return gateAR2InjectAfter(t, document, resourceMarker, `"SchemaId":"",`)
		}},
		{"when SchemaID empty", func(t *testing.T, document string) string {
			return gateAR2InjectAfter(t, document, whenMarker, `"SCHEMAID":"",`)
		}},
		{"traversal keys uppercase with schemaId", func(t *testing.T, document string) string {
			document = strings.ReplaceAll(document, `"requestSchema"`, `"RequestSchema"`)
			document = strings.ReplaceAll(document, `"rootDialect"`, `"RootDialect"`)
			document = strings.ReplaceAll(document, `"rootLocation"`, `"RootLocation"`)
			document = strings.ReplaceAll(document, `"resources"`, `"Resources"`)
			document = strings.ReplaceAll(document, `"when"`, `"When"`)
			document = strings.ReplaceAll(document, `"resolvedRequestSchemaLocation"`, `"ResolvedRequestSchemaLocation"`)
			return gateAR2InjectAfter(t, document, `"RootLocation":{`, `"SchemaID":"",`)
		}},
		{"duplicate case-insensitive keys", func(t *testing.T, document string) string {
			return gateAR2InjectAfter(t, document, rootMarker, `"schemaId":"","SchemaID":"",`)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			document := tc.mutate(t, gateAR2BaseJSON(t))
			if err := gateAR2DecodeErr(t, document); err == nil {
				t.Fatalf("case/duplicate bypass accepted")
			}
		})
	}
}

func TestDecodeAcceptsCaseVariantsWithoutSchemaID(t *testing.T) {
	document := gateAR2BaseJSON(t)
	document = strings.ReplaceAll(document, `"requestSchema"`, `"RequestSchema"`)
	document = strings.ReplaceAll(document, `"rootDialect"`, `"RootDialect"`)
	document = strings.ReplaceAll(document, `"rootLocation"`, `"RootLocation"`)
	document = strings.ReplaceAll(document, `"resources"`, `"Resources"`)
	document = strings.ReplaceAll(document, `"when"`, `"When"`)
	document = strings.ReplaceAll(document, `"resolvedRequestSchemaLocation"`, `"ResolvedRequestSchemaLocation"`)
	manifest, err := DecodeArtifactManifestJSON([]byte(document))
	if err != nil {
		t.Fatalf("case variants without schemaId rejected: %v", err)
	}
	if diagnostics := ValidateArtifactManifest(manifest); gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("case variants without schemaId failed validation: %+v", diagnostics)
	}
}

// simpleFoldLongS is U+017F LATIN SMALL LETTER LONG S. EqualFold("s", "?") is
// true, but strings.ToLower does not normalize them, so this is the exact
// Unicode Simple Case Folding duplicate-key bypass for Gate A R2 P1-01.
const simpleFoldLongS = "\u017f"

func TestDecodeRejectsUnicodeSimpleFoldNestedRequestSchemaDuplicate(t *testing.T) {
	document := `{"skills":[{"requestSchema":{"rootDialect":"openapi-3.0","rootLocation":{"dependencyId":"d","sourceFile":"root.yaml","pointer":"#/components/schemas/Foo"}},"reque` + simpleFoldLongS + `tSchema":{"rootLocation":{"SchemaID":""}}}]}`
	// The tree scanner must reject the duplicate key pair, and Decode must fail
	// closed before Validate/Recover could run.
	if _, err := decodeJSONTreeWithUniqueKeys([]byte(document)); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("tree scanner accepted Unicode Simple Fold duplicate keys: %v", err)
	}
	if err := gateAR2DecodeErr(t, document); err == nil {
		t.Fatal("Decode accepted Unicode Simple Fold duplicate keys")
	}
}

func TestJSONTreeRejectsUnicodeSimpleFoldDuplicateKeys(t *testing.T) {
	cases := map[string]string{
		"requestSchema/long-s": `{"requestSchema":{},"reque` + simpleFoldLongS + `tSchema":{}}`,
		"skills/long-s":        `{"skills":[],"` + simpleFoldLongS + `kills":[]}`,
		"ascii case":           `{"skills":[],"Skills":[]}`,
		"rootLocation":         `{"rootLocation":{"dependencyId":"d"},"RootLocation":{}}`,
	}
	for name, document := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeJSONTreeWithUniqueKeys([]byte(document)); err == nil || !strings.Contains(err.Error(), "duplicate") {
				t.Fatalf("scanner accepted duplicate keys: %v", err)
			}
		})
	}
}

func TestJSONTreeAllowsSameKeyInDifferentObjects(t *testing.T) {
	document := `{"a":{"skills":[],"requestSchema":{"rootDialect":"g4"}},"b":{"skills":[],"requestSchema":{"rootDialect":"g4"}}}`
	if _, err := decodeJSONTreeWithUniqueKeys([]byte(document)); err != nil {
		t.Fatalf("same key in different objects wrongly rejected: %v", err)
	}
}
