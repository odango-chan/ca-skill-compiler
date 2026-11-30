package sl16

// Input-typed when: lower a validated local G.4 Request Schema into a real
// protobuf type environment, compile the CEL expression against it, and apply
// path-sensitive has()/short-circuit guard analysis.
//
// Current slice: object/string/integer/number/boolean/array, nested objects and
// arrays. Optional (non-required) fields use proto2 presence so has() is a real
// presence test. Nullable [T, "null"] fields are represented with presence and
// are rejected on any non-has() read: explicit Null vs Missing lowering is a
// separate slice and must not be faked.

import (
	"fmt"
	"regexp"
	"strings"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/ast"
	celpb "cel.dev/expr"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"

	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

var celIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type fieldInfo struct {
	optional bool
	nullable bool
}

type inputTypeBuilder struct {
	skillName string
	messages  []*descriptorpb.DescriptorProto
	fields    map[string]fieldInfo // key: input.<path>
	nextName  int
}

func (b *inputTypeBuilder) messageName(prefix string) string {
	if prefix == "" {
		return "Input"
	}
	b.nextName++
	return "Input_" + fmt.Sprintf("%d", b.nextName)
}

// buildInputType lowers the validated local G.4 closure into one proto2 file.
func buildInputType(closure *RequestSchemaClosure, skillName string) (*descriptorpb.FileDescriptorProto, string, map[string]fieldInfo, []Diagnostic) {
	diagnostics := []Diagnostic{}
	builder := &inputTypeBuilder{skillName: skillName, fields: map[string]fieldInfo{}}
	rootName := "Input"
	builder.addObject(closure.Root.Raw, closure.Root.Path, rootName, "input", &diagnostics)
	packageName := "connectionagent.ca.sl.v1"
	file := &descriptorpb.FileDescriptorProto{
		Name:        proto.String("connectionagent/ca/sl/v1/input_" + sanitize(skillName) + ".proto"),
		Package:     proto.String(packageName),
		Syntax:      proto.String("proto2"),
		MessageType: builder.messages,
	}
	return file, packageName + "." + rootName, builder.fields, diagnostics
}

func sanitize(value string) string {
	replaced := strings.NewReplacer("-", "_", ".", "_", "/", "_").Replace(value)
	return replaced
}

func (b *inputTypeBuilder) addObject(node *yaml.Node, sourcePath, messageName, pathPrefix string, diagnostics *[]Diagnostic) {
	message := &descriptorpb.DescriptorProto{Name: proto.String(messageName)}
	b.messages = append(b.messages, message)
	properties := child(node, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode {
		return
	}
	required := map[string]bool{}
	if list := child(node, "required"); list != nil && list.Kind == yaml.SequenceNode {
		for _, item := range list.Content {
			if name, ok := scalarString(item); ok {
				required[name] = true
			}
		}
	}
	number := int32(0)
	for _, entry := range mappingEntries(properties) {
		propertyNode, schemaNode := entry[0], entry[1]
		property, ok := scalarString(propertyNode)
		if !ok || !celIdentifier.MatchString(property) {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Line: propertyNode.Line, Column: propertyNode.Column,
				Message: "G.4 property name must be a CEL field identifier",
			})
			continue
		}
		if child(schemaNode, "$ref") != nil {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Line: schemaNode.Line, Column: schemaNode.Column,
				Message: "referenced property type lowering is not implemented in this slice: " + property,
			})
			continue
		}
		number++
		field := &descriptorpb.FieldDescriptorProto{
			Name:     proto.String(property),
			Number:   proto.Int32(number),
			Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			JsonName: proto.String(property),
		}
		path := pathPrefix + "." + property
		names, namesOK := g4TypeNames(child(schemaNode, "type"))
		if !namesOK {
			names = []string{"object"}
			if child(schemaNode, "properties") == nil {
				names = []string{"string"}
			}
		}
		nullable := len(names) == 2
		typeName := names[0]
		if typeName == "null" {
			typeName = "string"
		}
		b.fields[path] = fieldInfo{optional: !required[property], nullable: nullable}
		switch typeName {
		case "object":
			if child(schemaNode, "properties") == nil {
				*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath, Message: "object property must declare properties"})
				continue
			}
			nested := b.messageName(path)
			b.addObject(schemaNode, sourcePath, nested, path, diagnostics)
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			field.TypeName = proto.String("." + "connectionagent.ca.sl.v1." + nested)
		case "array":
			field.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
			items := child(schemaNode, "items")
			itemNames, itemOK := g4TypeNames(child(items, "type"))
			if !itemOK {
				itemNames = []string{"string"}
			}
			itemType := itemNames[0]
			if itemType == "object" {
				nested := b.messageName(path + "[]")
				b.addObject(items, sourcePath, nested, path+"[]", diagnostics)
				field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
				field.TypeName = proto.String("." + "connectionagent.ca.sl.v1." + nested)
			} else {
				field.Type = protoScalarType(itemType)
			}
		case "string":
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()
		case "integer":
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_INT64.Enum()
		case "number":
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_DOUBLE.Enum()
		case "boolean":
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_BOOL.Enum()
		default:
			*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath, Message: "unsupported G.4 property type: " + typeName})
			continue
		}
		message.Field = append(message.Field, field)
	}
}

