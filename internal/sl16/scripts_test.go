package sl16

// CA-SL 1.6.0 §8.2 / §8.3 Script Registry checks and the artifact projection.
// All Scripts here are synthetic local fixtures; no Host Script execution is
// claimed.

import (
	"bytes"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

const transformRegistry = `scripts:
  normalize:
    file: scripts/normalize.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/normalize-input.schema.yaml
    outputSchema: schemas/normalize-output.schema.yaml
`

const transformScript = `def run(count, label=None):
    return {"total": count}
`

const transformInputSchema = `type: object
additionalProperties: false
required: [count]
properties:
  count:
    type: integer
  label:
    type: string
`

const transformOutputSchema = `type: object
additionalProperties: false
properties:
  total:
    type: integer
`

const transformProcedure = `start: n1
nodes:
  n1:
    operation:
      script: normalize
      arguments:
        count: 2
        label: "demo"
      routes:
        SUCCEEDED: SUCCEEDED
`

func transformPackage(overrides map[string]string) map[string][]byte {
	extra := map[string]string{
		"skills/demo/assurance/procedure.yaml":             transformProcedure,
		"skills/demo/scripts/manifest.yaml":                transformRegistry,
		"skills/demo/scripts/normalize.py":                 transformScript,
		"skills/demo/schemas/normalize-input.schema.yaml":  transformInputSchema,
		"skills/demo/schemas/normalize-output.schema.yaml": transformOutputSchema,
	}
	for path, content := range overrides {
		extra[path] = content
	}
	return assurancePackage("{}", extra)
}

func TestScriptRegistryBindsTransformAndBuildsArtifact(t *testing.T) {
	request := buildRequestFromFiles(transformPackage(nil))
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	for _, path := range []string{
		"skills/demo/compiled/scripts/normalize.py",
		"skills/demo/compiled/scripts/schemas/1.json",
		"skills/demo/compiled/scripts/schemas/2.json",
	} {
		if _, ok := artifact[path]; !ok {
			t.Fatalf("missing Script artifact %s: %v", path, sortedKeys2(artifact))
		}
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest invalid: %+v", diagnostics)
	}
	if len(manifest.Skills) != 1 || len(manifest.Skills[0].Scripts) != 1 {
		t.Fatalf("Script projection missing: %+v", manifest.Skills)
	}
	script := manifest.Skills[0].Scripts[0]
	if script.ScriptID != "normalize" || script.Purpose != "transform" || script.Entrypoint != "run" {
		t.Fatalf("Script identity = %+v", script)
	}
	if script.SourcePath != "scripts/normalize.py" || script.InputSchema.SourcePath != "schemas/normalize-input.schema.yaml" {
		t.Fatalf("Script source paths = %+v", script)
	}
	if script.OutputSchema == nil || script.OutputSchema.SourcePath != "schemas/normalize-output.schema.yaml" {
		t.Fatalf("Script output Schema missing: %+v", script)
	}
	scope := manifest.ValidationScope
	if !containsString(scope.ValidatedPasses, "ca-sl-1.6.0.script-registry") || !containsString(scope.ValidatedPasses, "ca-sl-1.6.0.script-contract") {
		t.Fatalf("Script passes not declared: %+v", scope)
	}
	if containsString(scope.NotValidated, "script-registry-binding") {
		t.Fatalf("stale notValidated entry: %+v", scope)
	}

	// The exact Script bytes and canonical Schema closures are deterministic.
	second, secondResult := BuildFiles(request)
	if !secondResult.Success {
		t.Fatalf("second build failed: %+v", secondResult.Diagnostics)
	}
	for path, data := range artifact {
		if !bytes.Equal(data, second[path]) {
			t.Fatalf("non-deterministic Script artifact: %s", path)
		}
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("verify rejected a clean Script artifact: %+v", diagnostics)
	}
}

func TestScriptRegistryRejections(t *testing.T) {
	cases := []struct {
		name      string
		overrides map[string]string
		wantCode  string
	}{
		{
			name:      "missing registry",
			overrides: map[string]string{"skills/demo/scripts/manifest.yaml": "scripts: {}\n"},
			wantCode:  "SCRIPT_REGISTRY_INVALID",
		},
		{
			name: "registry file absent",
			overrides: map[string]string{
				"skills/demo/scripts/manifest.yaml": "scripts:\n  normalize:\n    file: scripts/missing.py\n    entrypoint: run\n    purpose: transform\n    inputSchema: schemas/normalize-input.schema.yaml\n    outputSchema: schemas/normalize-output.schema.yaml\n",
			},
			wantCode: "SCRIPT_CONTRACT_INVALID",
		},
		{
			name: "entrypoint not top level",
			overrides: map[string]string{
				"skills/demo/scripts/normalize.py": "class Runner:\n    def run(self):\n        return {}\n",
			},
			wantCode: "SCRIPT_CONTRACT_INVALID",
		},
		{
			name: "transform without outputSchema",
			overrides: map[string]string{
				"skills/demo/scripts/manifest.yaml": "scripts:\n  normalize:\n    file: scripts/normalize.py\n    entrypoint: run\n    purpose: transform\n    inputSchema: schemas/normalize-input.schema.yaml\n",
			},
			wantCode: "SCRIPT_REGISTRY_INVALID",
		},
		{
			name: "predicate with outputSchema",
			overrides: map[string]string{
				"skills/demo/scripts/manifest.yaml": "scripts:\n  normalize:\n    file: scripts/normalize.py\n    entrypoint: run\n    purpose: predicate\n    inputSchema: schemas/normalize-input.schema.yaml\n    outputSchema: schemas/normalize-output.schema.yaml\n",
			},
			wantCode: "SCRIPT_REGISTRY_INVALID",
		},
		{
			name: "unknown Script purpose",
			overrides: map[string]string{
				"skills/demo/scripts/manifest.yaml": "scripts:\n  normalize:\n    file: scripts/normalize.py\n    entrypoint: run\n    purpose: helper\n    inputSchema: schemas/normalize-input.schema.yaml\n",
			},
			wantCode: "SCRIPT_REGISTRY_INVALID",
		},
		{
			name: "unknown Script field",
			overrides: map[string]string{
				"skills/demo/scripts/manifest.yaml": "scripts:\n  normalize:\n    file: scripts/normalize.py\n    entrypoint: run\n    purpose: transform\n    inputSchema: schemas/normalize-input.schema.yaml\n    outputSchema: schemas/normalize-output.schema.yaml\n    llmInvocable: true\n",
			},
			wantCode: "UNKNOWN_FIELD",
		},
		{
			name: "escaping Script path",
			overrides: map[string]string{
				"skills/demo/scripts/manifest.yaml": "scripts:\n  normalize:\n    file: scripts/../normalize.py\n    entrypoint: run\n    purpose: transform\n    inputSchema: schemas/normalize-input.schema.yaml\n    outputSchema: schemas/normalize-output.schema.yaml\n",
			},
			wantCode: "SCRIPT_REGISTRY_INVALID",
		},
		{
			name: "open Script input Schema",
			overrides: map[string]string{
				"skills/demo/schemas/normalize-input.schema.yaml": "type: object\nrequired: [count]\nproperties:\n  count:\n    type: integer\n",
			},
			wantCode: "SCRIPT_CONTRACT_INVALID",
		},
		{
			name: "operation references undeclared Script",
			overrides: map[string]string{
				"skills/demo/assurance/procedure.yaml": "start: n1\nnodes:\n  n1:\n    operation:\n      script: absent\n      arguments: {}\n      routes:\n        SUCCEEDED: SUCCEEDED\n",
			},
			wantCode: "SCRIPT_CONTRACT_INVALID",
		},
		{
			name: "operation references predicate Script",
			overrides: map[string]string{
				"skills/demo/scripts/manifest.yaml": "scripts:\n  normalize:\n    file: scripts/normalize.py\n    entrypoint: run\n    purpose: predicate\n    inputSchema: schemas/normalize-input.schema.yaml\n",
			},
			wantCode: "SCRIPT_CONTRACT_INVALID",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diagnostics := Check(transformPackage(tc.overrides))
			if !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}
}

func TestScriptTransformArgumentsBindToInputSchema(t *testing.T) {
	base := transformPackage(nil)
	cases := []struct {
		name      string
		arguments string
		wantCode  string
	}{
		{"missing required", "label: \"demo\"", "SCRIPT_CONTRACT_INVALID"},
		{"unknown argument", "count: 1\n        extra: true", "SCRIPT_CONTRACT_INVALID"},
		{"wrong literal type", "count: \"two\"", "SCRIPT_CONTRACT_INVALID"},
		{"scalar object argument", "count: 1\n        nested: {}", "SCRIPT_CONTRACT_INVALID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{}
			for path, data := range base {
				files[path] = string(data)
			}
			files["skills/demo/assurance/procedure.yaml"] = "start: n1\nnodes:\n  n1:\n    operation:\n      script: normalize\n      arguments:\n        " + tc.arguments + "\n      routes:\n        SUCCEEDED: SUCCEEDED\n"
			request := buildRequestFromFiles(assurancePackage("{}", files))
			artifact, result := BuildFiles(request)
			if result.Success || len(artifact) != 0 {
				t.Fatalf("invalid Script arguments produced an artifact: %+v", result)
			}
			if !containsCode(result.Diagnostics, tc.wantCode) {
				t.Fatalf("expected %s, got %+v", tc.wantCode, result.Diagnostics)
			}
		})
	}
}

func TestPredicateScriptInputContract(t *testing.T) {
	registry := `scripts:
  normalize:
    file: scripts/normalize.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/normalize-input.schema.yaml
    outputSchema: schemas/normalize-output.schema.yaml
  check:
    file: scripts/check.py
    entrypoint: evaluate
    purpose: predicate
    inputSchema: schemas/check-input.schema.yaml
`
	predicates := `predicates:
  ok:
    parameters:
      - label: string
    evaluator:
      type: script
      script: check
`
	procedure := `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: ok
          arguments: ["x"]
      routes:
        PASS: SUCCEEDED
        FAIL: SUCCEEDED
        UNKNOWN: SUCCEEDED
    operation:
      script: normalize
      arguments:
        count: 1
      routes:
        SUCCEEDED: SUCCEEDED
`
	validCheckSchema := `type: object
additionalProperties: false
required: [label, evidence]
properties:
  label:
    type: string
  evidence:
    type: object
    additionalProperties: false
    required: [label]
    properties:
      label:
        type: object
        additionalProperties: false
        required: [refs]
        properties:
          refs:
            type: array
            items:
              type: string
`
	files := map[string]string{
		"skills/demo/assurance/procedure.yaml":             procedure,
		"skills/demo/assurance/predicates.yaml":            predicates,
		"skills/demo/scripts/manifest.yaml":                registry,
		"skills/demo/scripts/normalize.py":                 transformScript,
		"skills/demo/scripts/check.py":                     "def evaluate(input):\n    return {\"result\": \"PASS\"}\n",
		"skills/demo/schemas/check-input.schema.yaml":      validCheckSchema,
		"skills/demo/schemas/normalize-input.schema.yaml":  transformInputSchema,
		"skills/demo/schemas/normalize-output.schema.yaml": transformOutputSchema,
	}
	packageFiles := assurancePackage("{}", files)
	if _, diagnostics := Check(packageFiles); len(diagnostics) != 0 {
		t.Fatalf("valid Predicate Script rejected: %+v", diagnostics)
	}
	if _, result := BuildFiles(buildRequestFromFiles(packageFiles)); !result.Success {
		t.Fatalf("valid Predicate Script Build failed: %+v", result.Diagnostics)
	}

	cases := []struct {
		name   string
		mutate func(map[string]string)
		code   string
	}{
		{
			name: "missing evidence projection",
			mutate: func(files map[string]string) {
				files["skills/demo/schemas/check-input.schema.yaml"] = "type: object\nadditionalProperties: false\nrequired: [label]\nproperties:\n  label:\n    type: string\n"
			},
			code: "SCRIPT_CONTRACT_INVALID",
		},
		{
			name: "missing business parameter",
			mutate: func(files map[string]string) {
				files["skills/demo/schemas/check-input.schema.yaml"] = `type: object
additionalProperties: false
required: [evidence]
properties:
  evidence:
    type: object
    additionalProperties: false
    required: [label]
    properties:
      label:
        type: object
        additionalProperties: false
        required: [refs]
        properties:
          refs:
            type: array
            items:
              type: string
`
			},
			code: "SCRIPT_CONTRACT_INVALID",
		},
		{
			name: "wrong primitive type",
			mutate: func(files map[string]string) {
				files["skills/demo/schemas/check-input.schema.yaml"] = `type: object
additionalProperties: false
required: [label, evidence]
properties:
  label:
    type: integer
  evidence:
    type: object
    additionalProperties: false
    required: [label]
    properties:
      label:
        type: object
        additionalProperties: false
        required: [refs]
        properties:
          refs:
            type: array
            items:
              type: string
`
			},
			code: "SCRIPT_CONTRACT_INVALID",
		},
		{
			name: "reserved evidence parameter",
			mutate: func(files map[string]string) {
				files["skills/demo/assurance/predicates.yaml"] = `predicates:
  ok:
    parameters:
      - evidence: string
    evaluator:
      type: script
      script: check
`
			},
			code: "PREDICATE_SHAPE_INVALID",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			modified := map[string]string{}
			for path, content := range files {
				modified[path] = content
			}
			tc.mutate(modified)
			_, diagnostics := Check(assurancePackage("{}", modified))
			if !codes(diagnostics)[tc.code] {
				t.Fatalf("expected %s, got %+v", tc.code, diagnostics)
			}
		})
	}
}

