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

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/ast"
)

// CheckedSkill is one fully checked Assurance Skill.
type CheckedSkill struct {
	Name                  string
	Files                 map[string][]byte
	Contract              *Contract
	Procedure             *Procedure
	Predicates            *PredicateSet
	Scripts               *ScriptRegistry
	ReferencedScripts     []*Script
	RequestSchema         *RequestSchemaClosure
	ExternalRequestSchema *ExternalSchemaBinding
	When                  *WhenProgram
}

// CheckResult is the checked package. Skill-only packages are structurally
// valid but produce no CheckedSkill because they never enter Compiler Build.
type CheckResult struct {
	Skills []*CheckedSkill
}

// Check parses and statically checks a package without dependency snapshots.
// An input-typed when over an external OpenAPI 3.0 requestSchema root cannot be
// typed without the pinned dependency bytes, so this entry point reports that
// boundary instead of approximating it. Build (and the snapshot-aware
// CheckRequest entry) run the same passes with the resolved snapshots available
// and defer the external input typing to the link pass.
func Check(files map[string][]byte) (*CheckResult, []Diagnostic) {
	return check(files, false)
}

// check is the shared package pass. deferExternalWhen lets the Build pipeline
// defer the snapshot-dependent external OAS3 input typing to LinkCapabilities;
// the snapshot-less Check keeps the explicit fail-closed boundary.
func check(files map[string][]byte, deferExternalWhen bool) (*CheckResult, []Diagnostic) {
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
			if deferExternalWhen && expressionReferencesInput(skill.Contract.When.Expr) {
				// Syntax/subset validation is snapshot-independent; the typed
				// lowering runs in LinkCapabilities once the pinned snapshot is
				// available.
				diagnostics = append(diagnostics, validateDeferredWhenInput(skill.Contract.When.Expr, source)...)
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
// CEL error into the precise 1.6.0 boundary for the snapshot-less Check entry:
// typing an external OpenAPI 3.0 input needs the pinned dependency bytes, so the
// language-only pass reports the boundary instead of approximating the type.
func replaceExternalWhenInputDiagnostics(diagnostics []Diagnostic) []Diagnostic {
	for _, diagnostic := range diagnostics {
		if !strings.Contains(diagnostic.Message, "input") {
			continue
		}
		return []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID",
			Path: diagnostic.Path, Line: diagnostic.Line, Column: diagnostic.Column,
			Message: "external OpenAPI 3.0 requestSchema input typing requires the pinned dependency snapshot; run Build (Check is snapshot-less) or use an event-only when",
		}}
	}
	return diagnostics
}

// expressionReferencesInput reports whether the author expression reads or tests
// the request input. The first statically valid form is the event-only when, so
// an expression that mentions `input` at all must go through the snapshot-aware
// typing path.
func expressionReferencesInput(expression string) bool {
	env, err := cel.NewEnv()
	if err != nil {
		return strings.Contains(expression, "input")
	}
	parsed, issues := env.Parse(expression)
	if issues != nil && issues.Err() != nil {
		return strings.Contains(expression, "input")
	}
	return astReadsInput(parsed.NativeRep().Expr())
}

func astReadsInput(expression ast.Expr) bool {
	if expression == nil {
		return false
	}
	switch expression.Kind() {
	case ast.IdentKind:
		return expression.AsIdent() == "input"
	case ast.SelectKind:
		return astReadsInput(expression.AsSelect().Operand())
	case ast.CallKind:
		for _, argument := range expression.AsCall().Args() {
			if astReadsInput(argument) {
				return true
			}
		}
		return false
	case ast.ListKind:
		for _, element := range expression.AsList().Elements() {
			if astReadsInput(element) {
				return true
			}
		}
		return false
	case ast.MapKind:
		for _, entry := range expression.AsMap().Entries() {
			mapEntry := entry.AsMapEntry()
			if astReadsInput(mapEntry.Key()) || astReadsInput(mapEntry.Value()) {
				return true
			}
		}
		return false
	case ast.ComprehensionKind:
		comprehension := expression.AsComprehension()
		return astReadsInput(comprehension.IterRange()) || astReadsInput(comprehension.AccuInit()) ||
			astReadsInput(comprehension.LoopCondition()) || astReadsInput(comprehension.LoopStep()) ||
			astReadsInput(comprehension.Result())
	}
	return false
}

// validateDeferredWhenInput runs the snapshot-independent part of the external
// input-when check: CEL syntax and the CA-SL 1.6.0 expression subset. Field
// presence and types are checked later against the pinned OAS 3.0 closure.
func validateDeferredWhenInput(expression string, source Ref) []Diagnostic {
	diagnostic := func(message string) []Diagnostic {
		return []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID",
			Path: source.Path, Line: source.Line, Column: source.Column, Message: message,
		}}
	}
	if expression == "" {
		return diagnostic("when must be a non-empty CEL expression")
	}
	env, err := cel.NewEnv()
	if err != nil {
		return diagnostic("CEL environment could not be created: " + err.Error())
	}
	parsed, issues := env.Parse(expression)
	if issues != nil && issues.Err() != nil {
		return diagnostic("when is not statically valid: " + issues.Err().Error())
	}
	if problem := whenSubsetViolation(parsed.NativeRep().Expr()); problem != "" {
		return diagnostic(problem)
	}
	return nil
}
