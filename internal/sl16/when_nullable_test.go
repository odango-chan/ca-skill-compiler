package sl16

// Nullable [T, "null"] coverage: the three-state wire model, the author-to-wire
// lowering, the non-null guard requirements, and determinism.

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const nullableScalarSchema = `type: object
additionalProperties: false
properties:
  requiredField:
    type: string
  optionalField:
    type: [string, "null"]
  requiredNullable:
    type: [integer, "null"]
required: [requiredField, requiredNullable]
`

func nullableClosure(t *testing.T, schema string) *RequestSchemaClosure {
	t.Helper()
	closure, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(schema, nil))
	if len(diagnostics) != 0 {
		t.Fatalf("schema rejected: %+v", diagnostics)
	}
	return closure
}

func TestNullableLoweringProducesWireExpressions(t *testing.T) {
	closure := nullableClosure(t, nullableScalarSchema)
	_, _, fields, diagnostics := buildInputType(closure, "demo")
	if len(diagnostics) != 0 {
		t.Fatalf("input type rejected: %+v", diagnostics)
	}
	cases := []struct {
		name       string
		expression string
		lowered    string
	}{
		{"presence", `has(input.optionalField)`, `has(input.optionalField)`},
		{"explicit null", `has(input.optionalField) && input.optionalField == null`, `(has(input.optionalField) && has(input.optionalField.is_null))`},
		{"not null", `input.optionalField != null`, `has(input.optionalField.value)`},
		{"guarded value", `has(input.optionalField) && input.optionalField != null && input.optionalField == "x"`, `((has(input.optionalField) && has(input.optionalField.value)) && (input.optionalField.value == "x"))`},
		{"required nullable value", `input.requiredNullable != null && input.requiredNullable > 5`, `(has(input.requiredNullable.value) && (input.requiredNullable.value > 5))`},
		{"negated presence", `!(has(input.optionalField)) || (input.optionalField != null && input.optionalField == "x")`, `(!(has(input.optionalField)) || (has(input.optionalField.value) && (input.optionalField.value == "x")))`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lowered, _, problem := lowerWhenExpression(tc.expression, fields)
			if problem != "" {
				t.Fatalf("lowering rejected: %s", problem)
			}
			if lowered != tc.lowered {
				t.Fatalf("lowered = %s, want %s", lowered, tc.lowered)
			}
		})
	}
}

func TestNullableWrapperCarriesThreeStates(t *testing.T) {
	closure := nullableClosure(t, nullableScalarSchema)
	program, diagnostics := CompileInputWhen(
		`has(input.optionalField) && input.optionalField == null`, closure, "demo", whenRef(),
	)
	if len(diagnostics) != 0 {
		t.Fatalf("explicit-null expression rejected: %+v", diagnostics)
	}
	files, err := protodesc.NewFiles(program.DescriptorSet)
	if err != nil {
		t.Fatalf("descriptor set invalid: %v", err)
	}
	var wrapper protoreflect.MessageDescriptor
	files.RangeFiles(func(file protoreflect.FileDescriptor) bool {
		messages := file.Messages()
		for index := 0; index < messages.Len(); index++ {
			message := messages.Get(index)
			for fieldIndex := 0; fieldIndex < message.Fields().Len(); fieldIndex++ {
				field := message.Fields().Get(fieldIndex)
				if field.Name() == "optionalField" && field.Kind() == protoreflect.MessageKind {
					wrapper = field.Message()
				}
			}
		}
		return true
	})
	if wrapper == nil {
		t.Fatal("nullable field is not lowered to a wrapper message")
	}
	if wrapper.Oneofs().Len() != 1 || wrapper.Oneofs().Get(0).Name() != "state" {
		t.Fatalf("wrapper oneof = %v", wrapper.Oneofs())
	}
	valueField := wrapper.Fields().ByName("value")
	if valueField == nil || valueField.Number() != 1 || valueField.Kind() != protoreflect.StringKind {
		t.Fatalf("wrapper value field = %v", valueField)
	}
	isNull := wrapper.Fields().ByName("is_null")
	if isNull == nil || isNull.Number() != 2 || isNull.Kind() != protoreflect.BoolKind {
		t.Fatalf("wrapper is_null field = %v", isNull)
	}
	if valueField.ContainingOneof() == nil || isNull.ContainingOneof() == nil {
		t.Fatal("value and is_null must both belong to the state oneof")
	}
	if valueField.ContainingOneof().Name() != isNull.ContainingOneof().Name() {
		t.Fatal("value and is_null must share one oneof")
	}
}

