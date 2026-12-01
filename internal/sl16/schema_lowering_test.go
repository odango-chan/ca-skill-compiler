package sl16

// Focused lowering coverage for the /2 remediation round: the exact [T,"null"]
// order, closed protobuf type mapping, optional-array three-state wrappers,
// nullable array items, nested arrays and local $ref expansion.

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func loweringClosure(t *testing.T, root string, extra map[string]string) *RequestSchemaClosure {
	t.Helper()
	closure, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, extra))
	if len(diagnostics) != 0 {
		t.Fatalf("schema rejected: %+v", diagnostics)
	}
	return closure
}

func rootMessage(t *testing.T, closure *RequestSchemaClosure) protoreflect.MessageDescriptor {
	t.Helper()
	file, _, _, diagnostics := buildInputType(closure, "demo")
	if len(diagnostics) != 0 {
		t.Fatalf("input type rejected: %+v", diagnostics)
	}
	found, err := protodesc.NewFile(file, nil)
	if err != nil {
		t.Fatalf("descriptor invalid: %v", err)
	}
	return found.Messages().ByName("Input")
}

func TestG4NullableUnionOrderIsStrict(t *testing.T) {
	accepted := []string{
		"type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [string, \"null\"]\n",
		"type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [integer, \"null\"]\n",
		"type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [object, \"null\"]\n    additionalProperties: false\n    properties:\n      b:\n        type: string\n",
	}
	for _, root := range accepted {
		if _, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, nil)); len(diagnostics) != 0 {
			t.Fatalf("valid [T,null] rejected: %+v", diagnostics)
		}
	}
	rejected := []string{
		"type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [\"null\", string]\n",
		"type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [\"null\", integer]\n",
		"type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [null, null]\n",
		"type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [string, string]\n",
	}
	for _, root := range rejected {
		_, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, nil))
		if !codes(diagnostics)["SCHEMA_INVALID"] {
			t.Fatalf("non-[T,null] union was accepted: %+v", diagnostics)
		}
	}
}

func TestInputTypeNeverFallsBackToString(t *testing.T) {
	cases := []struct {
		name string
		root string
	}{
		{"missing property type", "type: object\nadditionalProperties: false\nproperties:\n  a: {}\n"},
		{"array without items", "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: array\n"},
		{"array items without type", "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: array\n    items: {}\n"},
		{"null property type", "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: null\n"},
		{"unsupported union with properties", "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: [string, integer]\n    properties:\n      b:\n        type: string\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(tc.root, nil))
			closure, _ := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(tc.root, nil))
			if closure == nil {
				t.Fatalf("validator produced no closure: %+v", diagnostics)
			}
			_, _, _, typeDiagnostics := buildInputType(closure, "demo")
			if !codes(typeDiagnostics)["SCHEMA_INVALID"] {
				t.Fatalf("type lowering did not fail closed: %+v", typeDiagnostics)
			}
		})
	}
}

const optionalArraySchema = `type: object
additionalProperties: false
properties:
  optionalArray:
    type: array
    items:
      type: string
  requiredArray:
    type: array
    items:
      type: string
required: [requiredArray]
`

func TestOptionalArrayUsesPresenceWrapper(t *testing.T) {
	closure := loweringClosure(t, optionalArraySchema, nil)
	message := rootMessage(t, closure)
	optionalField := message.Fields().ByName("optionalArray")
	if optionalField == nil || optionalField.Kind() != protoreflect.MessageKind || optionalField.IsList() {
		t.Fatalf("optional array must be a presence wrapper message: %v", optionalField)
	}
	wrapper := optionalField.Message()
	items := wrapper.Fields().ByName("items")
	if items == nil || !items.IsList() || items.Kind() != protoreflect.StringKind {
		t.Fatalf("optional array wrapper items = %v", items)
	}
	requiredField := message.Fields().ByName("requiredArray")
	if requiredField == nil || !requiredField.IsList() || requiredField.Kind() != protoreflect.StringKind {
		t.Fatalf("required array must stay a repeated field: %v", requiredField)
	}

	program, diagnostics := CompileInputWhen(`has(input.optionalArray) && size(input.optionalArray) > 0`, closure, "demo", whenRef())
	if len(diagnostics) != 0 || program == nil {
		t.Fatalf("guarded optional array rejected: %+v", diagnostics)
	}
	if program, diagnostics := CompileInputWhen(`size(input.optionalArray) > 0`, closure, "demo", whenRef()); program != nil || !codes(diagnostics)["CEL_INVALID"] {
		t.Fatalf("unguarded optional array must fail closed: %+v", diagnostics)
	}
}

func TestOptionalArrayWrapperKeepsThreeStates(t *testing.T) {
	closure := loweringClosure(t, optionalArraySchema, nil)
	_, _, fields, diagnostics := buildInputType(closure, "demo")
	if len(diagnostics) != 0 {
		t.Fatalf("input type rejected: %+v", diagnostics)
	}
	lowered, _, problem := lowerWhenExpression(`has(input.optionalArray) && size(input.optionalArray) > 0`, fields)
	if problem != "" {
		t.Fatalf("lowering rejected: %s", problem)
	}
	if lowered != `(has(input.optionalArray) && (size(input.optionalArray.items) > 0))` {
		t.Fatalf("lowered = %s", lowered)
	}
}

