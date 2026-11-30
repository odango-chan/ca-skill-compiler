package sl16

import "testing"

func procedurePackage(contract, procedure string) map[string][]byte {
	return assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": procedure,
	})
}

func TestCheckProcedureCapabilityGrants(t *testing.T) {
	contract := "capabilities:\n  - cap.echo\n"
	procedure := `start: n1
nodes:
  n1:
    operation:
      capability: cap.echo
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	if _, diagnostics := Check(procedurePackage(contract, procedure)); len(diagnostics) != 0 {
		t.Fatalf("granted Capability rejected: %+v", diagnostics)
	}

	ungranted := `start: n1
nodes:
  n1:
    operation:
      capability: cap.other
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	if _, diagnostics := Check(procedurePackage("capabilities: []\n", ungranted)); !codes(diagnostics)["CAPABILITY_NOT_GRANTED"] {
		t.Fatalf("expected CAPABILITY_NOT_GRANTED, got %+v", diagnostics)
	}

	unused := `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	if _, diagnostics := Check(procedurePackage(contract, unused)); !codes(diagnostics)["CAPABILITY_GRANT_UNUSED"] {
		t.Fatalf("expected CAPABILITY_GRANT_UNUSED, got %+v", diagnostics)
	}
}

func TestCheckProcedureRouteAndCycle(t *testing.T) {
	dangling := `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: nope
`
	if _, diagnostics := Check(procedurePackage("{}", dangling)); !codes(diagnostics)["ROUTE_TARGET_INVALID"] {
		t.Fatalf("expected ROUTE_TARGET_INVALID, got %+v", diagnostics)
	}

	cycle := `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: n2
  n2:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: n1
`
	if _, diagnostics := Check(procedurePackage("{}", cycle)); !codes(diagnostics)["CONTROL_FLOW_CYCLE"] {
		t.Fatalf("expected CONTROL_FLOW_CYCLE, got %+v", diagnostics)
	}

	reserved := `start: SUCCEEDED
nodes:
  SUCCEEDED:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	if _, diagnostics := Check(procedurePackage("{}", reserved)); !codes(diagnostics)["NODE_ID_RESERVED"] {
		t.Fatalf("expected NODE_ID_RESERVED, got %+v", diagnostics)
	}
}
