package sl16

// P1-10 tests: Producer availability must be a stage-level fact, not Node-level
// dominance.

import "testing"

const stagePredicateSet = `predicates:
  ok:
    parameters:
      - label: string
      - count: integer
    evaluator:
      type: cel
      expression: "label != ''"
`

func stageSkill(t *testing.T, procedure string) *CheckedSkill {
	t.Helper()
	return argumentSkill(t, masOnlyContract, procedure, stagePredicateSet)
}

func TestProducerSkippedByPreconditionRouteIsUnavailable(t *testing.T) {
	procedure := `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: ok
          arguments: [abc, 1]
      routes:
        FAIL: n2
        UNKNOWN: n2
    operation:
      capability: mas.x
      arguments:
        supi: abc
      routes:
        SUCCEEDED: n2
        FAILED: FAILED
  n2:
    operation:
      capability: mas.x
      arguments:
        supi: n1.operation.output.value
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := stageSkill(t, procedure)
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); !codes(diagnostics)["SOURCE_NOT_AVAILABLE"] {
		t.Fatalf("Producer bypassed by a precondition route was accepted: %+v", diagnostics)
	}
}

func TestProducerSkippedByOperationFailureIsUnavailable(t *testing.T) {
	procedure := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: abc
      routes:
        SUCCEEDED: n2
        FAILED: n3
  n2:
    operation:
      capability: mas.x
      arguments:
        supi: abc
      routes:
        SUCCEEDED: SUCCEEDED
  n3:
    operation:
      capability: mas.x
      arguments:
        supi: n1.operation.output.value
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := stageSkill(t, procedure)
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); !codes(diagnostics)["SOURCE_NOT_AVAILABLE"] {
		t.Fatalf("Producer on the SUCCEEDED-only edge was accepted on a FAILED path: %+v", diagnostics)
	}
}

func TestProducerSkippedByOperationRouteIsUnavailable(t *testing.T) {
	procedure := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: abc
      routes:
        SUCCEEDED: n2
    observation:
      capability: mas.obs
      arguments:
        supi: abc
      routes:
        SUCCEEDED: n3
  n2:
    operation:
      capability: mas.x
      arguments:
        supi: n1.observation.output.value
      routes:
        SUCCEEDED: SUCCEEDED
  n3:
    operation:
      capability: mas.x
      arguments:
        supi: abc
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := argumentSkill(t, `dependencies:
  mas: urn:example:mas
capabilities:
  - mas.x
  - mas.obs
`, procedure, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); !codes(diagnostics)["SOURCE_NOT_AVAILABLE"] {
		t.Fatalf("observation skipped by an operation route was treated as produced: %+v", diagnostics)
	}
}

func TestProducerOnEveryNormalPathIsAvailable(t *testing.T) {
	procedure := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: abc
      routes:
        SUCCEEDED: n2
        FAILED: FAILED
  n2:
    operation:
      capability: mas.x
      arguments:
        supi: n1.operation.output.value
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := stageSkill(t, procedure)
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); len(diagnostics) != 0 {
		t.Fatalf("producer on every normal path rejected: %+v", diagnostics)
	}
}

func TestSameNodeLaterStageCanUseEarlierProducer(t *testing.T) {
	procedure := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: abc
    observation:
      capability: mas.obs
      arguments:
        supi: n1.operation.output.value
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := argumentSkill(t, `dependencies:
  mas: urn:example:mas
capabilities:
  - mas.x
  - mas.obs
`, procedure, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); len(diagnostics) != 0 {
		t.Fatalf("later stage in the same Node rejected its earlier producer: %+v", diagnostics)
	}
}
