package sl16

// CA-SL 1.6.0 / SR-013 AC-013-07 07d: CEL input typing for an external OpenAPI
// 3.0 requestSchema root.
//
// The Compiler never projects the pinned OAS 3.0 document into a local G.4
// Schema. Instead it analyses the already validated OAS 3.0 Schema Object
// closure and produces the same dialect-neutral artifacts the G.4 lowering
// produces: one proto2 input descriptor plus a `map[string]fieldInfo` presence
// model. Everything downstream (has()/null guard rewriting, three-state nullable
// wrappers, optional-array presence wrappers, the CEL type check) is shared with
// the G.4 path, so the author-visible semantics of CA-SL 1.6.0 cannot diverge
// between the two dialects.
//
// 07d rules implemented here:
//   - `anyOf` / `oneOf`: a field is exposed only when every branch declares it
//     with the same lowerable type. A field is unconditional only when every
//     branch requires it; otherwise it is optional and needs a has() guard.
//   - `allOf`: intersection by combination (properties union, required union,
//     nullable intersection), accumulated transitively.
//   - fields declared in only some branches are not exposed; a field whose type
//     differs between branches is an ambiguity and fails closed.
//   - `nullable: true` keeps the EC02 three-state model (Missing / Explicit Null
//     / Value) through the same oneof wrapper used by G.4.
//   - Null and Missing stay separate: only `has()` proves presence and only
//     `!= null` proves a readable value.
//
// OAS 3.0 omitted `additionalProperties` stays open at the document level; CEL
// simply cannot read an undeclared field, so openness is a Host validation
// concern and never turns into a G.4 closed-object rewrite here.

