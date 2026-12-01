package sl16

// SR-013 AC-013-07 07d / 07h: CEL input typing over an external OpenAPI 3.0
// requestSchema root. These tests exercise the author-visible semantics that must
// match the local G.4 lowering: composition intersection, optional presence
// guards, the three-state nullable model and unambiguous typing.

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

const oas3WhenRootID = "urn:example:3gpp:Root"

func oas3WhenSnapshot(t *testing.T, components string) Snapshot {
	t.Helper()
	document := `{"openapi": "3.0.3", "info": {"title": "x", "version": "1.0.0"}, "paths": {}, "components": {"schemas": {` + components + `}}}`
	exports := []api2.Export{{
		Kind: "schema", ID: oas3WhenRootID, Owner: externalOwner, Dialect: "openapi-3.0",
		Path: "TS.json", Pointer: "#/components/schemas/Root",
	}}
	return externalSnapshot(t, "1.0.0", map[string]string{"TS.json": document}, exports)
}

func oas3WhenRequest(t *testing.T, whenExpr string, snapshot Snapshot) api2.BuildRequest {
	t.Helper()
	contract := "dependencies:\n  tgpp-common: urn:example:3gpp:common\nrequestSchema: schemas/req.schema.yaml\n"
	if whenExpr != "" {
		contract += "when: " + strconv.Quote(whenExpr) + "\n"
	}
	packageFiles := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  "$ref: tgpp-common::" + oas3WhenRootID + "\n",
	})
	request := buildRequestFromFiles(packageFiles)
	request.ResolvedDependencies = []api2.ResolvedDependency{externalResolvedDependency(snapshot)}
	return request
}

func oas3WhenRoot(properties string, required ...string) string {
	requiredList := "["
	for index, name := range required {
		if index > 0 {
			requiredList += ", "
		}
		requiredList += strconv.Quote(name)
	}
	requiredList += "]"
	return `"Root": {"type": "object", "required": ` + requiredList + `, "properties": {` + properties + `}}`
}

func buildOAS3When(t *testing.T, whenExpr, components string) (map[string][]byte, api2.BuildResult) {
	t.Helper()
	snapshot := oas3WhenSnapshot(t, components)
	return BuildFiles(oas3WhenRequest(t, whenExpr, snapshot))
}

func TestOAS3WhenScalarAndPresence(t *testing.T) {
	components := oas3WhenRoot(`"requestType": {"type": "string", "enum": ["INITIAL_REQUEST", "UPDATE_REQUEST"]}, "supi": {"type": "string"}`, "supi")
	// 07h: the optional string enum is readable behind has(), rejected without
	// the guard, and an integer comparison is a static type error.
	artifact, result := buildOAS3When(t, `has(input.requestType) && input.requestType == "INITIAL_REQUEST"`, components)
	if !result.Success {
		t.Fatalf("guarded optional string rejected: %+v", result.Diagnostics)
	}
	if _, ok := artifact["skills/demo/compiled/when.checked.pb"]; !ok {
		t.Fatal("typed when program missing")
	}

	_, result = buildOAS3When(t, `input.requestType == "INITIAL_REQUEST"`, components)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("unguarded optional read accepted: %+v", result)
	}

	_, result = buildOAS3When(t, `has(input.requestType) && input.requestType == 1`, components)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("integer comparison against a string accepted: %+v", result)
	}

	// Required fields are readable without a has() guard.
	_, result = buildOAS3When(t, `input.supi == "x"`, components)
	if !result.Success {
		t.Fatalf("required field needed a guard: %+v", result.Diagnostics)
	}
}

func TestOAS3WhenNullableThreeStates(t *testing.T) {
	components := oas3WhenRoot(`"maybe": {"type": "string", "nullable": true}, "ue": {"type": "object", "nullable": true, "properties": {"supi": {"type": "string", "nullable": true}}}`)
	cases := []struct {
		name      string
		when      string
		wantBuild bool
	}{
		{"test presence", `has(input.maybe)`, true},
		{"explicit null", `has(input.maybe) && input.maybe == null`, true},
		{"non-null then value", `has(input.maybe) && input.maybe != null && input.maybe == "x"`, true},
		{"value without null guard", `has(input.maybe) && input.maybe == "x"`, false},
		{"non-null test proves presence", `input.maybe != null && input.maybe == "x"`, true},
		{"nested nullable value", `has(input.ue) && input.ue != null && has(input.ue.supi) && input.ue.supi != null && input.ue.supi == "x"`, true},
		{"nested nullable without guard", `has(input.ue) && input.ue.supi == "x"`, false},
		{"null comparison on non-nullable", `input.missing == null`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, result := buildOAS3When(t, tc.when, components)
			if result.Success != tc.wantBuild {
				t.Fatalf("want success=%v, got %+v", tc.wantBuild, result.Diagnostics)
			}
		})
	}
}

