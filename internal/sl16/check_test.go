package sl16

import "testing"

const defaultTransformRegistry = `scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`

const defaultTransformScript = `def run(value=None):
    return {}
`

const defaultTransformInputSchema = `{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`

const defaultTransformOutputSchema = `{"type":"object","additionalProperties":false,"properties":{}}`

func assurancePackage(contract string, extra map[string]string) map[string][]byte {
	files := map[string][]byte{
		"skills/demo/SKILL.md":                             []byte("---\nname: demo\ndescription: demo\n---\n"),
		"skills/demo/assurance/contract.yaml":              []byte(contract),
		"skills/demo/scripts/manifest.yaml":                []byte(defaultTransformRegistry),
		"skills/demo/scripts/transform.py":                 []byte(defaultTransformScript),
		"skills/demo/schemas/transform-input.schema.yaml":  []byte(defaultTransformInputSchema),
		"skills/demo/schemas/transform-output.schema.yaml": []byte(defaultTransformOutputSchema),
	}
	for path, content := range extra {
		files[path] = []byte(content)
	}
	return files
}

const minimalProcedure = `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

func TestCheckEventOnlyPackage(t *testing.T) {
	files := assurancePackage(`when: "event.type == 'nsmf.create-sm-context'"`, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
	})
	result, diagnostics := Check(files)
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if len(result.Skills) != 1 || result.Skills[0].When == nil {
		t.Fatalf("event-only when not checked: %+v", result.Skills)
	}
}

func TestCheckInputPackage(t *testing.T) {
	files := assurancePackage(
		"when: \"has(input.requestType) && input.requestType == 'INITIAL_REQUEST'\"\nrequestSchema: schemas/req.schema.yaml\n",
		map[string]string{
			"skills/demo/assurance/procedure.yaml": minimalProcedure,
			"skills/demo/schemas/req.schema.yaml":  inputSchema,
		},
	)
	result, diagnostics := Check(files)
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	skill := result.Skills[0]
	if skill.RequestSchema == nil || skill.When == nil {
		t.Fatalf("input when not checked: %+v", skill)
	}
}

func TestCheckRejections(t *testing.T) {
	cases := []struct {
		name     string
		contract string
		extra    map[string]string
		wantCode string
	}{
		{
			name:     "unguarded optional",
			contract: "when: \"input.requestType == 'INITIAL_REQUEST'\"\nrequestSchema: schemas/req.schema.yaml\n",
			extra:    map[string]string{"skills/demo/schemas/req.schema.yaml": inputSchema},
			wantCode: "CEL_INVALID",
		},
		{
			name:     "input without schema",
			contract: "when: \"input.requestType == 'INITIAL_REQUEST'\"\n",
			wantCode: "CEL_INVALID",
		},
		{
			name:     "open schema",
			contract: "when: \"event.type == 'x'\"\nrequestSchema: schemas/req.schema.yaml\n",
			extra:    map[string]string{"skills/demo/schemas/req.schema.yaml": "type: object\nproperties:\n  a:\n    type: string\n"},
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "front matter when",
			contract: "{}",
			extra:    map[string]string{"skills/demo/SKILL.md": "---\nname: demo\nwhen: \"event.type == 'x'\"\n---\n"},
			wantCode: "UNKNOWN_FIELD",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := assurancePackage(tc.contract, tc.extra)
			files["skills/demo/assurance/procedure.yaml"] = []byte(minimalProcedure)
			_, diagnostics := Check(files)
			if !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}
}

func TestCheckSkillOnlyPackageProducesNoBuildTarget(t *testing.T) {
	result, diagnostics := Check(map[string][]byte{"skills/plain/SKILL.md": []byte("---\nname: plain\n---\n")})
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if len(result.Skills) != 0 {
		t.Fatalf("Skill-only package must not be a build target: %+v", result.Skills)
	}
}