func TestArrayItemNullableAndNestedArrayLowering(t *testing.T) {
	root := `type: object
additionalProperties: false
properties:
  nullableItems:
    type: array
    items:
      type: [string, "null"]
  nested:
    type: array
    items:
      type: array
      items:
        type: integer
required: [nullableItems, nested]
`
	closure := loweringClosure(t, root, nil)
	message := rootMessage(t, closure)

	nullableItems := message.Fields().ByName("nullableItems")
	if nullableItems == nil || !nullableItems.IsList() || nullableItems.Kind() != protoreflect.MessageKind {
		t.Fatalf("nullable items must be repeated wrapper messages: %v", nullableItems)
	}
	element := nullableItems.Message()
	if element.Oneofs().Len() != 1 || element.Fields().ByName("value") == nil || element.Fields().ByName("is_null") == nil {
		t.Fatalf("nullable item wrapper shape = %v", element)
	}

	nested := message.Fields().ByName("nested")
	if nested == nil || !nested.IsList() || nested.Kind() != protoreflect.MessageKind {
		t.Fatalf("nested array must be a repeated list message: %v", nested)
	}
	inner := nested.Message().Fields().ByName("items")
	if inner == nil || !inner.IsList() || inner.Kind() != protoreflect.Int64Kind {
		t.Fatalf("nested array inner items = %v", inner)
	}
}

func TestLocalRefLoweringMatchesInline(t *testing.T) {
	const detail = `$id: urn:demo:detail
type: object
additionalProperties: false
properties:
  code:
    type: string
  count:
    type: integer
`
	root := `type: object
additionalProperties: false
properties:
  detail:
    $ref: urn:demo:detail
  second:
    $ref: schemas/detail.schema.yaml
required: [detail]
`
	closure := loweringClosure(t, root, map[string]string{"detail.schema.yaml": detail})
	_, _, fields, diagnostics := buildInputType(closure, "demo")
	if len(diagnostics) != 0 {
		t.Fatalf("local $ref lowering rejected: %+v", diagnostics)
	}
	for _, path := range []string{"input.detail.code", "input.detail.count", "input.second.code"} {
		if _, ok := fields[path]; !ok {
			t.Fatalf("referenced property %s missing from lowered fields: %v", path, fields)
		}
	}
	if fields["input.detail"].kind != "object" || fields["input.detail"].optional {
		t.Fatalf("referenced required object field = %+v", fields["input.detail"])
	}

	program, diagnostics := CompileInputWhen(`has(input.detail) && has(input.detail.code) && input.detail.code == "x"`, closure, "demo", whenRef())
	if len(diagnostics) != 0 || program == nil {
		t.Fatalf("guarded referenced object rejected: %+v", diagnostics)
	}

	first, diagnostics := CompileInputWhen(`has(input.detail) && has(input.detail.code) && input.detail.code == "x"`, closure, "demo", whenRef())
	if len(diagnostics) != 0 {
		t.Fatalf("second compile: %+v", diagnostics)
	}
	second, _ := CompileInputWhen(`has(input.detail) && has(input.detail.code) && input.detail.code == "x"`, closure, "demo", whenRef())
	if !bytes.Equal(first.CheckedExprWire, second.CheckedExprWire) || !bytes.Equal(first.DescriptorWire, second.DescriptorWire) {
		t.Fatal("local $ref lowering is not deterministic")
	}
}

func TestLocalRefSiblingKeywordsRejected(t *testing.T) {
	root := `type: object
additionalProperties: false
properties:
  detail:
    $ref: schemas/detail.schema.yaml
    type: object
`
	extra := map[string]string{"detail.schema.yaml": "type: object\nadditionalProperties: false\nproperties:\n  code:\n    type: string\n"}
	_, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, extra))
	if !codes(diagnostics)["SCHEMA_INVALID"] {
		t.Fatalf("$ref with assertion siblings accepted: %+v", diagnostics)
	}
}

func TestNestedOptionalArrayGuardChain(t *testing.T) {
	root := `type: object
additionalProperties: false
properties:
  parent:
    type: object
    additionalProperties: false
    properties:
      children:
        type: array
        items:
          type: string
`
	closure := loweringClosure(t, root, nil)
	accepted := []string{
		`has(input.parent) && has(input.parent.children) && size(input.parent.children) > 0`,
		// has() on the nested optional field proves the optional ancestor
		// present, so the short-circuit fact is sound here.
		`has(input.parent.children) && size(input.parent.children) > 0`,
	}
	for _, expression := range accepted {
		if _, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef()); len(diagnostics) != 0 {
			t.Fatalf("guarded nested optional array rejected: %+v", diagnostics)
		}
	}
	rejected := []string{
		`size(input.parent.children) > 0`,
	}
	for _, expression := range rejected {
		if program, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef()); program != nil || !codes(diagnostics)["CEL_INVALID"] {
			t.Fatalf("%s must fail closed: %+v", expression, diagnostics)
		}
	}
}
