package api2

// Gate A remediation guards: dialect-bound requestSchema resources, OAS3 root
// inclusion and the when.resolvedRequestSchemaLocation equality invariant.

import (
	"encoding/json"
	"testing"
)

const gateAWhenCheckedPath = "skills/demo/compiled/when.checked.pb"
const gateAWhenTypesPath = "skills/demo/compiled/when.types.pb"
const gateAG4RootPath = "skills/demo/compiled/request-schema/g4/root.json"

func gateADependency() map[string]any {
	return map[string]any{
		"dependencyId":    "tgpp-common",
		"stablePackageId": "urn:example:3gpp:common",
		"version":         "1.0.0",
		"publisher": map[string]any{
			"id":   "urn:example:3gpp",
			"kind": "3gpp-common",
		},
		"callableExports": []any{},
		"schemaExports": []any{
			map[string]any{
				"id":      "urn:example:ctx:subject",
				"dialect": "g4",
			},
			map[string]any{
				"id":      "urn:example:3gpp:Root",
				"dialect": "openapi-3.0",
			},
		},
	}
}

func gateAOAS3RequestSchema(resources []any) map[string]any {
	return map[string]any{
		"sourceRef":   "schemas/req.schema.yaml",
		"rootDialect": "openapi-3.0",
		"rootLocation": map[string]any{
			"dependencyId": "tgpp-common",
			"sourceFile":   "root.yaml",
			"pointer":      "#/components/schemas/Root",
		},
		"resources": resources,
	}
}

func gateAOAS3Resource(pointer string) map[string]any {
	return map[string]any{
		"dialect":      "openapi-3.0",
		"dependencyId": "tgpp-common",
		"sourceFile":   "root.yaml",
		"pointer":      pointer,
	}
}

func gateAWhen(resolved map[string]any) map[string]any {
	when := map[string]any{
		"checkedExprPath":   gateAWhenCheckedPath,
		"descriptorSetPath": gateAWhenTypesPath,
		"sourcePath":        "skills/demo/assurance/contract.yaml",
		"sourceRange":       map[string]any{"startLine": 2, "startColumn": 1, "endLine": 2, "endColumn": 40},
		"requestSchemaRef":  "schemas/req.schema.yaml",
	}
	if resolved != nil {
		when["resolvedRequestSchemaLocation"] = resolved
	}
	return when
}

func gateAManifest(requestSchema map[string]any, when map[string]any, compiled []string) map[string]any {
	skill := map[string]any{
		"name":               "demo",
		"sourceFiles":        []any{"skills/demo/SKILL.md"},
		"compiledFiles":      toAnySlice(compiled),
		"capabilityBindings": []any{},
	}
	if requestSchema != nil {
		skill["requestSchema"] = requestSchema
	}
	if when != nil {
		skill["when"] = when
	}
	outputs := []any{}
	for _, path := range compiled {
		outputs = append(outputs, map[string]any{"path": path, "role": "compiled"})
	}
	return map[string]any{
		"apiVersion":     ArtifactManifestAPIVersion,
		"languageTarget": LanguageTarget,
		"validationScope": map[string]any{
			"status":          "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": []any{"ca-sl-1.6.0.author-structure"},
			"notValidated":    []any{"runtime-selection"},
		},
		"generator":         map[string]any{"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": []any{gateADependency()},
		"skills":            []any{skill},
		"outputFiles":       outputs,
	}
}

func toAnySlice(values []string) []any {
	out := make([]any, 0, len(values))
	for _, value := range values {
		out = append(out, value)
	}
	return out
}

func gateAValidate(t *testing.T, manifest map[string]any) []Diagnostic {
	t.Helper()
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	decoded, err := DecodeArtifactManifestJSON(raw)
	if err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	return ValidateArtifactManifest(decoded)
}

func gateAHas(diagnostics []Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}

func TestOAS3RequestSchemaResourcesRequireRootInclusion(t *testing.T) {
	compiled := []string{"skills/demo/compiled/procedure.json"}
	valid := gateAManifest(gateAOAS3RequestSchema([]any{
		gateAOAS3Resource("#/components/schemas/Root"),
		gateAOAS3Resource("#/components/schemas/Ue"),
	}), nil, compiled)
	if diagnostics := gateAValidate(t, valid); len(diagnostics) != 0 {
		t.Fatalf("valid OAS3 resources rejected: %+v", diagnostics)
	}

	missingRoot := gateAManifest(gateAOAS3RequestSchema([]any{
		gateAOAS3Resource("#/components/schemas/Ue"),
	}), nil, compiled)
	if diagnostics := gateAValidate(t, missingRoot); !gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("OAS3 resources without the root accepted: %+v", diagnostics)
	}

	empty := gateAManifest(gateAOAS3RequestSchema([]any{}), nil, compiled)
	if diagnostics := gateAValidate(t, empty); !gateAHas(diagnostics, "SCHEMA_MISSING") {
		t.Fatalf("empty OAS3 resources accepted: %+v", diagnostics)
	}
}