func evidenceGuaranteeSnapshot(t *testing.T, exports []api2.Export, files ...string) Snapshot {
	t.Helper()
	snapshot := testSnapshot(t, "mas", "urn:example:mas", exports, files...)
	return snapshot
}

func evidencePredicateFiles(guarantee string) map[string]string {
	return map[string]string{
		"skills/demo/assurance/contract.yaml": `dependencies:
  mas: urn:example:mas
`,
		"skills/demo/assurance/procedure.yaml": `start: n1
nodes:
  n1:
    precondition:
      predicates:
        - predicate: ok
          arguments: ["x"]
      routes:
        PASS: SUCCEEDED
        FAIL: SUCCEEDED
        UNKNOWN: SUCCEEDED
`,
		"skills/demo/assurance/predicates.yaml": `predicates:
  ok:
    parameters:
      - label: string
    evidence:
      requires:
        label:
          - ` + guarantee + `
    evaluator:
      type: cel
      expression: "label != ''"
`,
	}
}

func evidenceRequest(t *testing.T, files map[string]string, snapshot Snapshot) api2.BuildRequest {
	t.Helper()
	request := buildRequestFromFiles(assurancePackage("{}", files))
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	return request
}

func evidenceGuaranteeExports(prefix string) []api2.Export {
	return []api2.Export{
		{Kind: "schema", ID: prefix + ":in", Owner: "urn:example:publisher", Dialect: "g4", Path: "in.schema.json"},
		{Kind: "schema", ID: prefix + ":out", Owner: "urn:example:publisher", Dialect: "g4", Path: "out.schema.json"},
		{Kind: "callable", ID: prefix + ":op", Owner: "urn:example:publisher", CallableKind: "operation", Effect: "READ", InputSchemaRef: prefix + ":in", OutputSchemaRef: prefix + ":out"},
		{Kind: "capability", ID: prefix + ".op", Owner: "urn:example:publisher", Callables: []string{prefix + ":op"}},
		{Kind: "evidenceGuarantee", ID: "guarantee.qos", Owner: "urn:example:publisher", Path: "evidence.json"},
	}
}