func TestOAS3WhenOptionalArrayPresenceWrapper(t *testing.T) {
	components := oas3WhenRoot(`"items": {"type": "array", "items": {"type": "string"}}`)
	for _, when := range []string{
		`has(input.items) && size(input.items) > 0`,
		`!has(input.items) || size(input.items) == 0`,
	} {
		_, result := buildOAS3When(t, when, components)
		if !result.Success {
			t.Fatalf("optional array presence rejected (%s): %+v", when, result.Diagnostics)
		}
	}
	// Reading the optional array without a presence proof is still rejected.
	_, result := buildOAS3When(t, `size(input.items) > 0`, components)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("unguarded optional array accepted: %+v", result)
	}
}

func TestOAS3WhenAnyOfIntersection(t *testing.T) {
	components := `"Root": {"anyOf": [
		{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}, "a": {"type": "string"}}},
		{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}, "b": {"type": "integer"}}}
	]}`
	// "kind" is declared, required and identically typed in every branch, so it
	// is unconditionally readable.
	_, result := buildOAS3When(t, `input.kind == "x"`, components)
	if !result.Success {
		t.Fatalf("all-branch required field rejected: %+v", result.Diagnostics)
	}
	// "a" exists only in one branch, so it is not unconditionally exposed.
	_, result = buildOAS3When(t, `has(input.a) && input.a == "x"`, components)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("branch-only field was typed: %+v", result)
	}
}

func TestOAS3WhenAnyOfOptionalAndNullable(t *testing.T) {
	components := `"Root": {"anyOf": [
		{"type": "object", "properties": {"shared": {"type": "string", "nullable": true}}},
		{"type": "object", "properties": {"shared": {"type": "string"}}}
	]}`
	// Declared in every branch but required by none: optional, and nullable
	// because one branch allows null.
	_, result := buildOAS3When(t, `has(input.shared) && input.shared != null && input.shared == "x"`, components)
	if !result.Success {
		t.Fatalf("optional intersection field rejected: %+v", result.Diagnostics)
	}
	_, result = buildOAS3When(t, `input.shared == "x"`, components)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("optional intersection field read without a guard: %+v", result)
	}
}

func TestOAS3WhenOneOfAmbiguityRejected(t *testing.T) {
	components := `"Root": {"oneOf": [
		{"type": "object", "required": ["value"], "properties": {"value": {"type": "string"}}},
		{"type": "object", "required": ["value"], "properties": {"value": {"type": "integer"}}}
	]}`
	_, result := buildOAS3When(t, `input.value == "x"`, components)
	if result.Success || !containsCode(result.Diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("ambiguous branch field type accepted: %+v", result)
	}
}

func TestOAS3WhenAllOfIntersection(t *testing.T) {
	components := `"Root": {"allOf": [
		{"type": "object", "required": ["base"], "properties": {"base": {"type": "string"}}},
		{"type": "object", "required": ["extra"], "properties": {"extra": {"type": "integer"}}}
	]}`
	// allOf combines both parts and the required sets union.
	_, result := buildOAS3When(t, `(input.base == "x") && (input.extra > 0)`, components)
	if !result.Success {
		t.Fatalf("allOf intersection rejected: %+v", result.Diagnostics)
	}
	// A conflicting type for the same property is ambiguous.
	conflicting := `"Root": {"allOf": [
		{"type": "object", "properties": {"value": {"type": "string"}}},
		{"type": "object", "properties": {"value": {"type": "integer"}}}
	]}`
	_, result = buildOAS3When(t, `has(input.value)`, conflicting)
	if result.Success || !containsCode(result.Diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("allOf type conflict accepted: %+v", result)
	}
}

func TestOAS3WhenNestedComposition(t *testing.T) {
	components := `"Root": {"type": "object", "required": ["payload"], "properties": {"payload": {"allOf": [
		{"type": "object", "required": ["id"], "properties": {"id": {"type": "string"}}},
		{"type": "object", "properties": {"note": {"type": "string"}}}
	]}}}`
	_, result := buildOAS3When(t, `input.payload.id == "x"`, components)
	if !result.Success {
		t.Fatalf("nested allOf rejected: %+v", result.Diagnostics)
	}
	_, result = buildOAS3When(t, `has(input.payload.note) && input.payload.note == "x"`, components)
	if !result.Success {
		t.Fatalf("nested allOf optional field rejected: %+v", result.Diagnostics)
	}
}