func protoScalarType(name string) *descriptorpb.FieldDescriptorProto_Type {
	value := descriptorpb.FieldDescriptorProto_TYPE_STRING
	switch name {
	case "integer":
		value = descriptorpb.FieldDescriptorProto_TYPE_INT64
	case "number":
		value = descriptorpb.FieldDescriptorProto_TYPE_DOUBLE
	case "boolean":
		value = descriptorpb.FieldDescriptorProto_TYPE_BOOL
	}
	return value.Enum()
}

// CompileInputWhen compiles and guard-checks one when expression over the
// Skill's validated local G.4 Request Schema.
func CompileInputWhen(expression string, closure *RequestSchemaClosure, skillName string, source Ref) (*WhenProgram, []Diagnostic) {
	diagnostic := func(message string) []Diagnostic {
		return []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID",
			Path: source.Path, Line: source.Line, Column: source.Column, Message: message,
		}}
	}
	if expression == "" {
		return nil, diagnostic("when must be a non-empty CEL expression")
	}
	inputFile, inputTypeName, fields, typeDiagnostics := buildInputType(closure, skillName)
	if len(typeDiagnostics) > 0 {
		return nil, typeDiagnostics
	}
	eventDescriptor := eventFileDescriptor()
	eventFile, err := protodesc.NewFile(eventDescriptor, nil)
	if err != nil {
		return nil, diagnostic("event descriptor is invalid: " + err.Error())
	}
	inputDescriptorFile, err := protodesc.NewFile(inputFile, nil)
	if err != nil {
		return nil, diagnostic("input descriptor is invalid: " + err.Error())
	}
	protoMessages := []any{dynamicpb.NewMessage(eventFile.Messages().Get(0))}
	for index := 0; index < inputDescriptorFile.Messages().Len(); index++ {
		protoMessages = append(protoMessages, dynamicpb.NewMessage(inputDescriptorFile.Messages().Get(index)))
	}
	env, err := cel.NewEnv(
		cel.Types(protoMessages...),
		cel.Variable("event", cel.ObjectType(EventMessageName)),
		cel.Variable("input", cel.ObjectType(inputTypeName)),
	)
	if err != nil {
		return nil, diagnostic("CEL environment could not be created: " + err.Error())
	}
	checked, issues := env.Compile(expression)
	if issues != nil && issues.Err() != nil {
		return nil, diagnostic("when is not statically valid: " + issues.Err().Error())
	}
	if checked.OutputType() != cel.BoolType {
		return nil, diagnostic("when must have a statically boolean result")
	}
	expressionAST := checked.NativeRep().Expr()
	if problem := whenSubsetViolation(expressionAST); problem != "" {
		return nil, diagnostic(problem)
	}
	if problem := guardViolation(expressionAST, fields); problem != "" {
		return nil, diagnostic(problem)
	}
	return emitWhenProgram(expression, source, checked, []*descriptorpb.FileDescriptorProto{eventDescriptor, inputFile})
}

