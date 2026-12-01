package sl16

// Procedure argument / Predicate signature semantics tests (P1-06 / P1-07).
// All Interface Packages below are synthetic TEST_FIXTURE_ONLY inputs.

import (
	"encoding/json"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

const argumentInputSchema = `{
  "$id": "urn:example:in",
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "supi": {"type": "string"},
    "count": {"type": "integer"},
    "flag": {"type": "boolean"},
    "note": {"type": ["string", "null"]}
  },
  "required": ["supi"]
}`

const argumentOutputSchema = `{
  "$id": "urn:example:out",
  "type": "object",
  "additionalProperties": false,
  "properties": {"value": {"type": "string"}},
  "required": ["value"]
}`

func argumentManifest(t *testing.T, packageID string, exports []api2.Export, files ...string) []byte {
	t.Helper()
	pkg := api2.InterfacePackage{
		APIVersion:     api2.InterfacePackageAPIVersion,
		PackageID:      packageID,
		Version:        "1.6.0",
		LanguageTarget: api2.LanguageTarget,
		Publisher:      api2.Publisher{ID: "urn:example:publisher", Kind: "owner"},
		Dependencies:   []api2.PackageEdge{},
		Exports:        exports,
		Files:          []api2.FileEntry{{Path: "manifest.json"}},
	}
	for _, name := range files {
		pkg.Files = append(pkg.Files, api2.FileEntry{Path: name})
	}
	raw, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	return raw
}

func argumentSnapshot(t *testing.T, alias, packageID string, exports []api2.Export, files map[string]string) Snapshot {
	t.Helper()
	names := make([]string, 0, len(files))
	contents := map[string][]byte{}
	for name, content := range files {
		names = append(names, name)
		contents[name] = []byte(content)
	}
	contents["manifest.json"] = argumentManifest(t, packageID, exports, names...)
	return Snapshot{
		Alias: alias, StablePackageID: packageID, Version: "1.6.0",
		Publisher:            api2.Publisher{ID: "urn:example:publisher", Kind: "owner"},
		InterfacePackagePath: "manifest.json", Files: contents,
	}
}

func argumentCapabilityExports() []api2.Export {
	return []api2.Export{
		{Kind: "capability", ID: "mas.x", Owner: "o", Callables: []string{"C"}},
		{Kind: "capability", ID: "mas.obs", Owner: "o", Callables: []string{"O"}},
		{Kind: "callable", ID: "C", Owner: "o", CallableKind: "operation", Effect: "MUTATION", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
		{Kind: "callable", ID: "O", Owner: "o", CallableKind: "observation", Effect: "READ", InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out"},
		{Kind: "schema", ID: "urn:in", Owner: "o", Dialect: "g4", Path: "schemas/in.json"},
		{Kind: "schema", ID: "urn:out", Owner: "o", Dialect: "g4", Path: "schemas/out.json"},
	}
}

func argumentSnapshotDefault(t *testing.T) Snapshot {
	t.Helper()
	return argumentSnapshot(t, "mas", "urn:example:mas", argumentCapabilityExports(), map[string]string{
		"schemas/in.json":  argumentInputSchema,
		"schemas/out.json": argumentOutputSchema,
	})
}

const argumentContract = `dependencies:
  mas: urn:example:mas
capabilities:
  - mas.x
`

const argumentObservationContract = `dependencies:
  mas: urn:example:mas
capabilities:
  - mas.x
  - mas.obs
`

func argumentSkill(t *testing.T, contract, procedure, predicates string) *CheckedSkill {
	t.Helper()
	extra := map[string]string{"skills/demo/assurance/procedure.yaml": procedure}
	if predicates != "" {
		extra["skills/demo/assurance/predicates.yaml"] = predicates
	}
	result, diagnostics := Check(assurancePackage(contract, extra))
	if len(diagnostics) != 0 {
		t.Fatalf("skill package rejected before link: %+v", diagnostics)
	}
	if len(result.Skills) != 1 {
		t.Fatalf("no checked skill")
	}
	return result.Skills[0]
}

const argumentCallProcedure = `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: abc
        count: 1
        flag: true
      routes:
        SUCCEEDED: SUCCEEDED
`

func TestProcedureArgumentsBindToCallableInputSchema(t *testing.T) {
	skill := argumentSkill(t, argumentContract, argumentCallProcedure, "")
	bindings, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)})
	if len(diagnostics) != 0 {
		t.Fatalf("valid arguments rejected: %+v", diagnostics)
	}
	if len(bindings) != 1 {
		t.Fatalf("bindings = %+v", bindings)
	}
}

