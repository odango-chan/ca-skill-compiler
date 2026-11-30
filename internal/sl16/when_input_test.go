package sl16

import (
	"bytes"
	"testing"
)

func inputClosure(t *testing.T, root string) *RequestSchemaClosure {
	t.Helper()
	closure, diagnostics := ValidateLocalRequestSchema("demo", "schemas/req.schema.yaml", schemaFiles(root, nil))
	if len(diagnostics) != 0 {
		t.Fatalf("schema rejected: %+v", diagnostics)
	}
	return closure
}

const inputSchema = `type: object
additionalProperties: false
properties:
  requestType:
    type: string
    enum: [INITIAL_REQUEST, EXISTING_PDU_SESSION]
  id:
    type: string
  detail:
    type: object
    additionalProperties: false
    properties:
      count:
        type: integer
required: [id]
`

func TestCompileInputWhenGuardedOptional(t *testing.T) {
	closure := inputClosure(t, inputSchema)
	program, diagnostics := CompileInputWhen(
		`has(input.requestType) && input.requestType == "INITIAL_REQUEST"`,
		closure, "demo", whenRef(),
	)
	if len(diagnostics) != 0 {
		t.Fatalf("guarded optional rejected: %+v", diagnostics)
	}
	if program.CheckedExpr.TypeUrl != CheckedExprTypeURL {
		t.Fatalf("type URL = %q", program.CheckedExpr.TypeUrl)
	}
	messages, err := EventDescriptorMessages(program.DescriptorSet)
	if err != nil {
		t.Fatalf("descriptor set invalid: %v", err)
	}
	if len(messages) < 2 {
		t.Fatalf("input descriptor messages missing: %v", messages)
	}

	second, diagnostics := CompileInputWhen(
		`has(input.requestType) && input.requestType == "INITIAL_REQUEST"`,
		closure, "demo", whenRef(),
	)
	if len(diagnostics) != 0 {
		t.Fatalf("second compile: %+v", diagnostics)
	}
	if !bytes.Equal(program.CheckedExprWire, second.CheckedExprWire) || !bytes.Equal(program.DescriptorWire, second.DescriptorWire) {
		t.Fatal("input when is not byte deterministic")
	}
}

func TestCompileInputWhenGuardRejections(t *testing.T) {
	closure := inputClosure(t, inputSchema)
	cases := []struct {
		name       string
		expression string
	}{
		{"unguarded optional", `input.requestType == "INITIAL_REQUEST"`},
		{"wrong literal type", `has(input.requestType) && input.requestType == 1`},
		{"unsafe or", `has(input.requestType) || input.requestType == "x"`},
		{"unknown field", `has(input.nope) && input.nope == "x"`},
		{"unguarded nested", `input.detail.count > 0`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			program, diagnostics := CompileInputWhen(tc.expression, closure, "demo", whenRef())
			if program != nil {
				t.Fatal("rejected expression produced a program")
			}
			if len(diagnostics) == 0 || diagnostics[0].Code != "CEL_INVALID" {
				t.Fatalf("expected CEL_INVALID, got %+v", diagnostics)
			}
		})
	}
}

func TestCompileInputWhenAcceptedShapes(t *testing.T) {
	closure := inputClosure(t, inputSchema)
	cases := []string{
		`input.id == "x"`,
		`has(input.detail.count) && input.detail.count > 0`,
		`has(input.detail) && has(input.detail.count) && input.detail.count > 0`,
		`!(has(input.requestType)) || input.requestType == "x"`,
	}
	for _, expression := range cases {
		if _, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef()); len(diagnostics) != 0 {
			t.Fatalf("%s rejected: %+v", expression, diagnostics)
		}
	}
}

func TestCompileInputWhenNullableIsExplicitlyUnsupported(t *testing.T) {
	nullableSchema := `type: object
additionalProperties: false
properties:
  optionalField:
    type: [string, "null"]
`
	closure := inputClosure(t, nullableSchema)
	_, diagnostics := CompileInputWhen(`input.optionalField == "x"`, closure, "demo", whenRef())
	if len(diagnostics) == 0 || diagnostics[0].Code != "CEL_INVALID" {
		t.Fatalf("nullable read must fail closed, got %+v", diagnostics)
	}
	if !bytes.Contains([]byte(diagnostics[0].Message), []byte("nullable")) {
		t.Fatalf("diagnostic must name the nullable limitation: %q", diagnostics[0].Message)
	}
}
