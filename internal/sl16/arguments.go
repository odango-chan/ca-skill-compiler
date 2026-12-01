package sl16

// Procedure argument semantics (CA-SL 1.6.0 §5.3, §6.2, §7, §8).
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
//
// SourcePath semantics:
//   - every field on the path must be guaranteed present, otherwise the value
//     could be Missing at runtime and is rejected (no implicit null);
//   - the selected node is dereferenced with the *source* snapshot index, never
//     with the target argument's index;
//   - a `<node>.<stage>.output` producer must be guaranteed to have completed on
//     every path to the consumer stage, which is a stage-level CFG fact rather
//     than Node dominance.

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

type resolvedPath struct {
	node    *yaml.Node
	path    string
	index   *snapshotSchemaIndex
	present bool
	nonNull bool
}

type argumentContext struct {
	skill     *CheckedSkill
	procedure *Procedure
	bindings  map[string]CapabilityBinding
	contexts  map[string]ContextBinding
	scripts   map[string]*Script
	resolved  map[string]resolvedSnapshot
	indexes   map[string]*snapshotSchemaIndex
	inputs    map[string]Input
	defs      map[string]*PredicateDef
	flow      *stageFlow
	local     map[string]*localSchemaEntry
}

type localSchemaEntry struct {
	root    *yaml.Node
	index   *snapshotSchemaIndex
	path    string
	problem string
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
		scripts:  map[string]*Script{},
		resolved: map[string]resolvedSnapshot{}, indexes: map[string]*snapshotSchemaIndex{},
		inputs: map[string]Input{}, defs: map[string]*PredicateDef{},
		local: map[string]*localSchemaEntry{},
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
	for _, script := range skill.ReferencedScripts {
		context.scripts[script.ID] = script
	}
	if skill.Predicates != nil {
		for _, definition := range skill.Predicates.Definitions {
			context.defs[definition.ID] = definition
		}
	}
	context.flow = newStageFlow(skill.Procedure)

	for _, node := range skill.Procedure.Nodes {
		if node.Operation != nil && node.Operation.Capability != "" {
			diagnostics = append(diagnostics, context.validateNamedArguments(node, "operation", node.Operation.Capability, node.Operation.Arguments, node.Operation.Ref)...)
		}
		if node.Operation != nil && node.Operation.Script != "" {
			diagnostics = append(diagnostics, context.validateScriptArguments(node, node.Operation.Script, node.Operation.Arguments, node.Operation.Ref)...)
		}
		if node.Observation != nil && node.Observation.Capability != "" {
			diagnostics = append(diagnostics, context.validateNamedArguments(node, "observation", node.Observation.Capability, node.Observation.Arguments, node.Observation.Ref)...)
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

func (c *argumentContext) validateNamedArguments(node *ProcedureNode, stage, capability string, arguments *yaml.Node, ref Ref) []Diagnostic {
	binding, ok := c.bindings[capability]
	if !ok {
		// The Capability link pass already reported the unresolved use.
		return nil
	}
	root, index, exportPath, problem := c.exportRoot(binding.DependencyID, binding.InputSchemaRef)
	if problem != "" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, "Callable Input Schema is not resolvable: "+problem)}
	}
	return c.validateArgumentsAgainstInput(node, stage, capability, root, index, exportPath, arguments, ref)
}

// validateScriptArguments binds one transform Script operation's named
// arguments to the registry inputSchema. The Schema was already validated as a
// local G.4 closure in Check; this pass only resolves values and types.
func (c *argumentContext) validateScriptArguments(node *ProcedureNode, scriptID string, arguments *yaml.Node, ref Ref) []Diagnostic {
	script, ok := c.scripts[scriptID]
	if !ok || script.InputClosure == nil || script.InputClosure.Root == nil {
		// The Script reference pass already reported the unresolved or invalid
		// registry entry.
		return nil
	}
	closure := script.InputClosure
	allowed := map[string]bool{closure.Root.Path: true}
	for _, resource := range closure.Resources {
		allowed[resource.Path] = true
	}
	index := newSnapshotSchemaIndex(Snapshot{Files: c.skill.Files}, nil, allowed)
	root, problem := index.exportedRoot(closure.Root.Path, "")
	if problem != "" {
		return []Diagnostic{argumentDiagnostic("SCRIPT_CONTRACT_INVALID", c.procedure.Path, ref.Node,
			"Script "+scriptID+" inputSchema cannot be resolved: "+problem)}
	}
	diagnostics := c.validateArgumentsAgainstInput(node, "operation", "Script "+scriptID, root, index, closure.Root.Path, arguments, ref)
	for position := range diagnostics {
		if diagnostics[position].Code == "INPUT_TYPE_MISMATCH" || diagnostics[position].Code == "INPUT_NULLABILITY_MISMATCH" {
			diagnostics[position].Code = "SCRIPT_CONTRACT_INVALID"
		}
	}
	return diagnostics
}