func TestProcedureArgumentRejections(t *testing.T) {
	cases := []struct {
		name      string
		arguments string
		wantCode  string
	}{
		{"missing required", "count: 1", "INPUT_TYPE_MISMATCH"},
		{"unknown argument", "supi: abc\n        other: 1", "INPUT_TYPE_MISMATCH"},
		{"literal type mismatch", "supi: 5", "INPUT_TYPE_MISMATCH"},
		{"integer literal for boolean", "supi: abc\n        flag: 1", "INPUT_TYPE_MISMATCH"},
		{"inline object rejected", "supi: {a: b}", "INPUT_TYPE_MISMATCH"},
		{"inline array rejected", "supi: [a]", "INPUT_TYPE_MISMATCH"},
		{"unknown source root", "supi: unknown.subject.supi", "SOURCE_PATH_INVALID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			procedure := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        ` + tc.arguments + `
      routes:
        SUCCEEDED: SUCCEEDED
`
			skill := argumentSkill(t, argumentContract, procedure, "")
			_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)})
			if !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}
}

func TestProcedureSourcePathTypeAndAvailability(t *testing.T) {
	contextSchema := `{
  "$id": "urn:connectionagent:ca:context:subject:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "supi": {"type": "string"},
    "pduSessionId": {"type": "integer"},
    "ue": {"$ref": "ue.schema.json"}
  },
  "required": ["supi", "pduSessionId", "ue"]
}`
	ueSchema := `{
  "$id": "urn:connectionagent:ca:context:ue:v1",
  "type": "object",
  "additionalProperties": false,
  "properties": {"supi": {"type": "string"}},
  "required": ["supi"]
}`
	contract := `dependencies:
  mas: urn:example:mas
  host-context: urn:connectionagent:ca:host-context
contexts:
  subject: host-context::urn:connectionagent:ca:context:subject:v1
capabilities:
  - mas.x
`
	contextExport := []api2.Export{{
		Kind: "schema", ID: "urn:connectionagent:ca:context:subject:v1", Owner: "urn:connectionagent:owner:ca-context",
		Dialect: "g4", Path: "subject.schema.json",
	}}
	newContext := func(t *testing.T) Snapshot {
		return contextSnapshot(t, hostContextPublisher(), "2.0.0", map[string]string{
			"subject.schema.json": contextSchema,
			"ue.schema.json":      ueSchema,
		}, contextExport)
	}

	valid := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: context.subject.supi
        count: context.subject.pduSessionId
        flag: true
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := argumentSkill(t, contract, valid, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t), newContext(t)}); len(diagnostics) != 0 {
		t.Fatalf("typed Context SourcePaths rejected: %+v", diagnostics)
	}

	nested := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: context.subject.ue.supi
        flag: true
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill = argumentSkill(t, contract, nested, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t), newContext(t)}); len(diagnostics) != 0 {
		t.Fatalf("nested $ref Context SourcePath rejected: %+v", diagnostics)
	}

	whole := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: context.subject
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill = argumentSkill(t, contract, whole, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t), newContext(t)}); !codes(diagnostics)["SOURCE_PATH_INVALID"] {
		t.Fatalf("whole Context copy accepted: %+v", diagnostics)
	}

	wrongType := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: context.subject.pduSessionId
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill = argumentSkill(t, contract, wrongType, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t), newContext(t)}); !codes(diagnostics)["INPUT_TYPE_MISMATCH"] {
		t.Fatalf("integer Context SourcePath accepted for a string argument: %+v", diagnostics)
	}
}

func TestProcedureProducerOutputSourcePath(t *testing.T) {
	valid := `start: n1
nodes:
  n1:
    observation:
      capability: mas.obs
      arguments:
        supi: abc
      routes:
        SUCCEEDED: n2
  n2:
    operation:
      capability: mas.x
      arguments:
        supi: n1.observation.output.value
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill := argumentSkill(t, argumentObservationContract, valid, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); len(diagnostics) != 0 {
		t.Fatalf("producer output SourcePath rejected: %+v", diagnostics)
	}

	unavailable := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        supi: n2.operation.output.value
      routes:
        SUCCEEDED: n2
  n2:
    operation:
      capability: mas.x
      arguments:
        supi: abc
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill = argumentSkill(t, argumentContract, unavailable, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); !codes(diagnostics)["SOURCE_NOT_AVAILABLE"] {
		t.Fatalf("producer that does not dominate the consumer was accepted: %+v", diagnostics)
	}

	wrongProducerType := `start: n1
nodes:
  n1:
    observation:
      capability: mas.obs
      arguments:
        supi: abc
      routes:
        SUCCEEDED: n2
  n2:
    operation:
      capability: mas.x
      arguments:
        count: n1.observation.output.value
      routes:
        SUCCEEDED: SUCCEEDED
`
	skill = argumentSkill(t, argumentObservationContract, wrongProducerType, "")
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{argumentSnapshotDefault(t)}); !codes(diagnostics)["INPUT_TYPE_MISMATCH"] {
		t.Fatalf("string producer output accepted for an integer argument: %+v", diagnostics)
	}
}

