package sl16

// Input-typed when: lower a validated local G.4 Request Schema into a real
// protobuf type environment, compile the CEL expression against it, and apply
// path-sensitive has()/short-circuit guard analysis.
//
// Current slice: object/string/integer/number/boolean/array, nested objects and
// arrays. Optional (non-required) fields use proto2 presence so has() is a real
// presence test. Nullable [T, "null"] fields are lowered to a proto2 wrapper
// message whose oneof distinguishes Explicit Null from a concrete Value, and
// Missing stays the absence of the wrapper (EC02 §3.5).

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

// sl16Package is the descriptor package shared by the generated request input
// and its nullable wrappers.
const sl16Package = "connectionagent.ca.sl.v1"

type fieldInfo struct {
	optional bool
	nullable bool
	kind     string // G.4 base type once a nullable union is unwrapped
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
	packageName := sl16Package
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
		b.fields[path] = fieldInfo{optional: !required[property], nullable: nullable, kind: typeName}
		if nullable {
			if !nullableWireType(typeName) {
				*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath, Line: schemaNode.Line, Column: schemaNode.Column, Message: "unsupported nullable G.4 property type: " + typeName})
				continue
			}
			if typeName == "object" && child(schemaNode, "properties") == nil {
				*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath, Message: "object property must declare properties"})
				continue
			}
			wrapperName := b.messageName(path)
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			field.TypeName = proto.String("." + sl16Package + "." + wrapperName)
			message.Field = append(message.Field, field)
			b.addNullableWrapper(wrapperName, path, sourcePath, schemaNode, typeName, diagnostics)
			continue
		}
		switch typeName {
		case "object":
			if child(schemaNode, "properties") == nil {
				*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath, Message: "object property must declare properties"})
				continue
			}
			nested := b.messageName(path)
			b.addObject(schemaNode, sourcePath, nested, path, diagnostics)
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			field.TypeName = proto.String("." + sl16Package + "." + nested)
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
				field.TypeName = proto.String("." + sl16Package + "." + nested)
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

func nullableWireType(name string) bool {
	switch name {
	case "object", "array", "string", "integer", "number", "boolean":
		return true
	}
	return false
}

// addNullableWrapper emits the AC-013-01 validated wrapper for one nullable
// field: a proto2 message whose oneof carries the concrete value and the
// explicit-null marker. Value is field 1, is_null is field 2.
func (b *inputTypeBuilder) addNullableWrapper(wrapperName, path, sourcePath string, schemaNode *yaml.Node, typeName string, diagnostics *[]Diagnostic) {
	wrapper := &descriptorpb.DescriptorProto{
		Name:      proto.String(wrapperName),
		OneofDecl: []*descriptorpb.OneofDescriptorProto{{Name: proto.String("state")}},
	}
	valueField := &descriptorpb.FieldDescriptorProto{
		Name:       proto.String("value"),
		Number:     proto.Int32(1),
		Label:      descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
		OneofIndex: proto.Int32(0),
		JsonName:   proto.String("value"),
	}
	switch typeName {
	case "object":
		valueName := b.messageName(path + ".value")
		valueField.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		valueField.TypeName = proto.String("." + sl16Package + "." + valueName)
		wrapper.Field = append(wrapper.Field, valueField)
		b.messages = append(b.messages, wrapper)
		b.addObject(schemaNode, sourcePath, valueName, path, diagnostics)
	case "array":
		valueName := b.messageName(path + ".value")
		valueMessage := &descriptorpb.DescriptorProto{Name: proto.String(valueName)}
		itemField := &descriptorpb.FieldDescriptorProto{
			Name:     proto.String("items"),
			Number:   proto.Int32(1),
			Label:    descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum(),
			JsonName: proto.String("items"),
		}
		items := child(schemaNode, "items")
		itemNames, itemOK := g4TypeNames(child(items, "type"))
		if !itemOK {
			itemNames = []string{"string"}
		}
		itemType := itemNames[0]
		if itemType == "object" {
			itemName := b.messageName(path + "[].value")
			itemField.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			itemField.TypeName = proto.String("." + sl16Package + "." + itemName)
			valueMessage.Field = append(valueMessage.Field, itemField)
			wrapper.Field = append(wrapper.Field, valueField)
			b.messages = append(b.messages, wrapper, valueMessage)
			b.addObject(items, sourcePath, itemName, path+"[]", diagnostics)
		} else {
			itemField.Type = protoScalarType(itemType)
			valueMessage.Field = append(valueMessage.Field, itemField)
			wrapper.Field = append(wrapper.Field, valueField)
			b.messages = append(b.messages, wrapper, valueMessage)
		}
		valueField.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		valueField.TypeName = proto.String("." + sl16Package + "." + valueName)
	default:
		valueField.Type = protoScalarType(typeName)
		wrapper.Field = append(wrapper.Field, valueField)
		b.messages = append(b.messages, wrapper)
	}
	wrapper.Field = append(wrapper.Field, &descriptorpb.FieldDescriptorProto{
		Name:       proto.String("is_null"),
		Number:     proto.Int32(2),
		Type:       descriptorpb.FieldDescriptorProto_TYPE_BOOL.Enum(),
		Label:      descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
		OneofIndex: proto.Int32(0),
		JsonName:   proto.String("is_null"),
	})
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
	lowered, authorAST, problem := lowerWhenExpression(expression, fields)
	if problem != "" {
		return nil, diagnostic(problem)
	}
	if problem := whenSubsetViolation(authorAST); problem != "" {
		return nil, diagnostic(problem)
	}
	checked, issues := env.Compile(lowered)
	if issues != nil && issues.Err() != nil {
		return nil, diagnostic("when is not statically valid: " + issues.Err().Error())
	}
	if checked.OutputType() != cel.BoolType {
		return nil, diagnostic("when must have a statically boolean result")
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
