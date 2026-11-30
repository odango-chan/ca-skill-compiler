package sl16

import (
	"bytes"
	"testing"
)

func whenRef() Ref {
	return Ref{Path: "skills/demo/assurance/contract.yaml", Line: 2, Column: 7}
}

func TestCompileEventOnlyWhen(t *testing.T) {
	program, diagnostics := CompileEventOnlyWhen(`event.type == "nsmf.create-sm-context"`, whenRef())
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if program == nil || program.CheckedExpr == nil {
		t.Fatal("no checked expression")
	}
	if program.CheckedExpr.TypeUrl != CheckedExprTypeURL {
		t.Fatalf("type URL = %q", program.CheckedExpr.TypeUrl)
	}
	if len(program.CheckedExprWire) == 0 || len(program.DescriptorWire) == 0 {
		t.Fatal("wire bytes missing")
	}
	messages, err := EventDescriptorMessages(program.DescriptorSet)
	if err != nil {
		t.Fatalf("descriptor set does not decode: %v", err)
	}
	if len(messages) != 1 || string(messages[0]) != "Event" {
		t.Fatalf("event descriptor messages = %v", messages)
	}
}

func TestEventOnlyWhenDeterministic(t *testing.T) {
	first, diagnostics := CompileEventOnlyWhen(`event.type != ""`, whenRef())
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected: %+v", diagnostics)
	}
	second, diagnostics := CompileEventOnlyWhen(`event.type != ""`, whenRef())
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected: %+v", diagnostics)
	}
	if !bytes.Equal(first.CheckedExprWire, second.CheckedExprWire) {
		t.Fatal("checked expression is not byte deterministic")
	}
	if !bytes.Equal(first.DescriptorWire, second.DescriptorWire) {
		t.Fatal("descriptor set is not byte deterministic")
	}
}

func TestEventOnlyWhenRejections(t *testing.T) {
	cases := []struct {
		name       string
		expression string
	}{
		{"unknown event member", `event.id == "x"`},
		{"non bool result", `event.type`},
		{"wrong literal type", `event.type == 1`},
		{"arithmetic", `1 + 2 == 3`},
		{"method call", `event.type.startsWith("nsmf")`},
		{"object construction", `{"a": "b"}.a == "b"`},
		{"undeclared input", `input.requestType == "INITIAL_REQUEST"`},
		{"empty", ``},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			program, diagnostics := CompileEventOnlyWhen(tc.expression, whenRef())
			if program != nil {
				t.Fatal("rejected expression produced a program")
			}
			if len(diagnostics) != 1 || diagnostics[0].Code != "CEL_INVALID" {
				t.Fatalf("expected one CEL_INVALID, got %+v", diagnostics)
			}
			if diagnostics[0].Path != "skills/demo/assurance/contract.yaml" || diagnostics[0].Line != 2 {
				t.Fatalf("diagnostic lost source position: %+v", diagnostics[0])
			}
		})
	}
}

func TestEventOnlyWhenAllowedComparisons(t *testing.T) {
	accepted := []string{
		`event.type == "a"`,
		`event.type != "a"`,
		`event.type == "a" || event.type == "b"`,
		`!(event.type == "a")`,
	}
	for _, expression := range accepted {
		if _, diagnostics := CompileEventOnlyWhen(expression, whenRef()); len(diagnostics) != 0 {
			t.Fatalf("%s rejected: %+v", expression, diagnostics)
		}
	}
}