func TestNullableObjectAndArrayWrappers(t *testing.T) {
	schema := `type: object
additionalProperties: false
properties:
  detail:
    type: [object, "null"]
    additionalProperties: false
    properties:
      code:
        type: string
  list:
    type: [array, "null"]
    items:
      type: string
  records:
    type: [array, "null"]
    items:
      type: object
      additionalProperties: false
      properties:
        name:
          type: string
`
	closure := nullableClosure(t, schema)
	expression := `has(input.detail) && input.detail != null && has(input.detail.code) && input.detail.code == "x" && has(input.list) && input.list != null && size(input.list) > 0 && has(input.records) && input.records != null && size(input.records) > 0`
	program, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef())
	if len(diagnostics) != 0 {
		t.Fatalf("nullable object/array expression rejected: %+v", diagnostics)
	}
	files, err := protodesc.NewFiles(program.DescriptorSet)
	if err != nil {
		t.Fatalf("descriptor set invalid: %v", err)
	}
	seen := map[string]bool{}
	files.RangeFiles(func(file protoreflect.FileDescriptor) bool {
		messages := file.Messages()
		for index := 0; index < messages.Len(); index++ {
			message := messages.Get(index)
			for fieldIndex := 0; fieldIndex < message.Fields().Len(); fieldIndex++ {
				field := message.Fields().Get(fieldIndex)
				if field.Name() == "detail" && field.Kind() == protoreflect.MessageKind {
					value := field.Message().Fields().ByName("value")
					if value == nil || value.Kind() != protoreflect.MessageKind || value.Message().Fields().ByName("code") == nil {
						t.Fatalf("nullable object wrapper value = %v", value)
					}
					seen["detail"] = true
				}
				if field.Name() == "list" && field.Kind() == protoreflect.MessageKind {
					value := field.Message().Fields().ByName("value")
					if value == nil || value.Message() == nil {
						t.Fatalf("nullable array wrapper value = %v", value)
					}
					items := value.Message().Fields().ByName("items")
					if items == nil || !items.IsList() || items.Kind() != protoreflect.StringKind {
						t.Fatalf("nullable array items = %v", items)
					}
					seen["list"] = true
				}
				if field.Name() == "records" && field.Kind() == protoreflect.MessageKind {
					value := field.Message().Fields().ByName("value")
					items := value.Message().Fields().ByName("items")
					if items == nil || !items.IsList() || items.Message() == nil || items.Message().Fields().ByName("name") == nil {
						t.Fatalf("nullable object-array items = %v", items)
					}
					seen["records"] = true
				}
			}
		}
		return true
	})
	for _, name := range []string{"detail", "list", "records"} {
		if !seen[name] {
			t.Fatalf("nullable %s wrapper missing", name)
		}
	}
}

func TestNullableGuardRejections(t *testing.T) {
	closure := nullableClosure(t, nullableScalarSchema)
	nested := nullableClosure(t, `type: object
additionalProperties: false
properties:
  a:
    type: [object, "null"]
    additionalProperties: false
    properties:
      b:
        type: string
`)
	listSchema := nullableClosure(t, `type: object
additionalProperties: false
properties:
  list:
    type: [array, "null"]
    items:
      type: string
`)
	cases := []struct {
		name       string
		closure    *RequestSchemaClosure
		expression string
	}{
		{"value read without non-null guard", closure, `input.optionalField == "x"`},
		{"wrong literal type", closure, `has(input.optionalField) && input.optionalField != null && input.optionalField == 1`},
		{"wire internals are not author syntax", closure, `input.optionalField.value == "x"`},
		{"is_null is not author syntax", closure, `has(input.optionalField.is_null)`},
		{"null comparison on non-nullable field", closure, `input.requiredField == null`},
		{"nullable array size without guard", listSchema, `size(input.list) > 0`},
		{"nested nullable ancestor not guarded", nested, `has(input.a) && has(input.a.b) && input.a.b == "x"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			program, diagnostics := CompileInputWhen(tc.expression, tc.closure, "demo", whenRef())
			if program != nil {
				t.Fatal("rejected expression produced a program")
			}
			if len(diagnostics) == 0 || diagnostics[0].Code != "CEL_INVALID" {
				t.Fatalf("expected CEL_INVALID, got %+v", diagnostics)
			}
		})
	}
}

func TestNullableCompilationIsDeterministic(t *testing.T) {
	closure := nullableClosure(t, nullableScalarSchema)
	expression := `has(input.optionalField) && input.optionalField != null && input.optionalField == "x"`
	first, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef())
	if len(diagnostics) != 0 {
		t.Fatalf("first compile: %+v", diagnostics)
	}
	second, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef())
	if len(diagnostics) != 0 {
		t.Fatalf("second compile: %+v", diagnostics)
	}
	if !bytes.Equal(first.CheckedExprWire, second.CheckedExprWire) {
		t.Fatal("nullable CheckedExpr is not byte deterministic")
	}
	if !bytes.Equal(first.DescriptorWire, second.DescriptorWire) {
		t.Fatal("nullable descriptor set is not byte deterministic")
	}
}