func TestPredicateEvidenceGuaranteeLink(t *testing.T) {
	snapshot := evidenceGuaranteeSnapshot(t, evidenceGuaranteeExports("urn:example:mas"), "in.schema.json", "out.schema.json", "evidence.json")
	for _, reference := range []string{"mas::guarantee.qos", "mas.guarantee.qos", "guarantee.qos"} {
		t.Run(reference, func(t *testing.T) {
			request := evidenceRequest(t, evidencePredicateFiles(reference), snapshot)
			artifact, result := BuildFiles(request)
			if !result.Success {
				t.Fatalf("guarantee reference %q rejected: %+v", reference, result.Diagnostics)
			}
			manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
			if err != nil {
				t.Fatalf("manifest decode: %v", err)
			}
			if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
				t.Fatalf("manifest invalid: %+v", diagnostics)
			}
			if len(manifest.DependencyClosure) != 1 || len(manifest.DependencyClosure[0].EvidenceGuaranteeExports) != 1 {
				t.Fatalf("Evidence guarantee export missing from closure: %+v", manifest.DependencyClosure)
			}
			if manifest.DependencyClosure[0].EvidenceGuaranteeExports[0].ID != "guarantee.qos" {
				t.Fatalf("Evidence guarantee export = %+v", manifest.DependencyClosure[0].EvidenceGuaranteeExports[0])
			}
			skill := manifest.Skills[0]
			if len(skill.EvidenceGuarantees) != 1 {
				t.Fatalf("Evidence guarantee binding missing: %+v", skill.EvidenceGuarantees)
			}
			binding := skill.EvidenceGuarantees[0]
			if binding.ExportID != "guarantee.qos" || binding.DependencyID != "mas" || binding.Parameter != "label" {
				t.Fatalf("Evidence guarantee binding = %+v", binding)
			}
			if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
				t.Fatalf("verify rejected a clean Evidence artifact: %+v", diagnostics)
			}
		})
	}
}

