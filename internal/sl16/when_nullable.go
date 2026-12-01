package sl16

// Nullable [T, "null"] lowering.
//
// EC02 §3.5 freezes the three-state model (Missing / Explicit Null / Value) and
// requires a per-field wrapper message whose oneof carries `value` and
// `is_null`. The physical encoding follows the AC-013-01 validated algorithm: a
// proto2 wrapper message with oneof `state { T value = 1; bool is_null = 2; }`,
// so all three states stay distinguishable on the wire.
//
// Authors never see the wrapper. They write has(input.x), input.x == null,
// input.x != null and read the concrete value only after a non-null proof. This
// file rewrites those author expressions into wire expressions before cel-go
// performs the static type check, and it is the only place that decides which
// facts a left-to-right branch proves.

import (
	"fmt"
	"strconv"
	"strings"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/ast"
)

// guardFacts records the presence and non-null facts proven on an author path
// along the current left-to-right short-circuit branch. Facts are only ever
// derived from branches that can be true, so a false branch never grants a
// read that a runtime could turn into a Missing-as-value read.
type guardFacts struct {
	present map[string]bool
	nonNull map[string]bool
}

func newGuardFacts() guardFacts {
	return guardFacts{present: map[string]bool{}, nonNull: map[string]bool{}}
}

func (f guardFacts) clone() guardFacts {
	cloned := newGuardFacts()
	for key, value := range f.present {
		cloned.present[key] = value
	}
	for key, value := range f.nonNull {
		cloned.nonNull[key] = value
	}
	return cloned
}

func (f guardFacts) markPresent(path string) {
	for _, prefix := range authorPrefixes(path) {
		f.present[prefix] = true
	}
}

// markValue records that the path is both present and non-null.
func (f guardFacts) markValue(path string) {
	f.markPresent(path)
	f.nonNull[path] = true
}

// lowerWhenExpression parses the author expression and rewrites it into the wire
// expression compiled against the generated descriptors. It also enforces the
// presence and non-null guards.
func lowerWhenExpression(expression string, fields map[string]fieldInfo) (string, ast.Expr, string) {
	env, err := cel.NewEnv()
	if err != nil {
		return "", nil, "CEL environment could not be created: " + err.Error()
	}
	parsed, issues := env.Parse(expression)
	if issues != nil && issues.Err() != nil {
		return "", nil, "when is not statically valid: " + issues.Err().Error()
	}
	author := parsed.NativeRep().Expr()
	lowered, problem := lowerExpression(author, fields, newGuardFacts())
	return lowered, author, problem
}

func lowerExpression(expression ast.Expr, fields map[string]fieldInfo, facts guardFacts) (string, string) {
	if expression == nil {
		return "", "CEL expression is empty"
	}
	switch expression.Kind() {
	case ast.LiteralKind:
		return literalExpressionText(expression)
	case ast.IdentKind:
		return expression.AsIdent(), ""
	case ast.SelectKind:
		selectExpression := expression.AsSelect()
		path, ok := selectPath(expression)
		if !ok {
			return "", "CEL dynamic member access is not allowed"
		}
		if selectExpression.IsTestOnly() {
			return presenceExpression(path, fields)
		}
		if !strings.HasPrefix(path, "input.") {
			// event.type and other non-input access lower to themselves.
			return path, ""
		}
		return valueExpression(path, fields, facts)
	case ast.CallKind:
		return lowerCall(expression.AsCall(), fields, facts)
	}
	return "", "CEL construct is outside the CA-SL 1.6.0 when profile"
}

func lowerCall(call ast.CallExpr, fields map[string]fieldInfo, facts guardFacts) (string, string) {
	arguments := call.Args()
	switch call.FunctionName() {
	case "_&&_", "_||_":
		if len(arguments) != 2 {
			return "", "logical operator must have exactly two operands"
		}
		left, problem := lowerExpression(arguments[0], fields, facts)
		if problem != "" {
			return "", problem
		}
		branch := facts.clone()
		truth := call.FunctionName() == "_&&_"
		collectBranchFacts(arguments[0], truth, fields, branch)
		right, problem := lowerExpression(arguments[1], fields, branch)
		if problem != "" {
			return "", problem
		}
		symbol := "&&"
		if call.FunctionName() == "_||_" {
			symbol = "||"
		}
		return "(" + left + " " + symbol + " " + right + ")", ""
	case "!_":
		if len(arguments) != 1 {
			return "", "logical negation must have exactly one operand"
		}
		inner, problem := lowerExpression(arguments[0], fields, facts)
		if problem != "" {
			return "", problem
		}
		return "!(" + inner + ")", ""
	case "_==_", "_!=_", "_<_", "_<=_", "_>_", "_>=_":
		return lowerComparison(call.FunctionName(), arguments, fields, facts)
	case "has":
		if len(arguments) != 1 {
			return "", "has() must have exactly one operand"
		}
		path, ok := selectPath(arguments[0])
		if !ok {
			return "", "has() must test a field of the request input"
		}
		return presenceExpression(path, fields)
	case "size":
		if len(arguments) != 1 {
			return "", "size() must have exactly one operand"
		}
		inner, problem := lowerExpression(arguments[0], fields, facts)
		if problem != "" {
			return "", problem
		}
		return "size(" + inner + ")", ""
	}
	return "", fmt.Sprintf("CEL function %q is not allowed in CA-SL 1.6.0 when", call.FunctionName())
}