import (
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// oas3InputType is the dialect-neutral type tree derived from one OAS 3.0
// Schema Object. It exists only in memory for CEL typing; it is never emitted,
// serialized or compared with the pinned source bytes.
type oas3InputType struct {
	kind       string // object / array / string / integer / number / boolean
	nullable   bool
	properties []oas3InputProperty
	items      *oas3InputType
}

type oas3InputProperty struct {
	name     string
	required bool
	typ      *oas3InputType
}

type oas3TypeMode int

const (
	oas3MergeAnd oas3TypeMode = iota // allOf: AND of constraints
	oas3MergeOr                      // anyOf/oneOf: OR of alternatives
)

type oas3InputTypeBuilder struct {
	index       *snapshotSchemaIndex
	diagnostics []Diagnostic
	active      map[*yaml.Node]string
}

// buildOAS3InputType lowers the validated external OAS3 requestSchema root into
// one proto2 input descriptor and the shared presence model.
func buildOAS3InputType(index *snapshotSchemaIndex, root *yaml.Node, rootPath, skillName string) (*descriptorpb.FileDescriptorProto, string, map[string]fieldInfo, []Diagnostic) {
	builder := &oas3InputTypeBuilder{index: index, active: map[*yaml.Node]string{}}
	rootType, ok := builder.build(root, rootPath, "input")
	if !ok {
		return nil, "", nil, builder.diagnostics
	}
	if rootType.kind != "object" {
		builder.addDiagnostic(rootPath, root, "external OAS3 requestSchema root must be an object to type CEL input")
		return nil, "", nil, builder.diagnostics
	}
	if rootType.nullable {
		builder.addDiagnostic(rootPath, root, "external OAS3 requestSchema root must not be nullable")
		return nil, "", nil, builder.diagnostics
	}
	emitter := &oas3InputEmitter{fields: map[string]fieldInfo{}}
	emitter.addObject(rootType, "Input", "input")
	if len(builder.diagnostics) > 0 {
		return nil, "", nil, builder.diagnostics
	}
	packageName := sl16Package
	file := &descriptorpb.FileDescriptorProto{
		Name:        proto.String("connectionagent/ca/sl/v1/input_" + sanitize(skillName) + ".proto"),
		Package:     proto.String(packageName),
		Syntax:      proto.String("proto2"),
		MessageType: emitter.messages,
	}
	return file, packageName + ".Input", emitter.fields, nil
}

func (b *oas3InputTypeBuilder) addDiagnostic(path string, node *yaml.Node, message string) {
	diagnostic := Diagnostic{
		Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID",
		Path: path, Message: message,
	}
	if node != nil {
		diagnostic.Line, diagnostic.Column = node.Line, node.Column
	}
	b.diagnostics = append(b.diagnostics, diagnostic)
}

// build derives the type of one OAS 3.0 Schema Object, resolving `$ref` inside
// the pinned snapshot and combining allOf/anyOf/oneOf.
func (b *oas3InputTypeBuilder) build(node *yaml.Node, sourcePath, path string) (*oas3InputType, bool) {
	resolved, resolvedPath, problem := b.index.deref(node, sourcePath)
	if problem != "" {
		b.addDiagnostic(sourcePath, node, "external OAS3 input Schema reference cannot be resolved: "+neutralSchemaMessage(problem))
		return nil, false
	}
	if previous, cycling := b.active[resolved]; cycling {
		b.addDiagnostic(resolvedPath, resolved, "recursive external OAS3 Schema cannot be typed for CEL input (cycle through "+previous+")")
		return nil, false
	}
	b.active[resolved] = path
	defer delete(b.active, resolved)

	allOf := schemaList(resolved, "allOf")
	anyOf := schemaList(resolved, "anyOf")
	oneOf := schemaList(resolved, "oneOf")
	if len(anyOf) > 0 && len(oneOf) > 0 {
		b.addDiagnostic(resolvedPath, resolved, "external OAS3 Schema may not combine anyOf and oneOf at the same level: "+path)
		return nil, false
	}

	own, hasOwn, ok := b.buildPlain(resolved, resolvedPath, path)
	if !ok {
		return nil, false
	}
	nodeNullable := boolAnnotation(resolved, "nullable")

	var merged *oas3InputType
	switch {
	case len(allOf) > 0:
		parts := make([]*oas3InputType, 0, len(allOf)+1)
		if hasOwn {
			parts = append(parts, own)
		}
		for _, subschema := range allOf {
			part, ok := b.build(subschema, resolvedPath, path)
			if !ok {
				return nil, false
			}
			parts = append(parts, part)
		}
		combined, ok := b.combine(parts, oas3MergeAnd, resolvedPath, path)
		if !ok {
			return nil, false
		}
		merged = combined
	case len(anyOf) > 0 || len(oneOf) > 0:
		branches := anyOf
		if len(oneOf) > 0 {
			branches = oneOf
		}
		parts := make([]*oas3InputType, 0, len(branches))
		for _, subschema := range branches {
			branch, ok := b.build(subschema, resolvedPath, path)
			if !ok {
				return nil, false
			}
			parts = append(parts, branch)
		}
		combined, ok := b.combine(parts, oas3MergeOr, resolvedPath, path)
		if !ok {
			return nil, false
		}
		// Sibling properties beside anyOf/oneOf are additional AND constraints.
		if hasOwn {
			combined, ok = b.combine([]*oas3InputType{own, combined}, oas3MergeAnd, resolvedPath, path)
			if !ok {
				return nil, false
			}
		}
		merged = combined
	case hasOwn:
		merged = own
	default:
		b.addDiagnostic(resolvedPath, resolved, "external OAS3 Schema has no lowerable type for CEL input: "+path)
		return nil, false
	}
	if nodeNullable {
		merged.nullable = true
	}
	return merged, true
}

// buildPlain derives the type of a Schema Object without composition keywords.
// It returns hasOwn=false when the node carries no type/properties/items of its
// own (a pure composition container).
func (b *oas3InputTypeBuilder) buildPlain(node *yaml.Node, sourcePath, path string) (*oas3InputType, bool, bool) {
	typeNode := child(node, "type")
	properties := child(node, "properties")
	items := child(node, "items")
	if typeNode == nil && properties == nil && items == nil {
		return nil, false, true
	}
	typeName := ""
	if typeNode != nil {
		name, ok := scalarString(typeNode)
		if !ok || !oas3Types[name] {
			b.addDiagnostic(sourcePath, typeNode, "external OAS3 type must be a single string/integer/number/boolean/object/array: "+path)
			return nil, true, false
		}
		typeName = name
	} else if properties != nil {
		typeName = "object"
	} else {
		typeName = "array"
	}
	nullable := boolAnnotation(node, "nullable")
	result := &oas3InputType{kind: typeName, nullable: nullable}
	switch typeName {
	case "object":
		if properties == nil {
			return result, true, true
		}
		if properties.Kind != yaml.MappingNode {
			b.addDiagnostic(sourcePath, properties, "external OAS3 properties must be a mapping: "+path)
			return nil, true, false
		}
		required := requiredProperties(node)
		for _, entry := range mappingEntries(properties) {
			name, ok := scalarString(entry[0])
			if !ok || !celIdentifier.MatchString(name) {
				b.addDiagnostic(sourcePath, entry[0], "external OAS3 property name must be a CEL field identifier: "+path)
				return nil, true, false
			}
			if celReservedWord(name) {
				b.addDiagnostic(sourcePath, entry[0], "external OAS3 property name is a CEL reserved word and cannot be read from when: "+name)
				return nil, true, false
			}
			propertyPath := path + "." + name
			propertyType, ok := b.build(entry[1], sourcePath, propertyPath)
			if !ok {
				return nil, true, false
			}
			result.properties = append(result.properties, oas3InputProperty{
				name: name, required: required[name], typ: propertyType,
			})
		}
	case "array":
		if items == nil {
			b.addDiagnostic(sourcePath, node, "external OAS3 array Schema must declare a single items Schema for CEL input: "+path)
			return nil, true, false
		}
		if items.Kind == yaml.SequenceNode {
			b.addDiagnostic(sourcePath, items, "external OAS3 items must be a single Schema Object, not a tuple: "+path)
			return nil, true, false
		}
		itemType, ok := b.build(items, sourcePath, path+"[]")
		if !ok {
			return nil, true, false
		}
		result.items = itemType
	}
	return result, true, true
}

// combine merges the parts of a composition. AND means every constraint applies
// (allOf); OR means one alternative applies (anyOf/oneOf).
func (b *oas3InputTypeBuilder) combine(parts []*oas3InputType, mode oas3TypeMode, sourcePath, path string) (*oas3InputType, bool) {
	if len(parts) == 0 {
		b.addDiagnostic(sourcePath, nil, "external OAS3 composition has no branch: "+path)
		return nil, false
	}
	if len(parts) == 1 {
		return parts[0], true
	}
	if allSameKind(parts, "object") {
		return b.combineObjects(parts, mode, sourcePath, path)
	}
	if allSameKind(parts, "array") {
		if mode == oas3MergeAnd {
			items := make([]*oas3InputType, 0, len(parts))
			for _, part := range parts {
				items = append(items, part.items)
			}
			merged, ok := b.combine(items, mode, sourcePath, path+"[]")
			if !ok {
				return nil, false
			}
			return &oas3InputType{kind: "array", items: merged, nullable: andNullable(parts)}, true
		}
		items := make([]*oas3InputType, 0, len(parts))
		for _, part := range parts {
			items = append(items, part.items)
		}
		merged, ok := b.combine(items, mode, sourcePath, path+"[]")
		if !ok {
			return nil, false
		}
		return &oas3InputType{kind: "array", items: merged, nullable: orNullable(parts)}, true
	}
	if !allSameKind(parts, parts[0].kind) {
		b.addDiagnostic(sourcePath, nil, "external OAS3 composition branches have different types and cannot be typed for CEL input: "+path)
		return nil, false
	}
	if mode == oas3MergeAnd {
		return &oas3InputType{kind: parts[0].kind, nullable: andNullable(parts)}, true
	}
	return &oas3InputType{kind: parts[0].kind, nullable: orNullable(parts)}, true
}

func allSameKind(parts []*oas3InputType, kind string) bool {
	for _, part := range parts {
		if part.kind != kind {
			return false
		}
	}
	return true
}

func andNullable(parts []*oas3InputType) bool {
	for _, part := range parts {
		if !part.nullable {
			return false
		}
	}
	return true
}

func orNullable(parts []*oas3InputType) bool {
	for _, part := range parts {
		if part.nullable {
			return true
		}
	}
	return false
}

func (b *oas3InputTypeBuilder) combineObjects(parts []*oas3InputType, mode oas3TypeMode, sourcePath, path string) (*oas3InputType, bool) {
	merged := &oas3InputType{kind: "object", nullable: andNullable(parts)}
	if mode == oas3MergeOr {
		merged.nullable = orNullable(parts)
	}
	var seed []oas3InputProperty
	switch mode {
	case oas3MergeAnd:
		seed = append([]oas3InputProperty{}, parts[0].properties...)
		for _, part := range parts[1:] {
			for _, property := range part.properties {
				found := false
				for index := range seed {
					if seed[index].name != property.name {
						continue
					}
					found = true
					combined, ok := b.combineProperty(seed[index], property, oas3MergeAnd, sourcePath, path+"."+property.name)
					if !ok {
						return nil, false
					}
					seed[index] = combined
					break
				}
				if !found {
					seed = append(seed, property)
				}
			}
		}
	default: // OR
		seed = append([]oas3InputProperty{}, parts[0].properties...)
		for _, part := range parts[1:] {
			kept := make([]oas3InputProperty, 0, len(seed))
			for _, property := range seed {
				var match *oas3InputProperty
				for index := range part.properties {
					if part.properties[index].name == property.name {
						match = &part.properties[index]
						break
					}
				}
				if match == nil {
					// A field not declared by every satisfiable branch is not
					// unconditionally exposed, so it is not typed at all.
					continue
				}
				combined, ok := b.combineProperty(property, *match, oas3MergeOr, sourcePath, path+"."+property.name)
				if !ok {
					return nil, false
				}
				kept = append(kept, combined)
			}
			seed = kept
		}
	}
	merged.properties = seed
	return merged, true
}

func (b *oas3InputTypeBuilder) combineProperty(left, right oas3InputProperty, mode oas3TypeMode, sourcePath, path string) (oas3InputProperty, bool) {
	combinedType, ok := b.combine([]*oas3InputType{left.typ, right.typ}, mode, sourcePath, path)
	if !ok {
		return oas3InputProperty{}, false
	}
	property := oas3InputProperty{name: left.name, typ: combinedType}
	if mode == oas3MergeAnd {
		// AND: any part requiring the field makes it required.
		property.required = left.required || right.required
	} else {
		// OR: only a field required by every branch is unconditional.
		property.required = left.required && right.required
	}
	return property, true
}

var celReservedWords = map[string]bool{
	"true": true, "false": true, "null": true, "in": true, "as": true,
	"break": true, "const": true, "continue": true, "else": true, "for": true,
	"function": true, "if": true, "import": true, "let": true, "loop": true,
	"package": true, "namespace": true, "return": true, "var": true, "void": true,
	"while": true,
}

func celReservedWord(name string) bool { return celReservedWords[name] }

func schemaList(node *yaml.Node, keyword string) []*yaml.Node {
	value := child(node, keyword)
	if value == nil || value.Kind != yaml.SequenceNode {
		return nil
	}
	return value.Content
}

func requiredProperties(node *yaml.Node) map[string]bool {
	required := map[string]bool{}
	list := child(node, "required")
	if list == nil || list.Kind != yaml.SequenceNode {
		return required
	}
	for _, item := range list.Content {
		if name, ok := scalarString(item); ok {
			required[name] = true
		}
	}
	return required
}

func boolAnnotation(node *yaml.Node, keyword string) bool {
	value := child(node, keyword)
	if value == nil || value.Kind != yaml.ScalarNode || value.Tag != "!!bool" {
		return false
	}
	return value.Value == "true"
}

// neutralSchemaMessage keeps consumer-facing diagnostics free of the Context
// resolver wording that is shared with the Context pass.
func neutralSchemaMessage(message string) string {
	return strings.ReplaceAll(message, "Context Schema", "Schema")
}

// oas3InputEmitter emits the proto2 descriptor exactly like the G.4 lowering, so
// both dialects produce the same presence model and the same shared lowering.
type oas3InputEmitter struct {
	messages []*descriptorpb.DescriptorProto
	fields   map[string]fieldInfo
	nextName int
}

func (e *oas3InputEmitter) messageName() string {
	e.nextName++
	return "Input_" + strconv.Itoa(e.nextName)
}

func (e *oas3InputEmitter) addObject(inputType *oas3InputType, messageName, pathPrefix string) {
	message := &descriptorpb.DescriptorProto{Name: proto.String(messageName)}
	e.messages = append(e.messages, message)
	number := int32(0)
	for _, property := range inputType.properties {
		path := pathPrefix + "." + property.name
		number++
		field := &descriptorpb.FieldDescriptorProto{
			Name:     proto.String(property.name),
			Number:   proto.Int32(number),
			Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			JsonName: proto.String(property.name),
		}
		e.fields[path] = fieldInfo{optional: !property.required, nullable: property.typ.nullable, kind: property.typ.kind}
		switch {
		case property.typ.nullable:
			wrapperName := e.messageName()
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			field.TypeName = proto.String("." + sl16Package + "." + wrapperName)
			message.Field = append(message.Field, field)
			e.addNullableWrapper(wrapperName, path, property.typ)
		case property.typ.kind == "object":
			nested := e.messageName()
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			field.TypeName = proto.String("." + sl16Package + "." + nested)
			message.Field = append(message.Field, field)
			e.addObject(property.typ, nested, path)
		case property.typ.kind == "array":
			if property.required {
				field.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
				e.setElementType(field, property.typ.items, path)
			} else {
				wrapperName := e.messageName()
				field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
				field.TypeName = proto.String("." + sl16Package + "." + wrapperName)
				e.addPresenceArrayMessage(wrapperName, property.typ.items, path)
			}
			message.Field = append(message.Field, field)
		default:
			field.Type = protoScalarType(property.typ.kind)
			message.Field = append(message.Field, field)
		}
	}
}

// addPresenceArrayMessage emits the optional-array presence wrapper: Missing,
// empty and non-empty stay distinguishable because the wrapper itself is a
// proto2 message and the items are one repeated field.
func (e *oas3InputEmitter) addPresenceArrayMessage(messageName string, items *oas3InputType, path string) {
	message := &descriptorpb.DescriptorProto{Name: proto.String(messageName)}
	e.messages = append(e.messages, message)
	field := &descriptorpb.FieldDescriptorProto{
		Name:     proto.String("items"),
		Number:   proto.Int32(1),
		JsonName: proto.String("items"),
	}
	e.setElementType(field, items, path)
	message.Field = append(message.Field, field)
}

func (e *oas3InputEmitter) setElementType(field *descriptorpb.FieldDescriptorProto, items *oas3InputType, path string) {
	field.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
	switch {
	case items.nullable:
		wrapperName := e.messageName()
		field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		field.TypeName = proto.String("." + sl16Package + "." + wrapperName)
		e.addNullableWrapper(wrapperName, path+"[]", items)
	case items.kind == "object":
		nested := e.messageName()
		field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		field.TypeName = proto.String("." + sl16Package + "." + nested)
		e.addObject(items, nested, path+"[]")
	case items.kind == "array":
		list := e.messageName()
		field.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		field.TypeName = proto.String("." + sl16Package + "." + list)
		e.addPresenceArrayMessage(list, items.items, path+"[]")
	default:
		field.Type = protoScalarType(items.kind)
	}
}

// addNullableWrapper emits the EC02 three-state wrapper (oneof value / is_null).
func (e *oas3InputEmitter) addNullableWrapper(wrapperName, path string, inputType *oas3InputType) {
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
	switch inputType.kind {
	case "object":
		valueName := e.messageName()
		valueField.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		valueField.TypeName = proto.String("." + sl16Package + "." + valueName)
		wrapper.Field = append(wrapper.Field, valueField)
		e.messages = append(e.messages, wrapper)
		e.addObject(inputType, valueName, path)
	case "array":
		valueName := e.messageName()
		valueField.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
		valueField.TypeName = proto.String("." + sl16Package + "." + valueName)
		wrapper.Field = append(wrapper.Field, valueField)
		e.messages = append(e.messages, wrapper)
		e.addPresenceArrayMessage(valueName, inputType.items, path)
	default:
		valueField.Type = protoScalarType(inputType.kind)
		wrapper.Field = append(wrapper.Field, valueField)
		e.messages = append(e.messages, wrapper)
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

// CompileOAS3InputWhen compiles one input-typed when against the pinned OAS 3.0
// Schema closure. The returned program uses the same descriptor-set and
// CheckedExpr wire format as the G.4 path.
func CompileOAS3InputWhen(expression string, index *snapshotSchemaIndex, root *yaml.Node, rootPath, skillName string, source Ref) (*WhenProgram, []Diagnostic) {
	inputFile, inputTypeName, fields, typeDiagnostics := buildOAS3InputType(index, root, rootPath, skillName)
	if len(typeDiagnostics) > 0 {
		return nil, typeDiagnostics
	}
	return compileInputWhenProgram(expression, source, inputFile, inputTypeName, fields)
}