func TestScriptArtifactSelfValidationAndTamper(t *testing.T) {
	request := buildRequestFromFiles(transformPackage(nil))
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}

	dropped := manifest
	dropped.Skills = append([]api2.SkillArtifact{}, manifest.Skills...)
	dropped.Skills[0] = manifest.Skills[0]
	dropped.Skills[0].CompiledFiles = []string{"skills/demo/compiled/procedure.json", "skills/demo/compiled/ingress-links.json"}
	if diagnostics := api2.ValidateArtifactManifest(dropped); !hasAPI2Code(diagnostics, "OUTPUT_FILE_MISSING") {
		t.Fatalf("missing Script compiled entry accepted: %+v", diagnostics)
	}

	renamed := manifest
	renamed.Skills = append([]api2.SkillArtifact{}, manifest.Skills...)
	renamed.Skills[0] = manifest.Skills[0]
	renamed.Skills[0].Scripts = append([]api2.ScriptBinding{}, manifest.Skills[0].Scripts...)
	renamed.Skills[0].Scripts[0].ArtifactPath = "skills/demo/compiled/scripts/other.py"
	if diagnostics := api2.ValidateArtifactManifest(renamed); !hasAPI2Code(diagnostics, "OUTPUT_FILE_MISSING") {
		t.Fatalf("unlisted Script artifact accepted: %+v", diagnostics)
	}

	missingOutput := manifest
	missingOutput.Skills = append([]api2.SkillArtifact{}, manifest.Skills...)
	missingOutput.Skills[0] = manifest.Skills[0]
	missingOutput.Skills[0].Scripts = append([]api2.ScriptBinding{}, manifest.Skills[0].Scripts...)
	missingOutput.Skills[0].Scripts[0].OutputSchema = nil
	if diagnostics := api2.ValidateArtifactManifest(missingOutput); !hasAPI2Code(diagnostics, "SCRIPT_CONTRACT_INVALID") {
		t.Fatalf("transform Script without outputSchema accepted: %+v", diagnostics)
	}

	tampered := map[string][]byte{}
	for path, data := range artifact {
		tampered[path] = append([]byte{}, data...)
	}
	scriptPath := "skills/demo/compiled/scripts/normalize.py"
	tampered[scriptPath] = append(tampered[scriptPath], []byte("\n# changed\n")...)
	if diagnostics := VerifyArtifact(request, tampered); !containsCode(diagnostics, "ARTIFACT_VERIFY_INVALID") {
		t.Fatalf("verify accepted tampered Script bytes: %+v", diagnostics)
	}
}

