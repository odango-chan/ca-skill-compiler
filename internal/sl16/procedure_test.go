package sl16

import "testing"

const validScriptProcedure = `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments:
        value: inputs.value
      routes:
        SUCCEEDED: SUCCEEDED
        FAILED: FAILED
`

const validObservationProcedure = `start: n1
inputs:
  a: context.user.supi
nodes:
  n1:
    observation:
      capability: cap.echo
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

func TestParseProcedureStructural(t *testing.T) {
	cases := []struct {
		name    string
		source  string
		wantBad string
	}{
		{"script operation", validScriptProcedure, ""},
		{"observation", validObservationProcedure, ""},
		{"missing start", "nodes:\n  n1:\n    postcondition:\n      predicates:\n        - predicate: p\n          arguments: []\n      routes:\n        PASS: SUCCEEDED\n", "PROCEDURE_START_MISSING"},
		{"start unknown node", "start: nope\nnodes:\n  n1:\n    operation:\n      script: s\n      arguments: {}\n", "PROCEDURE_START_MISSING"},
		{"capability and script", "start: n1\nnodes:\n  n1:\n    operation:\n      capability: cap.echo\n      script: transform\n      arguments: {}\n", "PROCEDURE_SHAPE_INVALID"},
		{"missing arguments", "start: n1\nnodes:\n  n1:\n    operation:\n      script: transform\n", "PREDICATE_CALL_ARGUMENT_INVALID"},
		{"unknown node field", "start: n1\nnodes:\n  n1:\n    tool: x\n", "UNKNOWN_FIELD"},
		{"empty predicate stage", "start: n1\nnodes:\n  n1:\n    precondition:\n      predicates: []\n", "PREDICATE_GROUP_INVALID"},
		{"route target non string", "start: n1\nnodes:\n  n1:\n    observation:\n      capability: cap.echo\n      arguments: {}\n      routes:\n        SUCCEEDED: [bad]\n", "ROUTE_INVALID"},
		{"input source not context", "start: n1\ninputs:\n  a: inputs.value\nnodes:\n  n1:\n    observation:\n      capability: cap.echo\n      arguments: {}\n", "PROCEDURE_SHAPE_INVALID"},
		{"input source whole context", "start: n1\ninputs:\n  a: context.user\nnodes:\n  n1:\n    observation:\n      capability: cap.echo\n      arguments: {}\n", "PROCEDURE_SHAPE_INVALID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diagnostics := ParseProcedure("skills/demo/assurance/procedure.yaml", []byte(tc.source))
			found := codes(diagnostics)
			if tc.wantBad == "" {
				if len(diagnostics) != 0 {
					t.Fatalf("expected accept, got %+v", diagnostics)
				}
				return
			}
			if !found[tc.wantBad] {
				t.Fatalf("expected %s, got %+v", tc.wantBad, diagnostics)
			}
		})
	}
}

func TestProcedureKeepsSourcePath(t *testing.T) {
	procedure, diagnostics := ParseProcedure("skills/demo/assurance/procedure.yaml", []byte(validObservationProcedure))
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected: %+v", diagnostics)
	}
	node := procedure.ByID["n1"]
	if node == nil || node.Observation == nil {
		t.Fatal("observation node not parsed")
	}
	if node.Observation.Capability != "cap.echo" {
		t.Fatalf("capability = %q", node.Observation.Capability)
	}
	if node.Observation.Ref.Line != 7 {
		t.Fatalf("observation line = %d, want 7", node.Observation.Ref.Line)
	}
	if len(node.Observation.Routes) != 1 || node.Observation.Routes[0].Target != "SUCCEEDED" {
		t.Fatalf("routes not parsed: %+v", node.Observation.Routes)
	}
}

func TestParsePredicatesStructural(t *testing.T) {
	valid := `predicates:
  p:
    parameters:
      - requestType: string
    evidence:
      requires:
        requestType:
          - urn:ctx:subject
    evaluator:
      type: cel
      expression: "true"
`
	set, diagnostics := ParsePredicates("skills/demo/assurance/predicates.yaml", []byte(valid))
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected: %+v", diagnostics)
	}
	if len(set.Definitions) != 1 || set.Definitions[0].Evaluator != "cel" || set.Definitions[0].Body != "true" {
		t.Fatalf("predicate not parsed: %+v", set.Definitions)
	}
	if len(set.Definitions[0].Params) != 1 || set.Definitions[0].Params[0].Name != "requestType" || set.Definitions[0].Params[0].Type != "string" {
		t.Fatalf("parameters not parsed: %+v", set.Definitions[0].Params)
	}

	badEvaluator := `predicates:
  p:
    parameters:
      - x: string
    evaluator:
      type: cel
      expression: "true"
      extra: nope
`
	if _, diagnostics := ParsePredicates("skills/demo/assurance/predicates.yaml", []byte(badEvaluator)); !codes(diagnostics)["UNKNOWN_FIELD"] {
		t.Fatalf("expected UNKNOWN_FIELD, got %+v", diagnostics)
	}

	twoKeyParameter := `predicates:
  p:
    parameters:
      - x: string
        y: int
    evaluator:
      type: cel
      expression: "true"
`
	if _, diagnostics := ParsePredicates("skills/demo/assurance/predicates.yaml", []byte(twoKeyParameter)); !codes(diagnostics)["PREDICATE_SHAPE_INVALID"] {
		t.Fatalf("expected PREDICATE_SHAPE_INVALID, got %+v", diagnostics)
	}
}
