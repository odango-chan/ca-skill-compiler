package sl16

// Check is the CA-SL 1.6.0 static entry point: one parse, then structural,
// Schema and CEL passes over the same AST. Build will consume the same
// CheckResult, so Check and Build can never diverge.
//
// Capability linking and procedure graph checks are later passes and are not
// claimed here.

import (
	"sort"
	"strings"
)

// CheckedSkill is one fully checked Assurance Skill.
type CheckedSkill struct {
	Name                  string
	Files                 map[string][]byte
	Contract              *Contract
	Procedure             *Procedure
	Predicates            *PredicateSet
	RequestSchema         *RequestSchemaClosure
	ExternalRequestSchema *ExternalSchemaBinding
	When                  *WhenProgram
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
		}
		result.Skills = append(result.Skills, checked)
		checkProcedure(skill, &diagnostics)
		closureDiagnostics := []Diagnostic{}
		if skill.Contract.RequestSchema != nil {
			entryPath := "skills/" + skill.Name + "/" + skill.Contract.RequestSchema.Path
			external, isExternal, externalDiagnostics := ParseExternalRequestSchema(entryPath, skill.Files[entryPath])
			if isExternal {
				diagnostics = append(diagnostics, externalDiagnostics...)
				closureDiagnostics = externalDiagnostics
				if external != nil {
					declared := false
					for _, dependency := range skill.Contract.Dependencies {
						if dependency.Alias == external.Alias {
							declared = true
							break
						}
					}
					if !declared {
						diagnostics = append(diagnostics, diag("SCHEMA_MISSING", external.Ref.Path, external.Ref.Node,
							"requestSchema external reference alias is not declared by the Contract: "+external.Alias))
						closureDiagnostics = append(closureDiagnostics, Diagnostic{Code: "SCHEMA_MISSING", Path: external.Ref.Path})
					}
					checked.RequestSchema = &RequestSchemaClosure{
						SkillName: skill.Name, SourceRef: skill.Contract.RequestSchema.Path,
						Dialect: "openapi-3.0", External: external,
					}
				}
			} else {
				closure, schemaDiagnostics := ValidateLocalRequestSchema(skill.Name, skill.Contract.RequestSchema.Path, files)
				diagnostics = append(diagnostics, schemaDiagnostics...)
				closureDiagnostics = schemaDiagnostics
				checked.RequestSchema = closure
			}
		}
		if skill.Contract.When == nil {
			continue
		}
		source := skill.Contract.When.Ref
		if checked.RequestSchema != nil && checked.RequestSchema.Dialect == "openapi-3.0" {
			program, whenDiagnostics := CompileEventOnlyWhen(skill.Contract.When.Expr, source)
			if program != nil {
				checked.When = program
				continue
			}
			diagnostics = append(diagnostics, replaceExternalWhenInputDiagnostics(whenDiagnostics)...)
			continue
		}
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

// replaceExternalWhenInputDiagnostics turns the generic "undeclared input"
// CEL error into the precise 1.6.0 boundary: an external OAS3 requestSchema has
// no G.4-derived CEL input descriptor yet. Event-only when keeps working; a when
// that reads input fails closed instead of being typed approximately.
func replaceExternalWhenInputDiagnostics(diagnostics []Diagnostic) []Diagnostic {
	for _, diagnostic := range diagnostics {
		if !strings.Contains(diagnostic.Message, "input") {
			continue
		}
		return []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID",
			Path: diagnostic.Path, Line: diagnostic.Line, Column: diagnostic.Column,
			Message: "external OpenAPI 3.0 requestSchema input typing is not implemented; use an event-only when or a local G.4 requestSchema (AC-013-06 PARTIAL)",
		}}
	}
	return diagnostics
}