func hasAPI2Code(diagnostics []api2.Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}

func TestEvidenceArtifactSelfValidation(t *testing.T) {
	snapshot := evidenceGuaranteeSnapshot(t, evidenceGuaranteeExports("urn:example:mas"), "in.schema.json", "out.schema.json", "evidence.json")
	request := evidenceRequest(t, evidencePredicateFiles("mas::guarantee.qos"), snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	manifest.Skills = append([]api2.SkillArtifact{}, manifest.Skills...)
	manifest.Skills[0].EvidenceGuarantees = append([]api2.EvidenceGuaranteeBinding{}, manifest.Skills[0].EvidenceGuarantees...)
	manifest.Skills[0].EvidenceGuarantees[0].Owner = "urn:example:other"

	if diagnostics := api2.ValidateArtifactManifest(manifest); !hasAPI2Code(diagnostics, "DEPENDENCY_OWNER_MISMATCH") {
		t.Fatalf("Evidence guarantee owner disagreement accepted: %+v", diagnostics)
	}
}

func TestPredicateEvidenceGuaranteeRejections(t *testing.T) {
	snapshot := evidenceGuaranteeSnapshot(t, evidenceGuaranteeExports("urn:example:mas"), "in.schema.json", "out.schema.json", "evidence.json")
	second := testSnapshot(t, "other", "urn:example:other", evidenceGuaranteeExports("urn:example:other"), "in.schema.json", "out.schema.json", "evidence.json")

	cases := []struct {
		name       string
		guarantee  string
		withSecond bool
		wantCode   string
	}{
		{"unknown guarantee", "mas::guarantee.absent", false, "EVIDENCE_GUARANTEE_LINK_INVALID"},
		{"unknown alias", "other::guarantee.qos", false, "EVIDENCE_GUARANTEE_LINK_INVALID"},
		{"ambiguous unqualified", "guarantee.qos", true, "EVIDENCE_GUARANTEE_LINK_INVALID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := evidenceRequest(t, evidencePredicateFiles(tc.guarantee), snapshot)
			if tc.withSecond {
				request.ResolvedDependencies = append(request.ResolvedDependencies, api2.ResolvedDependency{
					DependencyID: second.Alias, Kind: api2.DependencyKindInterfacePackage,
					StablePackageID: second.StablePackageID, Version: second.Version,
					Publisher: second.Publisher, LanguageTarget: api2.LanguageTarget,
					InterfacePackagePath: second.InterfacePackagePath, Files: snapshotFiles(second),
				})
				// The second alias is undeclared, so declare it in the Contract.
				files := evidencePredicateFiles(tc.guarantee)
				files["skills/demo/assurance/contract.yaml"] = "dependencies:\n  mas: urn:example:mas\n  other: urn:example:other\n"
				request = evidenceRequest(t, files, snapshot)
				request.ResolvedDependencies = append(request.ResolvedDependencies, api2.ResolvedDependency{
					DependencyID: second.Alias, Kind: api2.DependencyKindInterfacePackage,
					StablePackageID: second.StablePackageID, Version: second.Version,
					Publisher: second.Publisher, LanguageTarget: api2.LanguageTarget,
					InterfacePackagePath: second.InterfacePackagePath, Files: snapshotFiles(second),
				})
			}
			artifact, result := BuildFiles(request)
			if result.Success || len(artifact) != 0 {
				t.Fatalf("invalid Evidence guarantee produced an artifact: %+v", result)
			}
			if !containsCode(result.Diagnostics, tc.wantCode) {
				t.Fatalf("expected %s, got %+v", tc.wantCode, result.Diagnostics)
			}
		})
	}
}
