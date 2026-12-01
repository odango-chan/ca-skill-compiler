package sl16

// Input-typed when: lower a validated local G.4 Request Schema into a real
// protobuf type environment, compile the CEL expression against it, and apply
// path-sensitive has()/short-circuit guard analysis.
//
// The lowering is closed and fail-closed: every G.4 type must map to exactly one
// protobuf type, local $ref nodes are expanded from the already validated
// Schema closure (never guessed from a file system), and a missing, unsupported
// or ambiguous type is rejected instead of being degraded to string.
//
// Presence model:
//   - optional scalar / object: proto2 field presence, so has() is a real
//     presence test and missing stays distinguishable from the zero value.
//   - optional array: a wrapper message that carries the repeated items, because
//     a bare repeated field cannot distinguish Missing from an empty array.
//   - required array: a plain repeated field; the Host request validator owns
//     "required" presence.
//   - nullable [T, "null"]: a proto2 wrapper message whose oneof distinguishes
//     Explicit Null from a concrete Value, with Missing being the absence of the
//     wrapper (EC02 §3.5). Nullable array items use one wrapper element per item.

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

// schemaIndex is the already validated local G.4 closure. The type builder only
// resolves references that the Schema validator admitted, so Build and Check
// can never disagree about which local reference is legal.
type schemaIndex struct {
	skillName string
	byID      map[string]*LocalSchema
	byPath    map[string]*LocalSchema
}

func newSchemaIndex(closure *RequestSchemaClosure) *schemaIndex {
	index := &schemaIndex{byID: map[string]*LocalSchema{}, byPath: map[string]*LocalSchema{}}
	if closure == nil {
		return index
	}
	index.skillName = closure.SkillName
	add := func(schema *LocalSchema) {
		if schema == nil {
			return
		}
		index.byPath[schema.Path] = schema
		if schema.ID != "" {
			index.byID[schema.ID] = schema
		}
	}
	add(closure.Root)
	for _, resource := range closure.Resources {
		add(resource)
	}
	return index
}

func (s *schemaIndex) resolve(fromPath, reference string) *LocalSchema {
	if strings.HasPrefix(reference, "#") {
		if reference == "#" {
			return s.byPath[fromPath]
		}
		return nil
	}
	if schema, ok := s.byID[reference]; ok {
		return schema
	}
	candidates, err := referenceCandidates(fromPath, "skills/"+s.skillName, reference)
	if err != nil {
		return nil
	}
	for _, candidate := range candidates {
		if schema, ok := s.byPath[candidate]; ok {
			return schema
		}
	}
	return nil
}

type inputTypeBuilder struct {
	skillName string
	schemas   *schemaIndex
	messages  []*descriptorpb.DescriptorProto
	fields    map[string]fieldInfo // key: input.<path>
	nextName  int
	active    map[*yaml.Node]bool
}

func (b *inputTypeBuilder) messageName() string {
	b.nextName++
	return "Input_" + fmt.Sprintf("%d", b.nextName)
}

// buildInputType lowers the validated local G.4 closure into one proto2 file.
func buildInputType(closure *RequestSchemaClosure, skillName string) (*descriptorpb.FileDescriptorProto, string, map[string]fieldInfo, []Diagnostic) {
	diagnostics := []Diagnostic{}
	builder := &inputTypeBuilder{
		skillName: skillName, schemas: newSchemaIndex(closure),
		fields: map[string]fieldInfo{}, active: map[*yaml.Node]bool{},
	}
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

// resolveSchemaRef follows local $ref chains inside the validated closure. It
// rejects siblings beside $ref, unresolved targets, unsupported fragments and
// reference cycles so an admitted Schema can never silently lower to a wrong
// protobuf type.
func (b *inputTypeBuilder) resolveSchemaRef(node *yaml.Node, sourcePath, context string, diagnostics *[]Diagnostic) (*yaml.Node, string, bool) {
	seen := map[*yaml.Node]bool{}
	for {
		node = unalias(node)
		if node == nil || node.Kind != yaml.MappingNode {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Message: "G.4 Schema node must be an object: " + context,
			})
			return nil, "", false
		}
		refNode := child(node, "$ref")
		if refNode == nil {
			return node, sourcePath, true
		}
		reference, ok := scalarString(refNode)
		if !ok {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Message: "$ref must be a non-empty string: " + context,
			})
			return nil, "", false
		}
		if hasRefSiblings(node) {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Message: "referenced G.4 Schema node must not carry assertion keywords beside $ref: " + context,
			})
			return nil, "", false
		}
		target := b.schemas.resolve(sourcePath, reference)
		if target == nil {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Message: "local G.4 reference does not resolve inside the validated Schema closure: " + reference,
			})
			return nil, "", false
		}
		if seen[target.Raw] || target.Raw == node {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Message: "local G.4 reference cycle cannot be lowered: " + reference,
			})
			return nil, "", false
		}
		seen[node] = true
		node, sourcePath = target.Raw, target.Path
	}
}