func emitWhenProgram(expression string, source Ref, checked *cel.Ast, files []*descriptorpb.FileDescriptorProto) (*WhenProgram, []Diagnostic) {
	legacyChecked, err := cel.AstToCheckedExpr(checked)
	if err != nil {
		return nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID", Path: source.Path, Line: source.Line, Column: source.Column, Message: "checked expression could not be emitted: " + err.Error()}}
	}
	legacyWire, err := proto.MarshalOptions{Deterministic: true}.Marshal(legacyChecked)
	if err != nil {
		return nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID", Path: source.Path, Message: "checked expression could not be encoded: " + err.Error()}}
	}
	checkedExpr := &celpb.CheckedExpr{}
	if err := proto.Unmarshal(legacyWire, checkedExpr); err != nil {
		return nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID", Path: source.Path, Message: "checked expression could not be converted: " + err.Error()}}
	}
	payload, err := proto.MarshalOptions{Deterministic: true}.Marshal(checkedExpr)
	if err != nil {
		return nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID", Path: source.Path, Message: "checked expression encoding failed: " + err.Error()}}
	}
	wrapped := &anypb.Any{TypeUrl: CheckedExprTypeURL, Value: payload}
	wrappedWire, err := proto.MarshalOptions{Deterministic: true}.Marshal(wrapped)
	if err != nil {
		return nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID", Path: source.Path, Message: "checked expression Any encoding failed: " + err.Error()}}
	}
	descriptorSet := &descriptorpb.FileDescriptorSet{File: files}
	descriptorWire, err := proto.MarshalOptions{Deterministic: true}.Marshal(descriptorSet)
	if err != nil {
		return nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID", Path: source.Path, Message: "descriptor set encoding failed: " + err.Error()}}
	}
	return &WhenProgram{
		SourcePath: source.Path, Expression: expression,
		CheckedExpr: wrapped, DescriptorSet: descriptorSet,
		CheckedExprWire: wrappedWire, DescriptorWire: descriptorWire,
	}, nil
}

// guardViolation walks the typed AST. It establishes has() presence facts along
// left-to-right && / || short-circuit branches and rejects any non-has() read of
// an optional (or nullable) field path that is not proven present in that
// branch.
func guardViolation(expression ast.Expr, fields map[string]fieldInfo) string {
	_, _, problem := analyzeGuardBranch(expression, map[string]bool{}, fields)
	return problem
}

// analyzeGuardBranch returns the facts established when the sub-expression is
// true and when it is false. For expressions that are not pure boolean guards
// both branches keep the incoming facts.
func analyzeGuardBranch(expression ast.Expr, facts map[string]bool, fields map[string]fieldInfo) (map[string]bool, map[string]bool, string) {
	if expression != nil && expression.Kind() == ast.CallKind {
		call := expression.AsCall()
		switch call.FunctionName() {
		case "!_":
			arguments := call.Args()
			if len(arguments) == 1 {
				trueBranch, falseBranch, problem := analyzeGuardBranch(arguments[0], facts, fields)
				return falseBranch, trueBranch, problem
			}
		case "_&&_":
			arguments := call.Args()
			if len(arguments) == 2 {
				leftTrue, leftFalse, problem := analyzeGuardBranch(arguments[0], facts, fields)
				if problem != "" {
					return facts, facts, problem
				}
				rightTrue, rightFalse, problem := analyzeGuardBranch(arguments[1], leftTrue, fields)
				if problem != "" {
					return facts, facts, problem
				}
				return rightTrue, intersectFacts(leftFalse, rightFalse), ""
			}
		case "_||_":
			arguments := call.Args()
			if len(arguments) == 2 {
				leftTrue, leftFalse, problem := analyzeGuardBranch(arguments[0], facts, fields)
				if problem != "" {
					return facts, facts, problem
				}
				rightTrue, rightFalse, problem := analyzeGuardBranch(arguments[1], leftFalse, fields)
				if problem != "" {
					return facts, facts, problem
				}
				return intersectFacts(leftTrue, rightTrue), rightFalse, ""
			}
		}
	}
	if expression != nil && expression.Kind() == ast.SelectKind && expression.AsSelect().IsTestOnly() {
		path, ok := selectPath(expression)
		if ok {
			trueFacts := cloneFacts(facts)
			markPresent(trueFacts, path)
			return trueFacts, facts, ""
		}
	}
	next, problem := analyzeGuardBranchValue(expression, facts, fields)
	if problem != "" {
		return facts, facts, problem
	}
	return next, next, ""
}