func TestOAS3WhenNullableArrayAndNestedArray(t *testing.T) {
	components := oas3WhenRoot(`"maybeItems": {"type": "array", "nullable": true, "items": {"type": "string"}}, "matrix": {"type": "array", "items": {"type": "array", "items": {"type": "integer"}}}`)
	_, result := buildOAS3When(t, `has(input.maybeItems) && input.maybeItems != null && size(input.maybeItems) > 0`, components)
	if !result.Success {
		t.Fatalf("nullable array value read after guards rejected: %+v", result.Diagnostics)
	}
	_, result = buildOAS3When(t, `has(input.maybeItems) && input.maybeItems == null`, components)
	if !result.Success {
		t.Fatalf("nullable array explicit-null test rejected: %+v", result.Diagnostics)
	}
	// An optional nested array needs a presence guard at every level.
	_, result = buildOAS3When(t, `has(input.matrix) && size(input.matrix) > 0`, components)
	if !result.Success {
		t.Fatalf("optional nested array rejected: %+v", result.Diagnostics)
	}
}

func TestOAS3WhenSiblingKeywordsBesideComposition(t *testing.T) {
	// Sibling properties beside anyOf are additional AND constraints, not
	// decoration: both the sibling object and the branch intersection are typed.
	anyOfWithSiblings := `"Root": {
		"type": "object", "required": ["base"], "properties": {"base": {"type": "string"}},
		"anyOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}}}
		]
	}`
	_, result := buildOAS3When(t, `(input.base == "x") && (input.kind == "y")`, anyOfWithSiblings)
	if !result.Success {
		t.Fatalf("anyOf with sibling properties rejected: %+v", result.Diagnostics)
	}

	allOfWithSiblings := `"Root": {
		"type": "object", "required": ["base"], "properties": {"base": {"type": "string"}},
		"allOf": [
			{"type": "object", "required": ["extra"], "properties": {"extra": {"type": "integer"}}}
		]
	}`
	_, result = buildOAS3When(t, `(input.base == "x") && (input.extra > 0)`, allOfWithSiblings)
	if !result.Success {
		t.Fatalf("allOf with sibling properties rejected: %+v", result.Diagnostics)
	}

	// A sibling property conflicting with a branch property is ambiguous.
	conflicting := `"Root": {
		"type": "object", "properties": {"value": {"type": "string"}},
		"anyOf": [{"type": "object", "properties": {"value": {"type": "integer"}}}]
	}`
	_, result = buildOAS3When(t, `has(input.value)`, conflicting)
	if result.Success || !containsCode(result.Diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("sibling/branch type conflict accepted: %+v", result)
	}
}

func TestOAS3WhenNullableCompositionAndRequirements(t *testing.T) {
	// A nullable composed object keeps the three-state wrapper around the merged
	// intersection.
	nullableComposition := `"Root": {"type": "object", "properties": {"payload": {
		"nullable": true,
		"anyOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}}}
		]
	}}}`
	_, result := buildOAS3When(t, `has(input.payload) && input.payload == null`, nullableComposition)
	if !result.Success {
		t.Fatalf("nullable composition explicit-null test rejected: %+v", result.Diagnostics)
	}
	_, result = buildOAS3When(t, `has(input.payload) && input.payload != null && input.payload.kind == "x"`, nullableComposition)
	if !result.Success {
		t.Fatalf("nullable composition guarded read rejected: %+v", result.Diagnostics)
	}
	_, result = buildOAS3When(t, `has(input.payload) && input.payload.kind == "x"`, nullableComposition)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("nullable composition read without a null guard accepted: %+v", result)
	}

	// A required-but-nullable field is always present but still needs a non-null
	// proof before its value is read.
	requiredNullable := `"Root": {"type": "object", "required": ["note"], "properties": {"note": {"type": "string", "nullable": true}}}`
	_, result = buildOAS3When(t, `input.note == null`, requiredNullable)
	if !result.Success {
		t.Fatalf("required nullable null comparison rejected: %+v", result.Diagnostics)
	}
	_, result = buildOAS3When(t, `input.note != null && input.note == "x"`, requiredNullable)
	if !result.Success {
		t.Fatalf("required nullable guarded read rejected: %+v", result.Diagnostics)
	}
	_, result = buildOAS3When(t, `input.note == "x"`, requiredNullable)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("required nullable value read without a null guard accepted: %+v", result)
	}
}

