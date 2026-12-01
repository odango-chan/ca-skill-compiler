package sl16

// Check is the CA-SL 1.6.0 static entry point: one parse, then structural,
// Schema and CEL passes over the same AST. Build will consume the same
// CheckResult, so Check and Build can never diverge.
//
// Capability linking and procedure graph checks are later passes and are not
// claimed here.

import "sort"

// CheckedSkill is one fully checked Assurance Skill.
type CheckedSkill struct {
	Name              string
	Files             map[string][]byte
	Contract          *Contract
	Procedure         *Procedure
	Predicates        *PredicateSet
	Scripts           *ScriptRegistry
	ReferencedScripts []*Script
	RequestSchema     *RequestSchemaClosure
	When              *WhenProgram
}

// CheckResult is the checked package. Skill-only packages are structurally
// valid but produce no CheckedSkill because they never enter Compiler Build.
type CheckResult struct {
	Skills []*CheckedSkill
}

// Check parses and statically checks a package. Diagnostics are deterministic.
func Check(files map[string][]byte) (*CheckResult, []Diagnostic) {
	diagnostics := []Diagnostic{}
	pkg, parseDiagnostics := ParsePackage(files)
	diagnostics = append(diagnostics, parseDiagnostics...)
	result := &CheckResult{}
	if pkg == nil {
		return result, sortedDiagnostics(diagnostics)
	}
	for _, skill := range pkg.Skills {
		if !skill.HasAssurance || skill.Contract == nil {
			continue
		}
		checked := &CheckedSkill{
			Name: skill.Name, Files: skill.Files, Contract: skill.Contract,
			Procedure: skill.Procedure, Predicates: skill.Predicates,
			Scripts: skill.Scripts,
		}
		result.Skills = append(result.Skills, checked)
		checkProcedure(skill, &diagnostics)
		diagnostics = append(diagnostics, validateScriptRegistry(skill)...)
		referencedScripts, scriptDiagnostics := validateScriptReferences(skill)
		diagnostics = append(diagnostics, scriptDiagnostics...)
		checked.ReferencedScripts = referencedScripts
		closureDiagnostics := []Diagnostic{}
		if skill.Contract.RequestSchema != nil {
			closure, schemaDiagnostics := ValidateLocalRequestSchema(skill.Name, skill.Contract.RequestSchema.Path, files)
			diagnostics = append(diagnostics, schemaDiagnostics...)
			closureDiagnostics = schemaDiagnostics
			checked.RequestSchema = closure
		}
		if skill.Contract.When == nil {
			continue
		}
		source := skill.Contract.When.Ref
		switch {
		case skill.Contract.RequestSchema == nil:
			program, whenDiagnostics := CompileEventOnlyWhen(skill.Contract.When.Expr, source)
			diagnostics = append(diagnostics, whenDiagnostics...)
			checked.When = program
		case checked.RequestSchema != nil && len(closureDiagnostics) == 0:
			program, whenDiagnostics := CompileInputWhen(skill.Contract.When.Expr, checked.RequestSchema, skill.Name, source)
			diagnostics = append(diagnostics, whenDiagnostics...)
			checked.When = program
		}
	}
	return result, sortedDiagnostics(diagnostics)
}

func sortedDiagnostics(diagnostics []Diagnostic) []Diagnostic {
	sort.SliceStable(diagnostics, func(i, j int) bool {
		left, right := diagnostics[i], diagnostics[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Line != right.Line {
			return left.Line < right.Line
		}
		if left.Column != right.Column {
			return left.Column < right.Column
		}
		return left.Code < right.Code
	})
	return diagnostics
}