func analyzeGuardBranchValue(expression ast.Expr, facts map[string]bool, fields map[string]fieldInfo) (map[string]bool, string) {
	if expression == nil {
		return facts, ""
	}
	switch expression.Kind() {
	case ast.SelectKind:
		selectExpression := expression.AsSelect()
		path, ok := selectPath(expression)
		if ok && strings.HasPrefix(path, "input.") && !selectExpression.IsTestOnly() {
			if problem := requirePresent(path, facts, fields); problem != "" {
				return facts, problem
			}
		}
		return analyzeGuardBranchValue(selectExpression.Operand(), facts, fields)
	case ast.CallKind:
		for _, argument := range expression.AsCall().Args() {
			next, problem := analyzeGuardBranchValue(argument, facts, fields)
			if problem != "" {
				return facts, problem
			}
			facts = next
		}
		return facts, ""
	default:
		for _, childExpression := range astChildren(expression) {
			next, problem := analyzeGuardBranchValue(childExpression, facts, fields)
			if problem != "" {
				return facts, problem
			}
			facts = next
		}
		return facts, ""
	}
}

func astChildren(expression ast.Expr) []ast.Expr {
	if expression == nil {
		return nil
	}
	switch expression.Kind() {
	case ast.ListKind:
		return expression.AsList().Elements()
	case ast.MapKind:
		entries := expression.AsMap().Entries()
		children := make([]ast.Expr, 0, len(entries)*2)
		for _, entry := range entries {
			mapEntry := entry.AsMapEntry()
			children = append(children, mapEntry.Key(), mapEntry.Value())
		}
		return children
	}
	return nil
}

func selectPath(expression ast.Expr) (string, bool) {
	if expression == nil {
		return "", false
	}
	switch expression.Kind() {
	case ast.IdentKind:
		return expression.AsIdent(), true
	case ast.SelectKind:
		selectExpression := expression.AsSelect()
		base, ok := selectPath(selectExpression.Operand())
		if !ok {
			return "", false
		}
		return base + "." + selectExpression.FieldName(), true
	}
	return "", false
}

func prefixes(path string) []string {
	parts := strings.Split(path, ".")
	prefixes := make([]string, 0, len(parts)-1)
	for index := 2; index <= len(parts); index++ {
		prefixes = append(prefixes, strings.Join(parts[:index], "."))
	}
	return prefixes
}

func requirePresent(path string, facts map[string]bool, fields map[string]fieldInfo) string {
	for _, prefix := range prefixes(path) {
		info, tracked := fields[prefix]
		if !tracked {
			continue
		}
		if info.nullable {
			return "nullable input field requires explicit null lowering, which is not implemented in this slice: " + prefix
		}
		if info.optional && !facts[prefix] {
			return "optional input field must be guarded by has(...) before it is read: " + prefix
		}
	}
	return ""
}

func markPresent(facts map[string]bool, path string) {
	for _, prefix := range prefixes(path) {
		facts[prefix] = true
	}
}

func cloneFacts(facts map[string]bool) map[string]bool {
	clone := make(map[string]bool, len(facts))
	for key, value := range facts {
		clone[key] = value
	}
	return clone
}

func intersectFacts(left, right map[string]bool) map[string]bool {
	merged := map[string]bool{}
	for key := range left {
		if right[key] {
			merged[key] = true
		}
	}
	return merged
}
