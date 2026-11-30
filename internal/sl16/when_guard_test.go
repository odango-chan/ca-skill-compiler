package sl16

// Path-sensitive guard audit for nested optional / nullable ancestors. Every
// positive below is a legal has() / != null chain; every negative must fail
// closed instead of granting a concrete read through an unproven ancestor.

import "testing"

const nestedGuardSchema = `type: object
additionalProperties: false
properties:
  parent:
    type: object
    additionalProperties: false
    properties:
      child:
        type: string
      nullableChild:
        type: [string, "null"]
  nullableParent:
    type: [object, "null"]
    additionalProperties: false
    properties:
      child:
        type: string
      nullableChild:
        type: [string, "null"]
    required: [child]
required: [parent]
`

func TestNestedGuardAcceptedChains(t *testing.T) {
	closure := loweringClosure(t, nestedGuardSchema, nil)
	cases := []string{
		`has(input.parent.child) && input.parent.child == "x"`,
		`has(input.parent) && has(input.parent.child) && input.parent.child == "x"`,
		`has(input.nullableParent) && input.nullableParent != null && has(input.nullableParent.child) && input.nullableParent.child == "x"`,
		`has(input.nullableParent) && input.nullableParent != null && has(input.nullableParent.nullableChild) && input.nullableParent.nullableChild != null && input.nullableParent.nullableChild == "x"`,
		`has(input.parent.nullableChild) && input.parent.nullableChild != null && input.parent.nullableChild == "x"`,
	}
	for _, expression := range cases {
		if _, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef()); len(diagnostics) != 0 {
			t.Fatalf("legal chain rejected: %s: %+v", expression, diagnostics)
		}
	}
}

func TestNestedGuardRejectedChains(t *testing.T) {
	closure := loweringClosure(t, nestedGuardSchema, nil)
	cases := []string{
		// has() does not prove a nullable value branch.
		`has(input.nullableParent.child) && input.nullableParent.child == "x"`,
		// has() on a nested stale read still needs the value guard.
		`has(input.parent.nullableChild) && input.parent.nullableChild == "x"`,
		// A nullable ancestor needs != null even when its child is guarded.
		`has(input.nullableParent) && has(input.nullableParent.child) && input.nullableParent.child == "x"`,
		// Facts from the false branch of || do not prove presence/non-null.
		`!(has(input.parent.child)) || input.parent.child == "x" && input.parent.nullableChild == "x"`,
		`input.parent.child == "x"`,
		`input.parent.nullableChild == null && input.parent.nullableChild == "x"`,
		// Negation of an equality does not grant a value fact.
		`!(input.parent.nullableChild == null) && input.parent.nullableChild == "x"`,
	}
	for _, expression := range cases {
		program, diagnostics := CompileInputWhen(expression, closure, "demo", whenRef())
		if program != nil || !codes(diagnostics)["CEL_INVALID"] {
			t.Fatalf("unsafe chain accepted: %s: %+v", expression, diagnostics)
		}
	}
}

func TestGuardLoweringOfNestedPresence(t *testing.T) {
	closure := loweringClosure(t, nestedGuardSchema, nil)
	_, _, fields, diagnostics := buildInputType(closure, "demo")
	if len(diagnostics) != 0 {
		t.Fatalf("input type rejected: %+v", diagnostics)
	}
	cases := []struct {
		expression string
		lowered    string
	}{
		{
			`has(input.nullableParent.child)`,
			`has(input.nullableParent.value.child)`,
		},
		{
			`has(input.nullableParent) && input.nullableParent != null && input.nullableParent.child == "x"`,
			`((has(input.nullableParent) && has(input.nullableParent.value)) && (input.nullableParent.value.child == "x"))`,
		},
	}
	for _, tc := range cases {
		lowered, _, problem := lowerWhenExpression(tc.expression, fields)
		if problem != "" {
			t.Fatalf("%s rejected: %s", tc.expression, problem)
		}
		if lowered != tc.lowered {
			t.Fatalf("lowered = %s, want %s", lowered, tc.lowered)
		}
	}
}