const argumentPredicateSet = `predicates:
  ok:
    parameters:
      - label: string
      - count: integer
    evaluator:
      type: cel
      expression: "label != ''"
`

func predicateProcedure(arguments string) string {
	return `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: ok
          arguments: [` + arguments + `]
    operation:
      script: transform
      arguments: {}
`
}

func TestPredicateCallBindsToDefinition(t *testing.T) {
	skill := argumentSkill(t, "{}", predicateProcedure("abc, 1"), argumentPredicateSet)
	if _, _, _, diagnostics := LinkCapabilities(skill, nil); len(diagnostics) != 0 {
		t.Fatalf("valid Predicate call rejected: %+v", diagnostics)
	}

	cases := []struct {
		name      string
		arguments string
		wantCode  string
	}{
		{"arity", "abc", "PREDICATE_ARITY_MISMATCH"},
		{"type", `abc, "one"`, "PREDICATE_TYPE_MISMATCH"},
		{"null", "abc, null", "PREDICATE_TYPE_MISMATCH"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			skill := argumentSkill(t, "{}", predicateProcedure(tc.arguments), argumentPredicateSet)
			if _, _, _, diagnostics := LinkCapabilities(skill, nil); !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}

	undefined := `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: missing
          arguments: [abc, 1]
    operation:
      script: transform
      arguments: {}
`
	skill = argumentSkill(t, "{}", undefined, argumentPredicateSet)
	if _, _, _, diagnostics := LinkCapabilities(skill, nil); !codes(diagnostics)["PREDICATE_TYPE_MISMATCH"] {
		t.Fatalf("undefined Predicate accepted: %+v", diagnostics)
	}
}

func TestPredicateParameterUsesDeclaredSchema(t *testing.T) {
	predicates := `predicates:
  typed:
    parameters:
      - subject: schemas/subject.schema.yaml
    evaluator:
      type: cel
      expression: "subject.supi != ''"
`
	procedure := `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: typed
          arguments: [context.subject.ue]
    operation:
      script: transform
      arguments: {}
`
	contract := `dependencies:
  host-context: urn:connectionagent:ca:host-context
contexts:
  subject: host-context::urn:connectionagent:ca:context:subject:v1
`
	localSchema := `{"$id":"urn:demo:subject","type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}`
	newFiles := func(withSchema bool) map[string][]byte {
		extra := map[string]string{
			"skills/demo/assurance/procedure.yaml":  procedure,
			"skills/demo/assurance/predicates.yaml": predicates,
		}
		if withSchema {
			extra["skills/demo/schemas/subject.schema.yaml"] = localSchema
		}
		return assurancePackage(contract, extra)
	}
	checked := func(files map[string][]byte, t *testing.T) *CheckedSkill {
		t.Helper()
		result, diagnostics := Check(files)
		if len(diagnostics) != 0 {
			t.Fatalf("package rejected before link: %+v", diagnostics)
		}
		return result.Skills[0]
	}

	contextSchema := `{"$id":"urn:connectionagent:ca:context:subject:v1","type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"},"ue":{"type":"object","additionalProperties":false,"properties":{"supi":{"type":"string"}},"required":["supi"]}},"required":["ue"]}`
	snapshot := contextSnapshot(t, hostContextPublisher(), "2.0.0", map[string]string{"subject.schema.json": contextSchema}, hostContextExports())

	if _, _, _, diagnostics := LinkCapabilities(checked(newFiles(false), t), []Snapshot{snapshot}); !codes(diagnostics)["PREDICATE_TYPE_MISMATCH"] {
		t.Fatalf("missing local Predicate Schema was not rejected: %+v", diagnostics)
	}
	if _, _, _, diagnostics := LinkCapabilities(checked(newFiles(true), t), []Snapshot{snapshot}); len(diagnostics) != 0 {
		t.Fatalf("local Predicate Schema was not used: %+v", diagnostics)
	}
}

func TestBuildFailsClosedOnProcedureArgumentMismatch(t *testing.T) {
	request := buildRequestFromFiles(assurancePackage(argumentContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments:
        count: 1
      routes:
        SUCCEEDED: SUCCEEDED
`,
	}))
	snapshot := argumentSnapshotDefault(t)
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if result.Success || len(artifact) != 0 {
		t.Fatalf("argument mismatch produced an artifact: %+v", result)
	}
	if !containsCode(result.Diagnostics, "INPUT_TYPE_MISMATCH") {
		t.Fatalf("argument mismatch diagnostic missing: %+v", result.Diagnostics)
	}

	request = buildRequestFromFiles(assurancePackage(argumentContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": argumentCallProcedure,
	}))
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result = BuildFiles(request)
	if !result.Success {
		t.Fatalf("valid arguments failed the Build: %+v", result.Diagnostics)
	}
	if len(artifact) == 0 {
		t.Fatal("valid arguments produced no artifact")
	}
}