func (c *argumentContext) validateArgumentsAgainstInput(node *ProcedureNode, stage, label string, root *yaml.Node, index *snapshotSchemaIndex, rootPath string, arguments *yaml.Node, ref Ref) []Diagnostic {
	inputNode, _, problem := derefSchemaNode(index, root, rootPath, rootPath)
	if problem != "" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, label+" Input Schema cannot be typed: "+problem)}
	}
	typeName, _, ok := schemaNodeType(inputNode)
	if !ok || typeName != "object" {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, label+" Input Schema root must be an object")}
	}

	properties := child(inputNode, "properties")
	required := requiredNames(inputNode)
	consumer := stageKey{node: node.ID, kind: stage}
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
				diagnostics = append(diagnostics, argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, entry[0], "argument is not declared by the Input Schema: "+name))
				continue
			}
			target := argumentTarget{schema: property, index: index, path: rootPath}
			diagnostics = append(diagnostics, c.validateValue(consumer, entry[1], target)...)
		}
	}
	for _, name := range required {
		if !seen[name] {
			diagnostics = append(diagnostics, argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, ref.Node, "required Input Schema argument is missing: "+name))
		}
	}
	return diagnostics
}

func (c *argumentContext) validatePredicateStage(node *ProcedureNode, stage *PredicateStage) []Diagnostic {
	diagnostics := []Diagnostic{}
	consumer := stageKey{node: node.ID, kind: stage.Kind}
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
			for _, candidate := range c.validateValue(consumer, argument, target) {
				if candidate.Code == "INPUT_TYPE_MISMATCH" || candidate.Code == "INPUT_NULLABILITY_MISMATCH" || candidate.Code == "SOURCE_NOT_AVAILABLE" {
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

// localSchemaRoot validates a Predicate parameter's PackageSchemaPath through
// the same G.4 validator / closure gate as Contract.requestSchema. The returned
// index only resolves files inside the validated closure, so a Predicate-local
// Schema cannot reach an unvalidated package file.
func (c *argumentContext) localSchemaRoot(packagePath string) (*yaml.Node, *snapshotSchemaIndex, string, string) {
	if !strings.HasPrefix(packagePath, "schemas/") || !strings.HasSuffix(packagePath, ".schema.yaml") {
		return nil, nil, "", "local Schema reference must be a schemas/*.schema.yaml Package path: " + packagePath
	}
	if strings.Contains(packagePath, "..") || strings.Contains(packagePath, "\\") || strings.Contains(packagePath, "//") {
		return nil, nil, "", "local Schema reference must not escape the Package schemas/ subtree: " + packagePath
	}
	if entry, ok := c.local[packagePath]; ok {
		if entry.problem != "" {
			return nil, nil, "", entry.problem
		}
		return entry.root, entry.index, entry.path, ""
	}
	fullPath := "skills/" + c.skill.Name + "/" + packagePath
	if _, ok := c.skill.Files[fullPath]; !ok {
		c.local[packagePath] = &localSchemaEntry{problem: "local Schema file is absent from the Skill Package: " + packagePath}
		return nil, nil, "", c.local[packagePath].problem
	}
	closure, diagnostics := ValidateLocalRequestSchema(c.skill.Name, packagePath, c.skill.Files)
	if len(diagnostics) != 0 {
		problem := "local Predicate Schema failed G.4 validation: " + diagnostics[0].Message
		c.local[packagePath] = &localSchemaEntry{problem: problem}
		return nil, nil, "", problem
	}
	allowed := map[string]bool{closure.Root.Path: true}
	for _, resource := range closure.Resources {
		allowed[resource.Path] = true
	}
	index := newSnapshotSchemaIndex(Snapshot{Files: c.skill.Files}, nil, allowed)
	root, problem := index.exportedRoot(closure.Root.Path, "")
	if problem != "" {
		c.local[packagePath] = &localSchemaEntry{problem: problem}
		return nil, nil, "", problem
	}
	c.local[packagePath] = &localSchemaEntry{root: root, index: index, path: closure.Root.Path}
	return root, index, closure.Root.Path, ""
}

func splitQualifiedSchemaID(value string) (string, string, bool) {
	alias, schemaID, ok := strings.Cut(value, "::")
	if !ok || alias == "" || schemaID == "" {
		return "", "", false
	}
	return alias, schemaID, true
}

func (c *argumentContext) validateValue(consumer stageKey, value *yaml.Node, target argumentTarget) []Diagnostic {
	if value == nil {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, nil, "argument value is missing")}
	}
	value = unalias(value)
	if value.Kind != yaml.ScalarNode {
		return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "argument value must be a scalar literal or SourcePath, not an inline object/array")}
	}
	if value.Tag == "!!null" {
		// CA-SL forbids implicit null. An explicit author null is accepted only
		// when the target Schema is nullable; otherwise it is a type error.
		_, targetNullable, ok := c.targetType(target)
		if !ok {
			return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "target argument Schema cannot be typed for an explicit null")}
		}
		if !targetNullable {
			return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "explicit null is only allowed for a nullable argument target")}
		}
		return nil
	}
	if isSourcePathValue(value) {
		source, code, problem := c.resolveSourcePath(value.Value, consumer)
		if problem != "" {
			return []Diagnostic{argumentDiagnostic(code, c.procedure.Path, value, problem)}
		}
		if !source.present {
			return []Diagnostic{argumentDiagnostic("SOURCE_NOT_AVAILABLE", c.procedure.Path, value, "SourcePath is not guaranteed to be present on every path: "+value.Value)}
		}
		targetType, targetNullable, ok := c.targetType(target)
		if !ok {
			return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "target argument Schema cannot be typed")}
		}
		sourceType, _, ok := c.sourceType(source)
		if !ok {
			return []Diagnostic{argumentDiagnostic("INPUT_TYPE_MISMATCH", c.procedure.Path, value, "SourcePath Schema cannot be typed: "+value.Value)}
		}
		if !source.nonNull && !targetNullable {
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
	node, _, problem := derefSchemaNode(target.index, target.schema, target.path, target.path)
	if problem != "" {
		return "", false, false
	}
	return schemaNodeType(node)
}