func TestOAS3WhenArraysOfObjects(t *testing.T) {
	components := oas3WhenRoot(`"list": {"type": "array", "items": {"type": "object", "required": ["id"], "properties": {"id": {"type": "string"}}}}, "nullableItems": {"type": "array", "items": {"type": "object", "nullable": true, "properties": {"id": {"type": "string"}}}}, "matrix": {"type": "array", "items": {"type": "array", "items": {"type": "object", "properties": {"id": {"type": "string"}}}}}`)
	for _, when := range []string{
		`has(input.list) && size(input.list) == 0`,
		`has(input.nullableItems) && size(input.nullableItems) > 0`,
		`has(input.matrix) && size(input.matrix) > 0`,
	} {
		_, result := buildOAS3When(t, when, components)
		if !result.Success {
			t.Fatalf("array-of-object typing rejected (%s): %+v", when, result.Diagnostics)
		}
	}
}

func TestOAS3WhenRejectsCELReservedPropertyName(t *testing.T) {
	components := `"Root": {"type": "object", "properties": {"true": {"type": "string"}}}`
	_, result := buildOAS3When(t, `has(input.anything)`, components)
	if result.Success || !containsCode(result.Diagnostics, "SCHEMA_INVALID") {
		t.Fatalf("CEL reserved property name accepted: %+v", result)
	}
}

// FuzzExternalOAS3WhenTyping checks that arbitrary pinned OAS 3.0 Schema bytes
// and arbitrary when expressions never panic and always produce a deterministic
// BuildResult. The seed corpus covers the supported shapes; the fuzzer explores
// malformed documents around them.
func FuzzExternalOAS3WhenTyping(f *testing.F) {
	seeds := []struct {
		components string
		when       string
	}{
		{`"Root": {"type": "object", "properties": {"a": {"type": "string"}}}`, `has(input.a) && input.a == "x"`},
		{`"Root": {"type": "object", "required": ["a"], "properties": {"a": {"type": "integer", "nullable": true}}}`, `input.a != null && input.a > 0`},
		{`"Root": {"anyOf": [{"type": "object", "properties": {"k": {"type": "string"}}}, {"type": "object", "properties": {"k": {"type": "string"}}}]}`, `has(input.k)`},
		{`"Root": {"allOf": [{"type": "object", "properties": {"a": {"type": "string"}}}, {"type": "object", "properties": {"b": {"type": "integer"}}}]}`, `event.type == "x"`},
		{`"Root": {"type": "array", "items": {"type": "string"}}`, `has(input.items)`},
		{`"Root": {"type": "object", "properties": {"x": {"type": "object", "properties": {"y": {"type": "integer"}}}}}`, `input.x.y == 1`},
		{`{"broken`, `input.`},
		{`"Root": 5`, `event.type == null`},
	}
	for _, seed := range seeds {
		f.Add(seed.components, seed.when)
	}
	f.Fuzz(func(t *testing.T, components, when string) {
		snapshot := oas3WhenSnapshot(t, components)
		request := oas3WhenRequest(t, when, snapshot)
		first, firstResult := BuildFiles(request)
		second, secondResult := BuildFiles(request)
		if firstResult.Success != secondResult.Success {
			t.Fatalf("build success is not deterministic: %v vs %v", firstResult.Success, secondResult.Success)
		}
		if len(firstResult.Diagnostics) != len(secondResult.Diagnostics) {
			t.Fatalf("diagnostic count is not deterministic: %d vs %d", len(firstResult.Diagnostics), len(secondResult.Diagnostics))
		}
		if !firstResult.Success {
			if len(first) != 0 {
				t.Fatal("failed build returned artifact files")
			}
			return
		}
		if len(first) != len(second) {
			t.Fatalf("artifact file set is not deterministic: %d vs %d files", len(first), len(second))
		}
		for path, data := range first {
			if string(second[path]) != string(data) {
				t.Fatalf("artifact bytes are not deterministic at %s", path)
			}
		}
	})
}