func hasRefSiblings(node *yaml.Node) bool {
	for _, entry := range mappingEntries(node) {
		key := entry[0]
		if key == nil {
			return true
		}
		if key.Value == "$ref" {
			continue
		}
		if !g4Annotations[key.Value] {
			return true
		}
	}
	return false
}

func (b *inputTypeBuilder) addObject(node *yaml.Node, sourcePath, messageName, pathPrefix string, diagnostics *[]Diagnostic) {
	node, sourcePath, ok := b.resolveSchemaRef(node, sourcePath, pathPrefix, diagnostics)
	if !ok {
		return
	}
	if b.active[node] {
		*diagnostics = append(*diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
			Message: "local G.4 reference cycle cannot be lowered at " + pathPrefix,
		})
		return
	}
	b.active[node] = true
	defer delete(b.active, node)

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
		path := pathPrefix + "." + property
		propertySchema, propertySource, ok := b.resolveSchemaRef(schemaNode, sourcePath, path, diagnostics)
		if !ok {
			continue
		}
		typeNode := child(propertySchema, "type")
		names, namesOK := g4TypeNames(typeNode)
		if !namesOK {
			// A properties-only node is deterministically an object under JSON
			// Schema semantics; a node with neither type nor properties has no
			// honest protobuf mapping and must fail closed. An explicit but
			// invalid type never falls back to an inferred type.
			switch {
			case typeNode != nil:
				*diagnostics = append(*diagnostics, Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: propertySource,
					Line: typeNode.Line, Column: typeNode.Column,
					Message: "G.4 property type is missing, unsupported or not exactly [T, \"null\"]: " + path,
				})
				continue
			case child(propertySchema, "properties") != nil:
				names = []string{"object"}
			default:
				*diagnostics = append(*diagnostics, Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: propertySource,
					Line: schemaNode.Line, Column: schemaNode.Column,
					Message: "G.4 property has no lowerable type (missing or unsupported type): " + path,
				})
				continue
			}
		}
		nullable := len(names) == 2
		typeName := names[0]
		if typeName == "null" {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: propertySource,
				Line: schemaNode.Line, Column: schemaNode.Column,
				Message: "G.4 property type null is not a concrete property type: " + path,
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
		optional := !required[property]
		b.fields[path] = fieldInfo{optional: optional, nullable: nullable, kind: typeName}

		if nullable {
			wrapperName := b.messageName()
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			field.TypeName = proto.String("." + sl16Package + "." + wrapperName)
			message.Field = append(message.Field, field)
			b.addNullableWrapper(wrapperName, path, propertySource, propertySchema, typeName, diagnostics)
			continue
		}
		switch typeName {
		case "object":
			nested := b.messageName()
			b.addObject(propertySchema, propertySource, nested, path, diagnostics)
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			field.TypeName = proto.String("." + sl16Package + "." + nested)
		case "array":
			if !b.addArrayField(field, optional, path, propertySchema, propertySource, diagnostics) {
				continue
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
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: propertySource,
				Line: schemaNode.Line, Column: schemaNode.Column,
				Message: "unsupported G.4 property type: " + typeName,
			})
			continue
		}
		message.Field = append(message.Field, field)
	}
}

// addArrayField emits the array field. A required array is a bare repeated
// field. An optional array is wrapped in a message so Missing, empty and
// non-empty stay distinguishable. A nullable array keeps the three-state
// wrapper, whose value branch carries the repeated items.
func (b *inputTypeBuilder) addArrayField(field *descriptorpb.FieldDescriptorProto, optional bool, path string, schemaNode *yaml.Node, sourcePath string, diagnostics *[]Diagnostic) bool {
	items, itemsSource, ok := b.arrayItems(schemaNode, sourcePath, path, diagnostics)
	if !ok {
		return false
	}
	switch {
	case !optional:
		field.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
		return b.setElementType(field, items, itemsSource, path, diagnostics)
	default:
		wrapperName := b.messageName()
		field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		field.TypeName = proto.String("." + sl16Package + "." + wrapperName)
		b.addArrayValueMessage(wrapperName, path, items, itemsSource, diagnostics)
		return true
	}
}

func (b *inputTypeBuilder) arrayItems(schemaNode *yaml.Node, sourcePath, path string, diagnostics *[]Diagnostic) (*yaml.Node, string, bool) {
	items := child(schemaNode, "items")
	if items == nil {
		*diagnostics = append(*diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
			Line: schemaNode.Line, Column: schemaNode.Column,
			Message: "G.4 array property must declare a single items Schema: " + path,
		})
		return nil, "", false
	}
	if items.Kind == yaml.SequenceNode {
		*diagnostics = append(*diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
			Line: items.Line, Column: items.Column,
			Message: "G.4 items must be a single Schema, not a tuple: " + path,
		})
		return nil, "", false
	}
	return b.resolveSchemaRef(items, sourcePath, path+"[]", diagnostics)
}

