package sl16

// Procedure argument semantics (CA-SL 1.6.0 §5.3, §6.2, §7).
//
// Structural parsing alone is not enough. Every Operation / Observation
// argument map must bind exactly to the linked Callable Input Schema, and every
// Predicate call must bind in order to its Predicate definition. A value is
// either a scalar literal or a SourcePath whose static Schema type is
// assignable to the target parameter.
//
// The pass runs inside Capability Link, where the immutable dependency
// snapshots, the resolved Capability bindings, the resolved Context bindings
// and the parsed Predicate definitions are all available. Check stays
// package-independent and cannot claim this pass.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

var dottedIdentifierPath = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)+$`)

type argumentTarget struct {
	primitive string
	schema    *yaml.Node
	index     *snapshotSchemaIndex
	path      string
}

type argumentContext struct {
	skill      *CheckedSkill
	procedure  *Procedure
	bindings   map[string]CapabilityBinding
	contexts   map[string]ContextBinding
	resolved   map[string]resolvedSnapshot
	indexes    map[string]*snapshotSchemaIndex
	local      *snapshotSchemaIndex
	inputs     map[string]Input
	defs       map[string]*PredicateDef
	dominators map[string]map[string]bool
}

// validateProcedureArguments is the Procedure argument / Predicate signature
// pass. It only reports; the caller fails the Build closed on any error.
func validateProcedureArguments(skill *CheckedSkill, resolved []resolvedSnapshot, bindings []CapabilityBinding, contexts []ContextBinding) []Diagnostic {
	diagnostics := []Diagnostic{}
	if skill == nil || skill.Contract == nil || skill.Procedure == nil {
		return diagnostics
	}
	context := &argumentContext{
		skill: skill, procedure: skill.Procedure,
		bindings: map[string]CapabilityBinding{}, contexts: map[string]ContextBinding{},
		resolved: map[string]resolvedSnapshot{}, indexes: map[string]*snapshotSchemaIndex{},
		inputs: map[string]Input{}, defs: map[string]*PredicateDef{},
	}
	for _, candidate := range resolved {
		context.resolved[candidate.snapshot.Alias] = candidate
	}
	for _, binding := range bindings {
		context.bindings[binding.CapabilityID] = binding
	}
	for _, binding := range contexts {
		context.contexts[binding.Name] = binding
	}
	for _, input := range skill.Procedure.Inputs {
		context.inputs[input.Name] = input
	}
	if skill.Predicates != nil {
		for _, definition := range skill.Predicates.Definitions {
			context.defs[definition.ID] = definition
		}
	}
	context.dominators = context.computeDominators()

	for _, node := range skill.Procedure.Nodes {
		if node.Operation != nil && node.Operation.Capability != "" {
			diagnostics = append(diagnostics, context.validateNamedArguments(node, node.Operation.Capability, node.Operation.Arguments, node.Operation.Ref)...)
		}
		if node.Observation != nil && node.Observation.Capability != "" {
			diagnostics = append(diagnostics, context.validateNamedArguments(node, node.Observation.Capability, node.Observation.Arguments, node.Observation.Ref)...)
		}
		if node.Precondition != nil {
			diagnostics = append(diagnostics, context.validatePredicateStage(node, node.Precondition)...)
		}
		if node.Postcondition != nil {
			diagnostics = append(diagnostics, context.validatePredicateStage(node, node.Postcondition)...)
		}
	}
	return sortedDiagnostics(diagnostics)
}

func (c *argumentContext) validateNamedArguments(node *ProcedureNode, capability string, arguments *yaml.Node, ref Ref) []Diagnostic {
	binding, ok := c.bindings[capability]
	if !ok {
		// The Capability link pass already reported the unresolved use.
		return nil
	}
	root, index, exportPath, problem := c.exportRoot(binding.DependencyID, binding.InputSchemaRef)
	if problem != "" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, "Callable Input Schema is not resolvable: "+problem)}
	}
	inputNode, _, problem := derefSchemaNode(index, root, exportPath, exportPath)
	if problem != "" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, "Callable Input Schema cannot be typed: "+problem)}
	}
	if typeName, _, ok := schemaNodeType(inputNode); !ok || typeName != "object" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, "Callable Input Schema root must be an object: "+capability)}
	}

	properties := child(inputNode, "properties")
	required := requiredNames(inputNode)
	seen := map[string]bool{}
	diagnostics := []Diagnostic{}
	if arguments != nil && arguments.Kind == yaml.MappingNode {
		for _, entry := range mappingEntries(arguments) {
			name, ok := scalarString(entry[0])
			if !ok || name == "" {
				diagnostics = append(diagnostics, argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, entry[0], "argument name must be a non-empty string"))
				continue
			}
			if seen[name] {
				diagnostics = append(diagnostics, argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, entry[0], "duplicate argument: "+name))
				continue
			}
			seen[name] = true
			property := child(properties, name)
			if property == nil {
				diagnostics = append(diagnostics, argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, entry[0], "argument is not declared by the Callable Input Schema: "+name))
				continue
			}
			target := argumentTarget{schema: property, index: index, path: exportPath}
			diagnostics = append(diagnostics, c.validateValue(node, entry[1], target)...)
		}
	}
	for _, name := range required {
		if !seen[name] {
			diagnostics = append(diagnostics, argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, "required Callable Input Schema argument is missing: "+name))
		}
	}
	return diagnostics
}

func (c *argumentContext) validatePredicateStage(node *ProcedureNode, stage *PredicateStage) []Diagnostic {
	diagnostics := []Diagnostic{}
	for _, call := range stage.Predicates {
		definition, ok := c.defs[call.Predicate]
		if !ok {
			diagnostics = append(diagnostics, argumentDiagnostic("PREDICATE_TYPE_MISMATCH", c.procedure.Path, call.Ref.Node, "Predicate is not defined in the Skill PredicateSet: "+call.Predicate))
			continue
		}
		if len(call.Arguments) != len(definition.Params) {
			diagnostics = append(diagnostics, argumentDiagnostic("PREDICATE_ARITY_MISMATCH", c.procedure.Path, call.Ref.Node,
				fmt.Sprintf("Predicate %s declares %d parameters but the call passes %d arguments", call.Predicate, len(definition.Params), len(call.Arguments))))
			continue
		}
		for position, argument := range call.Arguments {
			target, problem := c.predicateTarget(definition.Params[position])
			if problem != "" {
				diagnostics = append(diagnostics, argumentDiagnostic("PREDICATE_TYPE_MISMATCH", c.procedure.Path, argument, problem))
				continue
			}
			for _, candidate := range c.validateValue(node, argument, target) {
				if candidate.Code == "INPUT_TYPE_MISMATCH" || candidate.Code == "INPUT_NULLABILITY_MISMATCH" {
					candidate.Code = "PREDICATE_TYPE_MISMATCH"
				}
				diagnostics = append(diagnostics, candidate)
			}
		}
	}
	return diagnostics
}

func (c *argumentContext) predicateTarget(parameter Parameter) (argumentTarget, string) {
	switch parameter.Type {
	case "string", "integer", "number", "boolean":
		return argumentTarget{primitive: parameter.Type}, ""
	case "":
		return argumentTarget{}, "Predicate parameter has no type: " + parameter.Name
	}
	if alias, schemaID, ok := splitQualifiedSchemaID(parameter.Type); ok {
		root, index, path, problem := c.exportRoot(alias, schemaID)
		if problem != "" {
			return argumentTarget{}, "Predicate parameter Schema reference cannot be resolved: " + problem
		}
		return argumentTarget{schema: root, index: index, path: path}, ""
	}
	if strings.HasPrefix(parameter.Type, "schemas/") {
		root, index, path, problem := c.localSchemaRoot(parameter.Type)
		if problem != "" {
			return argumentTarget{}, "Predicate parameter Schema reference cannot be resolved: " + problem
		}
		return argumentTarget{schema: root, index: index, path: path}, ""
	}
	return argumentTarget{}, "Predicate parameter type is neither a Primitive Type nor a Schema reference: " + parameter.Type
}

func (c *argumentContext) localSchemaRoot(packagePath string) (*yaml.Node, *snapshotSchemaIndex, string, string) {
	if !strings.HasPrefix(packagePath, "schemas/") || !strings.HasSuffix(packagePath, ".schema.yaml") {
		return nil, nil, "", "local Schema reference must be a schemas/*.schema.yaml Package path: " + packagePath
	}
	if strings.Contains(packagePath, "..") || strings.Contains(packagePath, "\\") || strings.Contains(packagePath, "//") {
		return nil, nil, "", "local Schema reference must not escape the Package schemas/ subtree: " + packagePath
	}
	fullPath := "skills/" + c.skill.Name + "/" + packagePath
	if _, ok := c.skill.Files[fullPath]; !ok {
		return nil, nil, "", "local Schema file is absent from the Skill Package: " + packagePath
	}
	if c.local == nil {
		c.local = newSnapshotSchemaIndex(Snapshot{Files: c.skill.Files}, nil, nil)
	}
	root, problem := c.local.exportedRoot(fullPath, "")
	if problem != "" {
		return nil, nil, "", problem
	}
	return root, c.local, fullPath, ""
}

func splitQualifiedSchemaID(value string) (string, string, bool) {
	alias, schemaID, ok := strings.Cut(value, "::")
	if !ok || alias == "" || schemaID == "" {
		return "", "", false
	}
	return alias, schemaID, true
}

func (c *argumentContext) validateValue(node *ProcedureNode, value *yaml.Node, target argumentTarget) []Diagnostic {
	if value == nil {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, nil, "argument value is missing")}
	}
	value = unalias(value)
	if value.Kind != yaml.ScalarNode {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "argument value must be a scalar literal or SourcePath, not an inline object/array")}
	}
	if value.Tag == "!!null" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "null argument literals are not allowed; bind an explicit SourcePath or a non-null literal")}
	}
	if isSourcePathValue(value) {
		source, sourcePath, code, problem := c.resolveSourcePath(value.Value, node)
		if problem != "" {
			return []Diagnostic{argumentDiagnostic(code, c.procedure.Path, value, problem)}
		}
		targetType, targetNullable, ok := c.targetType(target)
		if !ok {
			return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "target argument Schema cannot be typed")}
		}
		sourceType, sourceNullable, ok := c.sourceType(target.index, source, sourcePath)
		if !ok {
			return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "SourcePath Schema cannot be typed: "+value.Value)}
		}
		if sourceNullable && !targetNullable {
			return []Diagnostic{argumentDiagnostic("INPUT_NULLABILITY_MISMATCH", c.procedure.Path, value, "nullable SourcePath is not assignable to a non-nullable argument: "+value.Value)}
		}
		if !assignableType(sourceType, targetType) {
			return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value,
				fmt.Sprintf("SourcePath type %s is not assignable to argument type %s: %s", sourceType, targetType, value.Value))}
		}
		return nil
	}
	targetType, _, ok := c.targetType(target)
	if !ok {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "target argument Schema cannot be typed")}
	}
	literal, ok := literalType(value)
	if !ok {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "argument literal type is not supported: "+value.Tag)}
	}
	if !assignableType(literal, targetType) {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value,
			fmt.Sprintf("literal type %s is not assignable to argument type %s", literal, targetType))}
	}
	if problem := enumOrConstProblem(target, value); problem != "" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, problem)}
	}
	return nil
}

func (c *argumentContext) targetType(target argumentTarget) (string, bool, bool) {
	if target.primitive != "" {
		return target.primitive, false, true
	}
	if target.schema == nil {
		return "", false, false
	}
	return c.schemaType(target.index, target.schema, target.path)
}

func (c *argumentContext) sourceType(index *snapshotSchemaIndex, source *yaml.Node, sourcePath string) (string, bool, bool) {
	if source == nil {
		return "", false, false
	}
	return c.schemaType(index, source, sourcePath)
}

func (c *argumentContext) schemaType(index *snapshotSchemaIndex, node *yaml.Node, path string) (string, bool, bool) {
	node, _, problem := derefSchemaNode(index, node, path, path)
	if problem != "" {
		return "", false, false
	}
	return schemaNodeType(node)
}

// resolveSourcePath resolves one SourcePath root and walks its field chain. It
// returns the selected Schema node plus the snapshot path it lives in, so the
// caller can dereference relative $refs on the selected node.
func (c *argumentContext) resolveSourcePath(path string, node *ProcedureNode) (*yaml.Node, string, string, string) {
	if name, rest, ok := splitContextSource(path); ok {
		binding, ok := c.contexts[name]
		if !ok {
			return nil, "", "SOURCE_PATH_INVALID", "SourcePath references an undeclared Context: " + path
		}
		root, index, rootPath, problem := c.contextRoot(binding)
		if problem != "" {
			return nil, "", "SOURCE_PATH_INVALID", problem
		}
		selected, selectedPath, problem := walkSchemaPath(index, root, rootPath, strings.Split(rest, "."))
		if problem != "" {
			return nil, "", "SOURCE_PATH_INVALID", problem
		}
		return selected, selectedPath, "", ""
	}
	if strings.HasPrefix(path, "inputs.") {
		rest := strings.TrimPrefix(path, "inputs.")
		name, extra, _ := strings.Cut(rest, ".")
		input, ok := c.inputs[name]
		if !ok {
			return nil, "", "SOURCE_PATH_INVALID", "SourcePath references an undeclared Procedure input: " + name
		}
		contextName, contextRest, ok := splitContextSource(input.Source)
		if !ok {
			return nil, "", "SOURCE_PATH_INVALID", "Procedure input does not bind an explicit Context field: " + name
		}
		binding, ok := c.contexts[contextName]
		if !ok {
			return nil, "", "SOURCE_PATH_INVALID", "Procedure input references an undeclared Context: " + contextName
		}
		root, index, rootPath, problem := c.contextRoot(binding)
		if problem != "" {
			return nil, "", "SOURCE_PATH_INVALID", problem
		}
		segments := strings.Split(contextRest, ".")
		if extra != "" {
			segments = append(segments, strings.Split(extra, ".")...)
		}
		selected, selectedPath, problem := walkSchemaPath(index, root, rootPath, segments)
		if problem != "" {
			return nil, "", "SOURCE_PATH_INVALID", problem
		}
		return selected, selectedPath, "", ""
	}
	segments := strings.Split(path, ".")
	if len(segments) >= 3 && (segments[1] == "operation" || segments[1] == "observation") && segments[2] == "output" {
		producerID, producerStage := segments[0], segments[1]
		if problem := c.producerAvailable(producerID, producerStage, node); problem != "" {
			return nil, "", "SOURCE_NOT_AVAILABLE", problem
		}
		producerNode := c.procedure.ByID[producerID]
		if producerNode == nil {
			return nil, "", "SOURCE_PATH_INVALID", "SourcePath references an unknown Producer node: " + producerID
		}
		capability := ""
		if producerStage == "operation" && producerNode.Operation != nil {
			capability = producerNode.Operation.Capability
		} else if producerStage == "observation" && producerNode.Observation != nil {
			capability = producerNode.Observation.Capability
		}
		if capability == "" {
			return nil, "", "SOURCE_NOT_AVAILABLE", "Producer stage has no linked Capability output: " + producerID + "." + producerStage
		}
		binding, ok := c.bindings[capability]
		if !ok {
			return nil, "", "SOURCE_NOT_AVAILABLE", "Producer Capability is not linked: " + capability
		}
		root, index, rootPath, problem := c.exportRoot(binding.DependencyID, binding.OutputSchemaRef)
		if problem != "" {
			return nil, "", "SOURCE_NOT_AVAILABLE", "Producer Output Schema is not resolvable: " + problem
		}
		selected, selectedPath, problem := walkSchemaPath(index, root, rootPath, segments[3:])
		if problem != "" {
			return nil, "", "SOURCE_PATH_INVALID", problem
		}
		return selected, selectedPath, "", ""
	}
	return nil, "", "SOURCE_PATH_INVALID", "SourcePath root is not context, inputs or a declared Node Producer: " + path
}

// producerAvailable enforces "already produced on the current reachable path":
// the same Node may produce an output only in an earlier stage, and another
// Node must dominate the consumer.
func (c *argumentContext) producerAvailable(producerID, producerStage string, consumer *ProcedureNode) string {
	if consumer == nil {
		return "consumer node is unknown"
	}
	if producerID == consumer.ID {
		if producerStageOrder(producerStage) >= consumerStageOrder(consumer.stageKind()) {
			return "Producer stage has not completed before this consumer stage: " + producerID + "." + producerStage
		}
		return ""
	}
	dominators, ok := c.dominators[consumer.ID]
	if !ok {
		return "consumer node is not reachable from Procedure.start: " + consumer.ID
	}
	if !dominators[producerID] {
		return "Producer does not dominate the consumer on every path: " + producerID
	}
	return ""
}

func (n *ProcedureNode) stageKind() string {
	switch {
	case n.Precondition != nil:
		return "precondition"
	case n.Operation != nil:
		return "operation"
	case n.Observation != nil:
		return "observation"
	case n.Postcondition != nil:
		return "postcondition"
	}
	return ""
}

func producerStageOrder(stage string) int {
	switch stage {
	case "precondition":
		return 1
	case "operation":
		return 2
	case "observation":
		return 3
	case "postcondition":
		return 4
	}
	return 0
}

func consumerStageOrder(stage string) int {
	return producerStageOrder(stage)
}

func (c *argumentContext) contextRoot(binding ContextBinding) (*yaml.Node, *snapshotSchemaIndex, string, string) {
	candidate, ok := c.resolved[binding.DependencyID]
	if !ok {
		return nil, nil, "", "Context dependency snapshot is missing: " + binding.DependencyID
	}
	index := c.snapshotIndex(candidate)
	root, problem := index.exportedRoot(binding.SchemaPath, binding.Pointer)
	if problem != "" {
		return nil, nil, "", problem
	}
	return root, index, binding.SchemaPath, ""
}

// exportRoot resolves a Schema export of one dependency to its exact root and
// returns the snapshot path the root lives in.
func (c *argumentContext) exportRoot(alias, schemaID string) (*yaml.Node, *snapshotSchemaIndex, string, string) {
	candidate, ok := c.resolved[alias]
	if !ok {
		return nil, nil, "", "dependency snapshot is missing: " + alias
	}
	export, ok := schemaExport(*candidate.manifest, schemaID)
	if !ok {
		return nil, nil, "", "Schema export is not declared by the dependency: " + schemaID
	}
	index := c.snapshotIndex(candidate)
	root, problem := index.exportedRoot(export.Path, export.Pointer)
	if problem != "" {
		return nil, nil, "", problem
	}
	return root, index, export.Path, ""
}

func (c *argumentContext) snapshotIndex(candidate resolvedSnapshot) *snapshotSchemaIndex {
	if index, ok := c.indexes[candidate.snapshot.Alias]; ok {
		return index
	}
	index := newSnapshotSchemaIndex(candidate.snapshot, candidate.manifest.Exports, allowedSnapshotFiles(*candidate.manifest, candidate.snapshot.InterfacePackagePath))
	c.indexes[candidate.snapshot.Alias] = index
	return index
}

func (c *argumentContext) computeDominators() map[string]map[string]bool {
	predecessors := map[string][]string{}
	reachable := map[string]bool{}
	if c.procedure == nil || c.procedure.Start == "" {
		return map[string]map[string]bool{}
	}
	stack := []string{c.procedure.Start}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if reachable[current] {
			continue
		}
		reachable[current] = true
		node := c.procedure.ByID[current]
		if node == nil {
			continue
		}
		for _, route := range nodeRoutes(node) {
			if _, ok := c.procedure.ByID[route.Target]; !ok {
				continue
			}
			predecessors[route.Target] = append(predecessors[route.Target], current)
			stack = append(stack, route.Target)
		}
	}
	dominators := map[string]map[string]bool{}
	for id := range reachable {
		dominators[id] = map[string]bool{}
		for other := range reachable {
			dominators[id][other] = true
		}
	}
	dominators[c.procedure.Start] = map[string]bool{c.procedure.Start: true}
	changed := true
	for changed {
		changed = false
		ids := make([]string, 0, len(reachable))
		for id := range reachable {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			if id == c.procedure.Start {
				continue
			}
			intersection := map[string]bool{}
			first := true
			for _, predecessor := range predecessors[id] {
				if !reachable[predecessor] {
					continue
				}
				if first {
					for member := range dominators[predecessor] {
						intersection[member] = true
					}
					first = false
					continue
				}
				for member := range intersection {
					if !dominators[predecessor][member] {
						delete(intersection, member)
					}
				}
			}
			intersection[id] = true
			if !sameStringSet(intersection, dominators[id]) {
				dominators[id] = intersection
				changed = true
			}
		}
	}
	return dominators
}

func sameStringSet(left, right map[string]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for key := range left {
		if !right[key] {
			return false
		}
	}
	return true
}

func walkSchemaPath(index *snapshotSchemaIndex, root *yaml.Node, rootPath string, segments []string) (*yaml.Node, string, string) {
	node, path := root, rootPath
	for _, segment := range segments {
		if segment == "" || !celIdentifier.MatchString(segment) {
			return nil, path, "SourcePath segment is not a CEL field identifier: " + segment
		}
		resolved, resolvedPath, problem := derefSchemaNode(index, node, path, path)
		if problem != "" {
			return nil, path, problem
		}
		properties := child(resolved, "properties")
		next := child(properties, segment)
		if next == nil {
			return nil, path, "SourcePath does not exist in the source Schema: " + segment
		}
		node, path = next, resolvedPath
	}
	return node, path, ""
}

func derefSchemaNode(index *snapshotSchemaIndex, node *yaml.Node, path, fallbackPath string) (*yaml.Node, string, string) {
	node = unalias(node)
	if node == nil {
		return nil, path, "Schema node is empty"
	}
	if path == "" {
		path = fallbackPath
	}
	if index == nil {
		if child(node, "$ref") != nil {
			return nil, path, "local $ref cannot be resolved without a Schema index"
		}
		return node, path, ""
	}
	return index.deref(node, path)
}

func schemaNodeType(node *yaml.Node) (string, bool, bool) {
	node = unalias(node)
	if node == nil {
		return "", false, false
	}
	if names, ok := g4TypeNames(child(node, "type")); ok {
		if len(names) == 2 {
			return names[0], true, true
		}
		return names[0], false, true
	}
	if child(node, "properties") != nil || child(node, "additionalProperties") != nil {
		return "object", false, true
	}
	if items := child(node, "items"); items != nil {
		return "array", false, true
	}
	return "", false, false
}

func assignableType(source, target string) bool {
	if source == target {
		return true
	}
	return target == "number" && source == "integer"
}

func literalType(node *yaml.Node) (string, bool) {
	node = unalias(node)
	if node == nil || node.Kind != yaml.ScalarNode {
		return "", false
	}
	switch node.Tag {
	case "!!str":
		return "string", true
	case "!!int":
		return "integer", true
	case "!!float":
		return "number", true
	case "!!bool":
		return "boolean", true
	}
	return "", false
}

func requiredNames(node *yaml.Node) []string {
	names := []string{}
	list := child(node, "required")
	if list == nil || list.Kind != yaml.SequenceNode {
		return names
	}
	for _, item := range list.Content {
		if name, ok := scalarString(item); ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// isSourcePathValue recognizes an unquoted dotted identifier chain. Unknown
// roots are rejected later instead of being silently read as a string literal.
func isSourcePathValue(node *yaml.Node) bool {
	if node == nil || node.Kind != yaml.ScalarNode || node.Tag != "!!str" {
		return false
	}
	if node.Style == yaml.SingleQuotedStyle || node.Style == yaml.DoubleQuotedStyle {
		return false
	}
	return dottedIdentifierPath.MatchString(node.Value)
}

func enumOrConstProblem(target argumentTarget, value *yaml.Node) string {
	if target.primitive != "" || target.schema == nil {
		return ""
	}
	node, _, problem := derefSchemaNode(target.index, target.schema, target.path, target.path)
	if problem != "" {
		return ""
	}
	literal, err := yaml.ToValue(value)
	if err != nil {
		return "argument literal cannot be decoded: " + err.Error()
	}
	if constNode := child(node, "const"); constNode != nil {
		expected, err := yaml.ToValue(constNode)
		if err == nil && !scalarEqual(literal, expected) {
			return "argument literal does not equal the Schema const"
		}
	}
	if enumNode := child(node, "enum"); enumNode != nil && enumNode.Kind == yaml.SequenceNode {
		for _, item := range enumNode.Content {
			expected, err := yaml.ToValue(item)
			if err == nil && scalarEqual(literal, expected) {
				return ""
			}
		}
		return "argument literal is not a member of the Schema enum"
	}
	return ""
}

func scalarEqual(left, right any) bool {
	switch leftValue := left.(type) {
	case string:
		rightValue, ok := right.(string)
		return ok && leftValue == rightValue
	case int64:
		switch rightValue := right.(type) {
		case int64:
			return leftValue == rightValue
		case uint64:
			return rightValue <= 1<<63-1 && leftValue == int64(rightValue)
		case float64:
			return float64(leftValue) == rightValue
		}
	case uint64:
		switch rightValue := right.(type) {
		case int64:
			return rightValue >= 0 && leftValue == uint64(rightValue)
		case uint64:
			return leftValue == rightValue
		case float64:
			return float64(leftValue) == rightValue
		}
	case float64:
		switch rightValue := right.(type) {
		case float64:
			return leftValue == rightValue
		case int64:
			return leftValue == float64(rightValue)
		case uint64:
			return leftValue == float64(rightValue)
		}
	case bool:
		rightValue, ok := right.(bool)
		return ok && leftValue == rightValue
	}
	return false
}

func argumentDiagnostic(code, path string, node *yaml.Node, message string) Diagnostic {
	line, column := 0, 0
	if node != nil {
		line, column = node.Line, node.Column
	}
	return Diagnostic{Severity: "error", Phase: "C_STATIC", Code: code, Path: path, Line: line, Column: column, Message: message}
}