func TestOAS3WhenUnsupportedSchemaFailsClosed(t *testing.T) {
	cases := []struct {
		name       string
		components string
		when       string
	}{
		{
			name:       "root without a lowerable type",
			components: `"Root": {"description": "any"}`,
			when:       `has(input.anything)`,
		},
		{
			name:       "array without items",
			components: oas3WhenRoot(`"list": {"type": "array"}`),
			when:       `has(input.list)`,
		},
		{
			name:       "non-identifier property",
			components: `"Root": {"type": "object", "properties": {"bad-name": {"type": "string"}}}`,
			when:       `has(input.anything)`,
		},
		{
			name:       "recursive Schema",
			components: `"Root": {"type": "object", "properties": {"child": {"$ref": "#/components/schemas/Root"}}}`,
			when:       `event.type == "x"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, result := buildOAS3When(t, tc.when, tc.components)
			if result.Success {
				t.Fatalf("untypeable external Schema was accepted: %+v", result)
			}
		})
	}
}

func TestOAS3WhenCrossFileRef(t *testing.T) {
	// The typed closure follows `$ref` into another pinned file.
	document := `{
  "components": {"schemas": {
    "Root": {"type": "object", "required": ["ue"], "properties": {"ue": {"$ref": "common.json#/components/schemas/Ue"}}}
  }}
}`
	common := `{
  "components": {"schemas": {
    "Ue": {"type": "object", "required": ["supi"], "properties": {"supi": {"type": "string"}}}
  }}
}`
	exports := []api2.Export{
		{Kind: "schema", ID: oas3WhenRootID, Owner: externalOwner, Dialect: "openapi-3.0", Path: "root.json", Pointer: "#/components/schemas/Root"},
		{Kind: "schema", ID: "urn:example:3gpp:Ue", Owner: externalOwner, Dialect: "openapi-3.0", Path: "common.json", Pointer: "#/components/schemas/Ue"},
	}
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{"root.json": document, "common.json": common}, exports)
	request := oas3WhenRequest(t, `input.ue.supi == "x"`, snapshot)
	if _, result := BuildFiles(request); !result.Success {
		t.Fatalf("cross-file typed when rejected: %+v", result.Diagnostics)
	}
}

func TestOAS3WhenProgramIsDeterministic(t *testing.T) {
	components := `"Root": {"anyOf": [
		{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}, "a": {"type": "integer"}}},
		{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string"}, "b": {"type": "boolean"}}}
	]}`
	snapshot := oas3WhenSnapshot(t, components)
	request := oas3WhenRequest(t, `input.kind == "x"`, snapshot)
	first, firstResult := BuildFiles(request)
	if !firstResult.Success {
		t.Fatalf("build failed: %+v", firstResult.Diagnostics)
	}
	second, secondResult := BuildFiles(request)
	if !secondResult.Success {
		t.Fatalf("second build failed: %+v", secondResult.Diagnostics)
	}
	for _, path := range []string{
		"skills/demo/compiled/when.checked.pb",
		"skills/demo/compiled/when.types.pb",
		"skills/demo/compiled/request-schema/descriptor.json",
	} {
		if string(first[path]) != string(second[path]) {
			t.Fatalf("typed when artifact is not deterministic at %s", path)
		}
	}
	if diagnostics := VerifyArtifact(request, first); len(diagnostics) != 0 {
		t.Fatalf("verify failed: %+v", diagnostics)
	}
}

func TestOAS3WhenOpenObjectStaysOpen(t *testing.T) {
	// additionalProperties is omitted: the OAS 3.0 document stays open, but CEL
	// still cannot read an undeclared field, so the read fails statically.
	components := `"Root": {"type": "object", "required": ["known"], "properties": {"known": {"type": "string"}}}`
	if _, result := buildOAS3When(t, `input.known == "x"`, components); !result.Success {
		t.Fatalf("declared field rejected: %+v", result.Diagnostics)
	}
	_, result := buildOAS3When(t, `input.extraKnown == "x"`, components)
	if result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("undeclared open-object field was typed: %+v", result)
	}
}

func TestOAS3WhenEventOnlyStillValidated(t *testing.T) {
	snapshot := oas3WhenSnapshot(t, oas3WhenRoot(`"value": {"type": "string"}`))
	request := oas3WhenRequest(t, `event.type == "nsmf.create-sm-context"`, snapshot)
	if _, result := BuildFiles(request); !result.Success {
		t.Fatalf("event-only when rejected: %+v", result.Diagnostics)
	}
	if _, diagnostics := CheckRequest(request); len(diagnostics) != 0 {
		t.Fatalf("CheckRequest rejected event-only when: %+v", diagnostics)
	}
}

func TestOAS3WhenScalarKindMapping(t *testing.T) {
	components := oas3WhenRoot(`"s": {"type": "string"}, "i": {"type": "integer"}, "n": {"type": "number"}, "b": {"type": "boolean"}`, "s", "i", "n", "b")
	valid := fmt.Sprintf(`(input.s == "x") && (input.i > 1) && ((input.n > 0.5) || (input.b == true))`)
	if _, result := buildOAS3When(t, valid, components); !result.Success {
		t.Fatalf("scalar kind mapping rejected: %+v", result.Diagnostics)
	}
	invalid := `input.s == 1`
	if _, result := buildOAS3When(t, invalid, components); result.Success || !containsCode(result.Diagnostics, "CEL_INVALID") {
		t.Fatalf("string/integer confusion accepted: %+v", result)
	}
}