// addArrayValueMessage emits a message whose single repeated field holds the
// array items. It is the value branch of a nullable array and the presence
// wrapper of an optional non-nullable array.
func (b *inputTypeBuilder) addArrayValueMessage(messageName, path string, items *yaml.Node, itemsSource string, diagnostics *[]Diagnostic) {
	message := &descriptorpb.DescriptorProto{Name: proto.String(messageName)}
	b.messages = append(b.messages, message)
	field := &descriptorpb.FieldDescriptorProto{
		Name:     proto.String("items"),
		Number:   proto.Int32(1),
		JsonName: proto.String("items"),
	}
	if !b.setElementType(field, items, itemsSource, path, diagnostics) {
		return
	}
	message.Field = append(message.Field, field)
}

// setElementType maps one array item Schema to a repeated protobuf element.
// Nullable items get one wrapper message per element; nested arrays get a list
// message because protobuf has no repeated repeated field.
func (b *inputTypeBuilder) setElementType(field *descriptorpb.FieldDescriptorProto, items *yaml.Node, sourcePath, path string, diagnostics *[]Diagnostic) bool {
	typeNode := child(items, "type")
	names, namesOK := g4TypeNames(typeNode)
	if !namesOK {
		switch {
		case typeNode != nil:
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Line: typeNode.Line, Column: typeNode.Column,
				Message: "G.4 array item type is missing, unsupported or not exactly [T, \"null\"]: " + path,
			})
			return false
		case child(items, "properties") != nil:
			names = []string{"object"}
		default:
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
				Line: items.Line, Column: items.Column,
				Message: "G.4 array items have no lowerable type (missing or unsupported type): " + path,
			})
			return false
		}
	}
	nullable := len(names) == 2
	typeName := names[0]
	if typeName == "null" {
		*diagnostics = append(*diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
			Line: items.Line, Column: items.Column,
			Message: "G.4 array item type null is not a concrete item type: " + path,
		})
		return false
	}
	field.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
	if nullable {
		wrapperName := b.messageName()
		field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		field.TypeName = proto.String("." + sl16Package + "." + wrapperName)
		b.addNullableWrapper(wrapperName, path+"[]", sourcePath, items, typeName, diagnostics)
		return true
	}
	switch typeName {
	case "object":
		nested := b.messageName()
		b.addObject(items, sourcePath, nested, path+"[]", diagnostics)
		field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		field.TypeName = proto.String("." + sl16Package + "." + nested)
	case "array":
		inner, innerSource, ok := b.arrayItems(items, sourcePath, path+"[]", diagnostics)
		if !ok {
			return false
		}
		nested := b.messageName()
		b.addArrayValueMessage(nested, path+"[]", inner, innerSource, diagnostics)
		field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		field.TypeName = proto.String("." + sl16Package + "." + nested)
	case "string", "integer", "number", "boolean":
		field.Type = protoScalarType(typeName)
	default:
		*diagnostics = append(*diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: sourcePath,
			Line: items.Line, Column: items.Column,
			Message: "unsupported G.4 array item type: " + typeName,
		})
		return false
	}
	return true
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
		valueName := b.messageName()
		valueField.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		valueField.TypeName = proto.String("." + sl16Package + "." + valueName)
		wrapper.Field = append(wrapper.Field, valueField)
		b.messages = append(b.messages, wrapper)
		b.addObject(schemaNode, sourcePath, valueName, path, diagnostics)
	case "array":
		items, itemsSource, ok := b.arrayItems(schemaNode, sourcePath, path, diagnostics)
		if !ok {
			return
		}
		valueName := b.messageName()
		valueField.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		valueField.TypeName = proto.String("." + sl16Package + "." + valueName)
		wrapper.Field = append(wrapper.Field, valueField)
		b.messages = append(b.messages, wrapper)
		b.addArrayValueMessage(valueName, path, items, itemsSource, diagnostics)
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
	inputFile, inputTypeName, fields, typeDiagnostics := buildInputType(closure, skillName)
	if len(typeDiagnostics) > 0 {
		return nil, typeDiagnostics
	}
	return compileInputWhenProgram(expression, source, inputFile, inputTypeName, fields)
}

// compileInputWhenProgram is the dialect-neutral tail shared by the local G.4
// lowering and the external OpenAPI 3.0 lowering: guard rewriting, CEL type
// check and deterministic program emission.
func compileInputWhenProgram(expression string, source Ref, inputFile *descriptorpb.FileDescriptorProto, inputTypeName string, fields map[string]fieldInfo) (*WhenProgram, []Diagnostic) {
	diagnostic := func(message string) []Diagnostic {
		return []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID",
			Path: source.Path, Line: source.Line, Column: source.Column, Message: message,
		}}
	}
	if expression == "" {
		return nil, diagnostic("when must be a non-empty CEL expression")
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
	program, diagnostics := emitWhenProgram(expression, source, checked, []*descriptorpb.FileDescriptorProto{eventDescriptor, inputFile})
	if program != nil {
		program.InputReferenced = true
	}
	return program, diagnostics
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