func TestG4RequestSchemaResourcesMayBeEmpty(t *testing.T) {
	compiled := []string{"skills/demo/compiled/procedure.json", gateAG4RootPath}
	requestSchema := map[string]any{
		"sourceRef":   "schemas/req.schema.yaml",
		"rootDialect": "g4",
		"rootLocation": map[string]any{
			"artifactPath": gateAG4RootPath,
		},
		"resources": []any{},
	}
	manifest := gateAManifest(requestSchema, nil, compiled)
	if diagnostics := gateAValidate(t, manifest); len(diagnostics) != 0 {
		t.Fatalf("G.4 empty resources rejected: %+v", diagnostics)
	}

	dialectMix := gateAManifest(map[string]any{
		"sourceRef":   "schemas/req.schema.yaml",
		"rootDialect": "g4",
		"rootLocation": map[string]any{
			"artifactPath": gateAG4RootPath,
		},
		"resources": []any{gateAOAS3Resource("#/components/schemas/Root")},
	}, nil, compiled)
	if diagnostics := gateAValidate(t, dialectMix); !gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("mixed dialect resources accepted: %+v", diagnostics)
	}
}

func TestWhenResolvedRequestSchemaLocationMustEqualRootLocation(t *testing.T) {
	compiled := []string{
		"skills/demo/compiled/procedure.json",
		gateAWhenCheckedPath,
		gateAWhenTypesPath,
	}
	matching := map[string]any{
		"dependencyId": "tgpp-common",
		"sourceFile":   "root.yaml",
		"pointer":      "#/components/schemas/Root",
	}
	valid := gateAManifest(gateAOAS3RequestSchema([]any{
		gateAOAS3Resource("#/components/schemas/Root"),
	}), gateAWhen(matching), compiled)
	if diagnostics := gateAValidate(t, valid); len(diagnostics) != 0 {
		t.Fatalf("matching resolved location rejected: %+v", diagnostics)
	}

	mismatch := map[string]any{
		"dependencyId": "tgpp-common",
		"sourceFile":   "root.yaml",
		"pointer":      "#/components/schemas/Other",
	}
	value := gateAManifest(gateAOAS3RequestSchema([]any{
		gateAOAS3Resource("#/components/schemas/Root"),
	}), gateAWhen(mismatch), compiled)
	if diagnostics := gateAValidate(t, value); !gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("mismatched resolved location accepted: %+v", diagnostics)
	}

	withoutRef := gateAWhen(matching)
	delete(withoutRef, "requestSchemaRef")
	value = gateAManifest(gateAOAS3RequestSchema([]any{
		gateAOAS3Resource("#/components/schemas/Root"),
	}), withoutRef, compiled)
	if diagnostics := gateAValidate(t, value); !gateAHas(diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("resolved location without requestSchemaRef accepted: %+v", diagnostics)
	}
}