func lowerComparison(function string, arguments []ast.Expr, fields map[string]fieldInfo, facts guardFacts) (string, string) {
	if len(arguments) != 2 {
		return "", "comparison must have exactly two operands"
	}
	left, right := arguments[0], arguments[1]
	if isNullLiteral(right) {
		if function != "_==_" && function != "_!=_" {
			return "", "null may only be compared with == or !="
		}
		path, ok := selectPath(left)
		if !ok {
			return "", "null comparison requires a request input field"
		}
		return nullComparison(function, path, fields, facts)
	}
	if isNullLiteral(left) {
		return "", "null may only appear on the right-hand side of a comparison"
	}
	leftText, problem := lowerExpression(left, fields, facts)
	if problem != "" {
		return "", problem
	}
	rightText, problem := lowerExpression(right, fields, facts)
	if problem != "" {
		return "", problem
	}
	return "(" + leftText + " " + comparisonSymbol(function) + " " + rightText + ")", ""
}

func comparisonSymbol(function string) string {
	switch function {
	case "_==_":
		return "=="
	case "_!=_":
		return "!="
	case "_<_":
		return "<"
	case "_<=_":
		return "<="
	case "_>_":
		return ">"
	}
	return ">="
}

// nullComparison lowers `x == null` / `x != null`. The explicit-null branch is a
// oneof branch on the wrapper, so equality is a has() test of that branch and
// inequality is a has() test of the concrete value branch: a wrapper that
// carries neither branch satisfies neither, which stays fail-closed.
func nullComparison(function, path string, fields map[string]fieldInfo, facts guardFacts) (string, string) {
	segments, ok := inputSegments(path)
	if !ok {
		return "", "null comparison requires a request input field"
	}
	if problem := validateInputPath(segments, fields); problem != "" {
		return "", problem
	}
	info := fields["input."+strings.Join(segments, ".")]
	if !info.nullable {
		return "", "null comparison requires a nullable field: " + "input." + strings.Join(segments, ".")
	}
	if problem := requireValueGuards(segments, fields, facts, true); problem != "" {
		return "", problem
	}
	wrapper, problem := wirePrefix(segments[:len(segments)-1], fields)
	if problem != "" {
		return "", problem
	}
	last := segments[len(segments)-1]
	if wrapper != "" {
		last = wrapper + "." + last
	}
	if function == "_==_" {
		return "has(" + last + ".is_null)", ""
	}
	return "has(" + last + ".value)", ""
}

func presenceExpression(path string, fields map[string]fieldInfo) (string, string) {
	segments, ok := inputSegments(path)
	if !ok {
		return "", "has() must test a field of the request input"
	}
	if problem := validateInputPath(segments, fields); problem != "" {
		return "", problem
	}
	wrapper, problem := wirePrefix(segments[:len(segments)-1], fields)
	if problem != "" {
		return "", problem
	}
	if wrapper == "" {
		return "has(input." + segments[len(segments)-1] + ")", ""
	}
	return "has(" + wrapper + "." + segments[len(segments)-1] + ")", ""
}

func valueExpression(path string, fields map[string]fieldInfo, facts guardFacts) (string, string) {
	segments, ok := inputSegments(path)
	if !ok {
		return "", "unsupported field access: " + path
	}
	if problem := validateInputPath(segments, fields); problem != "" {
		return "", problem
	}
	if problem := requireValueGuards(segments, fields, facts, false); problem != "" {
		return "", problem
	}
	expression, problem := wirePrefix(segments, fields)
	if problem != "" {
		return "", problem
	}
	// An optional array is a presence wrapper and a nullable array's value
	// branch is a message that carries the repeated items, so the concrete
	// array is one level deeper in both cases.
	if info, tracked := fields["input."+strings.Join(segments, ".")]; tracked && info.kind == "array" && (info.nullable || info.optional) {
		expression += ".items"
	}
	return expression, ""
}

// wirePrefix builds the concrete wire access path, appending `.value` at every
// nullable segment.
func wirePrefix(segments []string, fields map[string]fieldInfo) (string, string) {
	expression := "input"
	for index, segment := range segments {
		expression += "." + segment
		prefix := "input." + strings.Join(segments[:index+1], ".")
		if info, tracked := fields[prefix]; tracked && info.nullable {
			expression += ".value"
		}
	}
	return expression, ""
}

