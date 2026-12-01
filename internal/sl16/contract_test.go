package sl16

import "testing"

func codes(diagnostics []Diagnostic) map[string]bool {
	found := map[string]bool{}
	for _, diagnostic := range diagnostics {
		found[diagnostic.Code] = true
	}
	return found
}

func TestParseContractStructuralCases(t *testing.T) {
	cases := []struct {
		name    string
		source  string
		wantBad string
	}{
		{"minimal", "{}", ""},
		{"when capabilities limits", "when: \"event.type == 'test'\"\ncapabilities:\n  - cap.echo\nlimits:\n  maxActions: 3\n", ""},
		{"old goal field", "goal: old\n", "UNKNOWN_FIELD"},
		{"old tools field", "tools:\n  - call\n", "UNKNOWN_FIELD"},
		{"front alias shape", "when: event.type\ntools:\n  - call\n", "UNKNOWN_FIELD"},
		{"zero limit", "limits:\n  maxActions: 0\n", "ACTION_LIMIT_INVALID"},
		{"non string when", "when: 10\n", "CEL_INVALID"},
		{"empty when", "when: \"\"\n", "CEL_INVALID"},
		{"requestSchema", "requestSchema: schemas/create.schema.yaml\n", ""},
		{"requestSchema wrong root", "requestSchema: assurance/create.schema.yaml\n", "SCHEMA_INVALID"},
		{"contexts", "contexts:\n  subject: host-context::urn:connectionagent:ca:context:subject:v1\n", ""},
		{"contexts malformed", "contexts:\n  subject: subject\n", "CONTEXT_SCHEMA_UNDECLARED"},
		{"dependencies", "dependencies:\n  mas: urn:openamsm:mas:tool-contracts\n", ""},
		{"dependencies malformed", "dependencies:\n  mas: \"\"\n", "DEPENDENCY_REQUIREMENT_INVALID"},
		{"duplicate capability", "capabilities:\n  - cap.echo\n  - cap.echo\n", "CAPABILITY_DEFINITION_CONFLICT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diagnostics := ParseContract("skills/demo/assurance/contract.yaml", []byte(tc.source))
			found := codes(diagnostics)
			if tc.wantBad == "" {
				if len(diagnostics) != 0 {
					t.Fatalf("expected structural accept, got %+v", diagnostics)
				}
				return
			}
			if !found[tc.wantBad] {
				t.Fatalf("expected %s, got %+v", tc.wantBad, diagnostics)
			}
		})
	}
}

func TestWhenKeepsExactSourcePosition(t *testing.T) {
	source := "# comment\nwhen: \"event.type == 'x'\"\n"
	contract, diagnostics := ParseContract("skills/demo/assurance/contract.yaml", []byte(source))
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	if contract.When == nil {
		t.Fatal("when not parsed")
	}
	if contract.When.Expr != "event.type == 'x'" {
		t.Fatalf("when expression lost: %q", contract.When.Expr)
	}
	if contract.When.Ref.Line != 2 {
		t.Fatalf("when line = %d, want 2", contract.When.Ref.Line)
	}
	if contract.When.Ref.Path != "skills/demo/assurance/contract.yaml" {
		t.Fatalf("when source path = %q", contract.When.Ref.Path)
	}
}

func TestFrontMatterWhenIsRejected(t *testing.T) {
	skillMD := "---\nname: demo\ndescription: demo skill\nwhen: \"event.type == 'x'\"\n---\n# Demo\n"
	pkg, diagnostics := ParsePackage(map[string][]byte{"skills/demo/SKILL.md": []byte(skillMD)})
	if !pkg.ByName["demo"].HasSkillMD {
		t.Fatal("SKILL.md not recorded")
	}
	found := codes(diagnostics)
	if !found["UNKNOWN_FIELD"] {
		t.Fatalf("expected UNKNOWN_FIELD for Front Matter when, got %+v", diagnostics)
	}
	if diagnostics[0].Path != "skills/demo/SKILL.md" {
		t.Fatalf("diagnostic path = %q", diagnostics[0].Path)
	}
}

func TestSkillWithoutAssuranceIsValidAndNotABuildTarget(t *testing.T) {
	pkg, diagnostics := ParsePackage(map[string][]byte{"skills/plain/SKILL.md": []byte("---\nname: plain\n---\n")})
	if len(diagnostics) != 0 {
		t.Fatalf("Skill-only package must be structurally valid: %+v", diagnostics)
	}
	if pkg.ByName["plain"].HasAssurance {
		t.Fatal("Skill-only package must not claim assurance")
	}
	if pkg.ByName["plain"].Contract != nil {
		t.Fatal("Skill-only package must not have a Contract")
	}
}

func TestAssurancePackageParsesContract(t *testing.T) {
	files := map[string][]byte{
		"skills/demo/assurance/contract.yaml": []byte("when: \"event.type == 'nsmf.create-sm-context'\"\nrequestSchema: schemas/req.schema.yaml\ncapabilities:\n  - mas.sc.context.create\n"),
		"skills/demo/SKILL.md":                []byte("---\nname: demo\n---\n"),
	}
	pkg, diagnostics := ParsePackage(files)
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
	skill := pkg.ByName["demo"]
	if !skill.HasAssurance || skill.Contract == nil || skill.Contract.When == nil {
		t.Fatalf("assurance contract not parsed: %+v", skill)
	}
	if skill.Contract.RequestSchema == nil || skill.Contract.RequestSchema.Path != "schemas/req.schema.yaml" {
		t.Fatal("requestSchema not parsed")
	}
	if len(skill.Contract.Capabilities) != 1 {
		t.Fatal("capabilities not parsed")
	}
	if skill.Contract.Capabilities[0].Ref.Line != 4 {
		t.Fatalf("capability line = %d, want 4", skill.Contract.Capabilities[0].Ref.Line)
	}
}
