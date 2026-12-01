package sl16

// P1-13: Predicate Evidence shape, `requires` structure and parameter
// references.

import "testing"

func evidencePackage(predicate string) map[string][]byte {
	procedure := `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: p
          arguments: [abc]
    operation:
      script: transform
      arguments: {}
`
	return assurancePackage("{}", map[string]string{
		"skills/demo/assurance/procedure.yaml":  procedure,
		"skills/demo/assurance/predicates.yaml": predicate,
	})
}

func TestPredicateEvidenceShape(t *testing.T) {
	base := `predicates:
  p:
    parameters:
      - label: string
    evaluator:
      type: cel
      expression: "label != ''"
`
	valid := base + `    evidence:
      requires:
        label:
          - urn:owner:guarantee:v1
`
	result, diagnostics := Check(evidencePackage(valid))
	if len(diagnostics) != 0 || len(result.Skills) != 1 {
		t.Fatalf("valid Evidence rejected: %+v", diagnostics)
	}

	cases := []struct {
		name      string
		evidence  string
		wantCodes []string
	}{
		{
			name:      "missing requires",
			evidence:  "    evidence:\n      other: {}\n",
			wantCodes: []string{"UNKNOWN_FIELD", "PREDICATE_EVIDENCE_REQUIRED"},
		},
		{
			name:      "empty evidence",
			evidence:  "    evidence: {}\n",
			wantCodes: []string{"PREDICATE_EVIDENCE_REQUIRED"},
		},
		{
			name:      "undeclared parameter",
			evidence:  "    evidence:\n      requires:\n        missing:\n          - urn:owner:guarantee:v1\n",
			wantCodes: []string{"EVIDENCE_GUARANTEE_LINK_INVALID"},
		},
		{
			name:      "empty guarantee list",
			evidence:  "    evidence:\n      requires:\n        label: []\n",
			wantCodes: []string{"PREDICATE_EVIDENCE_UNSATISFIABLE"},
		},
		{
			name:      "non-string guarantee",
			evidence:  "    evidence:\n      requires:\n        label:\n          - 1\n",
			wantCodes: []string{"PREDICATE_EVIDENCE_UNSATISFIABLE"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diagnostics := Check(evidencePackage(base + tc.evidence))
			found := codes(diagnostics)
			for _, want := range tc.wantCodes {
				if !found[want] {
					t.Fatalf("expected %s, got %+v", want, diagnostics)
				}
			}
		})
	}
}