// requireValueGuards enforces EC02 §3.6: every optional ancestor must be proven
// present and every nullable ancestor proven non-null before a concrete value is
// read. skipSelf keeps the rule for the compared field itself (`x == null` needs
// no self guard, `x.value` does).
func requireValueGuards(segments []string, fields map[string]fieldInfo, facts guardFacts, skipSelf bool) string {
	for index := 1; index <= len(segments); index++ {
		if skipSelf && index == len(segments) {
			continue
		}
		prefix := "input." + strings.Join(segments[:index], ".")
		info, tracked := fields[prefix]
		if !tracked {
			continue
		}
		if info.optional && !facts.present[prefix] {
			return "optional input field must be guarded by has(...) before it is read: " + prefix
		}
		if info.nullable && !facts.nonNull[prefix] {
			return "nullable input field must be guarded by != null before its value is read: " + prefix
		}
	}
	return ""
}

func validateInputPath(segments []string, fields map[string]fieldInfo) string {
	for index := 1; index <= len(segments); index++ {
		prefix := "input." + strings.Join(segments[:index], ".")
		if _, tracked := fields[prefix]; !tracked {
			return "unknown request input field: " + prefix
		}
	}
	return ""
}

func inputSegments(path string) ([]string, bool) {
	if !strings.HasPrefix(path, "input.") {
		return nil, false
	}
	segments := strings.Split(strings.TrimPrefix(path, "input."), ".")
	for _, segment := range segments {
		if segment == "" || strings.ContainsAny(segment, "[]()") || !celIdentifier.MatchString(segment) {
			return nil, false
		}
	}
	return segments, true
}

func authorPrefixes(path string) []string {
	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return nil
	}
	prefixes := make([]string, 0, len(parts)-1)
	for index := 2; index <= len(parts); index++ {
		prefixes = append(prefixes, strings.Join(parts[:index], "."))
	}
	return prefixes
}

// collectBranchFacts records the facts a sub-expression proves when it evaluates
// to truth. Only true branches grant facts; a false branch proves nothing that a
// concrete read may rely on.
func collectBranchFacts(expression ast.Expr, truth bool, fields map[string]fieldInfo, facts guardFacts) {
	if expression == nil {
		return
	}
	switch expression.Kind() {
	case ast.SelectKind:
		if !truth || !expression.AsSelect().IsTestOnly() {
			return
		}
		if path, ok := selectPath(expression); ok {
			facts.markPresent(path)
		}
	case ast.CallKind:
		call := expression.AsCall()
		arguments := call.Args()
		switch call.FunctionName() {
		case "_&&_":
			if truth && len(arguments) == 2 {
				collectBranchFacts(arguments[0], true, fields, facts)
				collectBranchFacts(arguments[1], true, fields, facts)
			}
		case "_||_":
			if !truth && len(arguments) == 2 {
				collectBranchFacts(arguments[0], false, fields, facts)
				collectBranchFacts(arguments[1], false, fields, facts)
			}
		case "!_":
			if len(arguments) == 1 {
				collectBranchFacts(arguments[0], !truth, fields, facts)
			}
		case "has":
			if !truth || len(arguments) != 1 {
				return
			}
			if path, ok := selectPath(arguments[0]); ok {
				facts.markPresent(path)
			}
		case "_==_", "_!=_", "_<_", "_<=_", "_>_", "_>=":
			if !truth || len(arguments) != 2 {
				return
			}
			if path, ok := comparedInputPath(arguments[0], arguments[1]); ok {
				if call.FunctionName() == "_==_" && isNullLiteral(arguments[1]) {
					// x == null proves presence but explicitly not a value.
					facts.markPresent(path)
					return
				}
				facts.markValue(path)
			}
		}
	}
}

// comparedInputPath returns the input path compared against a null or concrete
// literal, in either operand order.
func comparedInputPath(left, right ast.Expr) (string, bool) {
	if path, ok := selectPath(left); ok && isLiteral(right) {
		return path, true
	}
	if path, ok := selectPath(right); ok && isLiteral(left) {
		return path, true
	}
	return "", false
}

func isLiteral(expression ast.Expr) bool {
	return expression != nil && expression.Kind() == ast.LiteralKind
}

func isNullLiteral(expression ast.Expr) bool {
	if !isLiteral(expression) {
		return false
	}
	return expression.AsLiteral().Type().TypeName() == "null_type"
}

func literalExpressionText(expression ast.Expr) (string, string) {
	literal := expression.AsLiteral()
	switch literal.Type().TypeName() {
	case "int":
		value, ok := literal.Value().(int64)
		if !ok {
			return "", "integer literal could not be lowered"
		}
		return strconv.FormatInt(value, 10), ""
	case "uint":
		value, ok := literal.Value().(uint64)
		if !ok {
			return "", "unsigned literal could not be lowered"
		}
		return strconv.FormatUint(value, 10), ""
	case "double":
		value, ok := literal.Value().(float64)
		if !ok {
			return "", "number literal could not be lowered"
		}
		return strconv.FormatFloat(value, 'g', -1, 64), ""
	case "string":
		value, ok := literal.Value().(string)
		if !ok {
			return "", "string literal could not be lowered"
		}
		return strconv.Quote(value), ""
	case "bool":
		if literal.Value() == true {
			return "true", ""
		}
		return "false", ""
	case "null_type":
		return "null", ""
	}
	return "", "literal type " + literal.Type().TypeName() + " is outside the CA-SL 1.6.0 when profile"
}