// sourceType types an already-resolved SourcePath node. The node was
// dereferenced with the source snapshot index, so this must not consult the
// target argument's index.
func (c *argumentContext) sourceType(source resolvedPath) (string, bool, bool) {
	node, _, problem := derefSchemaNode(source.index, source.node, source.path, source.path)
	if problem != "" {
		return "", false, false
	}
	return schemaNodeType(node)
}

// resolveSourcePath resolves one SourcePath root and walks its field chain.
func (c *argumentContext) resolveSourcePath(path string, consumer stageKey) (resolvedPath, string, string) {
	if name, rest, ok := splitContextSource(path); ok {
		binding, ok := c.contexts[name]
		if !ok {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath references an undeclared Context: " + path
		}
		root, index, rootPath, problem := c.contextRoot(binding)
		if problem != "" {
			return resolvedPath{}, "SOURCE_PATH_INVALID", problem
		}
		selected, code, walkProblem := walkSchemaPath(index, root, rootPath, strings.Split(rest, "."))
		if walkProblem != "" {
			return resolvedPath{}, code, walkProblem
		}
		return selected, "", ""
	}
	if strings.HasPrefix(path, "inputs.") {
		rest := strings.TrimPrefix(path, "inputs.")
		name, extra, _ := strings.Cut(rest, ".")
		input, ok := c.inputs[name]
		if !ok {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath references an undeclared Procedure input: " + name
		}
		contextName, contextRest, ok := splitContextSource(input.Source)
		if !ok {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "Procedure input does not bind an explicit Context field: " + name
		}
		binding, ok := c.contexts[contextName]
		if !ok {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "Procedure input references an undeclared Context: " + contextName
		}
		root, index, rootPath, problem := c.contextRoot(binding)
		if problem != "" {
			return resolvedPath{}, "SOURCE_PATH_INVALID", problem
		}
		segments := strings.Split(contextRest, ".")
		if extra != "" {
			segments = append(segments, strings.Split(extra, ".")...)
		}
		selected, code, walkProblem := walkSchemaPath(index, root, rootPath, segments)
		if walkProblem != "" {
			return resolvedPath{}, code, walkProblem
		}
		return selected, "", ""
	}
	segments := strings.Split(path, ".")
	if len(segments) >= 3 && (segments[1] == "operation" || segments[1] == "observation") && segments[2] == "output" {
		producerID, producerStage := segments[0], segments[1]
		producer := stageKey{node: producerID, kind: producerStage}
		if problem := c.flow.producedBefore(producer, consumer); problem != "" {
			return resolvedPath{}, "SOURCE_NOT_AVAILABLE", problem
		}
		producerNode := c.procedure.ByID[producerID]
		if producerNode == nil {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath references an unknown Producer node: " + producerID
		}
		capability := ""
		if producerStage == "operation" && producerNode.Operation != nil {
			capability = producerNode.Operation.Capability
		} else if producerStage == "observation" && producerNode.Observation != nil {
			capability = producerNode.Observation.Capability
		}
		if capability == "" {
			return resolvedPath{}, "SOURCE_NOT_AVAILABLE", "Producer stage has no linked Capability output: " + producerID + "." + producerStage
		}
		binding, ok := c.bindings[capability]
		if !ok {
			return resolvedPath{}, "SOURCE_NOT_AVAILABLE", "Producer Capability is not linked: " + capability
		}
		root, index, rootPath, problem := c.exportRoot(binding.DependencyID, binding.OutputSchemaRef)
		if problem != "" {
			return resolvedPath{}, "SOURCE_NOT_AVAILABLE", "Producer Output Schema is not resolvable: " + problem
		}
		selected, code, walkProblem := walkSchemaPath(index, root, rootPath, segments[3:])
		if walkProblem != "" {
			return resolvedPath{}, code, walkProblem
		}
		return selected, "", ""
	}
	return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath root is not context, inputs or a declared Node Producer: " + path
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

// walkSchemaPath walks one dotted field chain. It reports:
//   - present: every field on the path is in its parent's required set;
//   - nonNull: the selected node is non-nullable.
//
// `required` alone does not prove a value can be dereferenced: a required but
// nullable object (`[object, "null"]` or OAS3 `nullable: true`) may be null at
// runtime. Traversing through such an ancestor without a guard would read a
// missing value, so the walk fails closed before descending.
func walkSchemaPath(index *snapshotSchemaIndex, root *yaml.Node, rootPath string, segments []string) (resolvedPath, string, string) {
	node, path := root, rootPath
	present := true
	for _, segment := range segments {
		if segment == "" || !celIdentifier.MatchString(segment) {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath segment is not a CEL field identifier: " + segment
		}
		resolvedNode, resolvedNodePath, problem := derefSchemaNode(index, node, path, path)
		if problem != "" {
			return resolvedPath{}, "SOURCE_PATH_INVALID", problem
		}
		if _, nullable, ok := schemaNodeType(resolvedNode); !ok {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath Schema node has no determinable type before: " + segment
		} else if nullable {
			return resolvedPath{}, "SOURCE_NOT_AVAILABLE", "SourcePath traverses a possibly-null intermediate Schema node before: " + segment
		}
		properties := child(resolvedNode, "properties")
		next := child(properties, segment)
		if next == nil {
			return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath does not exist in the source Schema: " + segment
		}
		present = present && containsName(requiredNames(resolvedNode), segment)
		node, path = next, resolvedNodePath
	}
	selected, selectedPath, problem := derefSchemaNode(index, node, path, path)
	if problem != "" {
		return resolvedPath{}, "SOURCE_PATH_INVALID", problem
	}
	_, nullable, ok := schemaNodeType(selected)
	if !ok {
		return resolvedPath{}, "SOURCE_PATH_INVALID", "SourcePath Schema node has no determinable type"
	}
	return resolvedPath{node: selected, path: selectedPath, index: index, present: present, nonNull: !nullable}, "", ""
}

func containsName(names []string, target string) bool {
	for _, name := range names {
		if name == target {
			return true
		}
	}
	return false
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

// schemaNodeType returns the Schema primitive type and nullability. G.4 marks
// nullability with [T, "null"]; OAS 3.0 marks it with `nullable: true`.
func schemaNodeType(node *yaml.Node) (string, bool, bool) {
	node = unalias(node)
	if node == nil {
		return "", false, false
	}
	nullable := false
	if flag := child(node, "nullable"); flag != nil && flag.Kind == yaml.ScalarNode && flag.Tag == "!!bool" && flag.Value == "true" {
		nullable = true
	}
	if names, ok := g4TypeNames(child(node, "type")); ok {
		if len(names) == 2 {
			return names[0], true, true
		}
		return names[0], nullable, true
	}
	if child(node, "properties") != nil || child(node, "additionalProperties") != nil {
		return "object", nullable, true
	}
	if items := child(node, "items"); items != nil {
		return "array", nullable, true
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
