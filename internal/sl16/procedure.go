package sl16

// Structural admission for the remaining CA-SL 1.6.0 author documents:
// assurance/procedure.yaml and assurance/predicates.yaml. This mirrors the
// Publisher's structural Schemas only. Route reachability, argument SourcePath
// typing, Capability effect/Schema checks and Script registry binding belong to
// later passes and are not asserted here.

import (
	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// Input is one Procedure root input binding.
type Input struct {
	Name   string
	Source string
	Ref    Ref
}

// Route is one stage outcome mapping.
type Route struct {
	Outcome string
	Target  string
	Ref     Ref
}

// PredicateCall is one predicate invocation inside a stage.
type PredicateCall struct {
	Predicate string
	Arguments []*yaml.Node
	Ref       Ref
}

// PredicateStage is a precondition or postcondition stage.
type PredicateStage struct {
	Kind       string
	Predicates []PredicateCall
	Routes     []Route
	Ref        Ref
}

// OperationStage is an operation node: exactly one of capability or script.
type OperationStage struct {
	Capability string
	Script     string
	Arguments  *yaml.Node
	Routes     []Route
	Ref        Ref
}

// ObservationStage is an observation node: capability only.
type ObservationStage struct {
	Capability string
	Arguments  *yaml.Node
	Routes     []Route
	Ref        Ref
}

// ProcedureNode is one node of the Procedure graph.
type ProcedureNode struct {
	ID            string
	Ref           Ref
	Precondition  *PredicateStage
	Operation     *OperationStage
	Observation   *ObservationStage
	Postcondition *PredicateStage
}

// Procedure is one parsed assurance/procedure.yaml.
type Procedure struct {
	Path   string
	Raw    *yaml.Node
	Start  string
	Inputs []Input
	Nodes  []*ProcedureNode
	ByID   map[string]*ProcedureNode
}

// Parameter is one predicate parameter declaration.
type Parameter struct {
	Name string
	Type string
	Ref  Ref
}

// EvidenceRequirement is one authored `evidence.requires` guarantee reference
// with its exact source position.
type EvidenceRequirement struct {
	Parameter string
	Guarantee string
	Ref       Ref
}

// PredicateDef is one predicate definition.
type PredicateDef struct {
	ID                   string
	Ref                  Ref
	Params               []Parameter
	Evaluator            string // "cel" or "script"
	Body                 string // CEL expression or Script id
	Evidence             *yaml.Node
	EvidenceRequirements []EvidenceRequirement
}

// PredicateSet is one parsed assurance/predicates.yaml.
type PredicateSet struct {
	Path        string
	Raw         *yaml.Node
	Definitions []*PredicateDef
}

func scalarString(node *yaml.Node) (string, bool) {
	node = unalias(node)
	if node == nil || node.Kind != yaml.ScalarNode || node.Tag != "!!str" || node.Value == "" {
		return "", false
	}
	return node.Value, true
}

// ParseProcedure parses and structurally validates one procedure.yaml.
func ParseProcedure(path string, data []byte) (*Procedure, []Diagnostic) {
	diagnostics := []Diagnostic{}
	root, err := yaml.Parse(data)
	if err != nil {
		line, column := yaml.ParseErrorLocation(err)
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "YAML_PARSE_ERROR", Path: path, Line: line, Column: column, Message: err.Error()})
		return nil, diagnostics
	}
	procedure := &Procedure{Path: path, Raw: root, ByID: map[string]*ProcedureNode{}}

	for _, entry := range mappingEntries(root) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Procedure keys must be strings"))
			continue
		}
		switch key.Value {
		case "start":
			if start, ok := scalarString(value); ok {
				procedure.Start = start
			} else {
				diagnostics = append(diagnostics, diag("PROCEDURE_START_MISSING", path, value, "Procedure.start must be a non-empty node id"))
			}
		case "inputs":
			procedure.Inputs = append(procedure.Inputs, parseInputs(path, value, &diagnostics)...)
		case "nodes":
			if value == nil || value.Kind != yaml.MappingNode || len(value.Content) == 0 {
				diagnostics = append(diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, value, "Procedure.nodes must be a non-empty mapping"))
				continue
			}
			for index := 0; index+1 < len(value.Content); index += 2 {
				keyNode, nodeValue := unalias(value.Content[index]), unalias(value.Content[index+1])
				if keyNode == nil || keyNode.Tag != "!!str" || keyNode.Value == "" {
					diagnostics = append(diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, keyNode, "Node id must be a non-empty string"))
					continue
				}
				node, nodeDiagnostics := parseProcedureNode(path, keyNode.Value, nodeValue)
				diagnostics = append(diagnostics, nodeDiagnostics...)
				if node != nil {
					procedure.Nodes = append(procedure.Nodes, node)
					procedure.ByID[node.ID] = node
				}
			}
		default:
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported Procedure field: "+key.Value))
		}
	}
	if procedure.Start == "" {
		diagnostics = append(diagnostics, diag("PROCEDURE_START_MISSING", path, root, "Procedure.start is required"))
	} else if procedure.ByID[procedure.Start] == nil {
		diagnostics = append(diagnostics, diag("PROCEDURE_START_MISSING", path, root, "Procedure.start does not name a declared node: "+procedure.Start))
	}
	sortDiagnostics(diagnostics)
	return procedure, diagnostics
}

func parseInputs(path string, node *yaml.Node, diagnostics *[]Diagnostic) []Input {
	inputs := []Input{}
	seen := map[string]bool{}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		inputName, ok := scalarString(key)
		if !ok || !celIdentifier.MatchString(inputName) {
			*diagnostics = append(*diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, key, "Input name must be a CEL identifier"))
			continue
		}
		if seen[inputName] {
			*diagnostics = append(*diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, key, "duplicate Procedure input name: "+inputName))
			continue
		}
		seen[inputName] = true
		source, ok := scalarString(value)
		if !ok {
			*diagnostics = append(*diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, value, "Input source must be a context.* SourcePath"))
			continue
		}
		if _, _, validContext := splitContextSource(source); !validContext {
			*diagnostics = append(*diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, value, "Input source must be a context.<name>.<field> SourcePath"))
			continue
		}
		inputs = append(inputs, Input{Name: inputName, Source: source, Ref: Ref{Node: value, Path: path, Line: value.Line, Column: value.Column}})
	}
	return inputs
}

func parseProcedureNode(path, id string, node *yaml.Node) (*ProcedureNode, []Diagnostic) {
	diagnostics := []Diagnostic{}
	parsed := &ProcedureNode{ID: id, Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	if node == nil || node.Kind != yaml.MappingNode {
		diagnostics = append(diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, node, "Node must be a mapping"))
		return nil, diagnostics
	}
	stages := 0
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Node keys must be strings"))
			continue
		}
		switch key.Value {
		case "precondition":
			stages++
			stage, stageDiagnostics := parsePredicateStage(path, "precondition", value)
			diagnostics = append(diagnostics, stageDiagnostics...)
			parsed.Precondition = stage
		case "postcondition":
			stages++
			stage, stageDiagnostics := parsePredicateStage(path, "postcondition", value)
			diagnostics = append(diagnostics, stageDiagnostics...)
			parsed.Postcondition = stage
		case "operation":
			stages++
			stage, stageDiagnostics := parseOperation(path, value)
			diagnostics = append(diagnostics, stageDiagnostics...)
			parsed.Operation = stage
		case "observation":
			stages++
			stage, stageDiagnostics := parseObservation(path, value)
			diagnostics = append(diagnostics, stageDiagnostics...)
			parsed.Observation = stage
		default:
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported Node field: "+key.Value))
		}
	}
	if stages == 0 {
		diagnostics = append(diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, node, "Node must declare at least one stage"))
	}
	return parsed, diagnostics
}

func parseOperation(path string, node *yaml.Node) (*OperationStage, []Diagnostic) {
	diagnostics := []Diagnostic{}
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, []Diagnostic{diag("PROCEDURE_SHAPE_INVALID", path, node, "operation must be a mapping")}
	}
	stage := &OperationStage{Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "operation keys must be strings"))
			continue
		}
		switch key.Value {
		case "capability":
			if capability, ok := scalarString(value); ok {
				stage.Capability = capability
			} else {
				diagnostics = append(diagnostics, diag("CAPABILITY_NOT_GRANTED", path, value, "operation.capability must be a non-empty Capability id"))
			}
		case "script":
			if script, ok := scalarString(value); ok {
				stage.Script = script
			} else {
				diagnostics = append(diagnostics, diag("SCRIPT_CONTRACT_INVALID", path, value, "operation.script must be a non-empty Script id"))
			}
		case "arguments":
			if value == nil || value.Kind != yaml.MappingNode {
				diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, value, "operation.arguments must be a mapping"))
			}
			stage.Arguments = value
		case "routes":
			stage.Routes = append(stage.Routes, parseRoutes(path, value, &diagnostics)...)
		default:
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported operation field: "+key.Value))
		}
	}
	if (stage.Capability == "") == (stage.Script == "") {
		diagnostics = append(diagnostics, diag("PROCEDURE_SHAPE_INVALID", path, node, "operation must declare exactly one of capability or script"))
	}
	if stage.Arguments == nil {
		diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, node, "operation.arguments is required"))
	}
	return stage, diagnostics
}

func parseObservation(path string, node *yaml.Node) (*ObservationStage, []Diagnostic) {
	diagnostics := []Diagnostic{}
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, []Diagnostic{diag("PROCEDURE_SHAPE_INVALID", path, node, "observation must be a mapping")}
	}
	stage := &ObservationStage{Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "observation keys must be strings"))
			continue
		}
		switch key.Value {
		case "capability":
			if capability, ok := scalarString(value); ok {
				stage.Capability = capability
			} else {
				diagnostics = append(diagnostics, diag("CAPABILITY_NOT_GRANTED", path, value, "observation.capability must be a non-empty Capability id"))
			}
		case "arguments":
			if value == nil || value.Kind != yaml.MappingNode {
				diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, value, "observation.arguments must be a mapping"))
			}
			stage.Arguments = value
		case "routes":
			stage.Routes = append(stage.Routes, parseRoutes(path, value, &diagnostics)...)
		default:
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported observation field: "+key.Value))
		}
	}
	if stage.Capability == "" {
		diagnostics = append(diagnostics, diag("CAPABILITY_NOT_GRANTED", path, node, "observation.capability is required"))
	}
	if stage.Arguments == nil {
		diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, node, "observation.arguments is required"))
	}
	return stage, diagnostics
}

func parsePredicateStage(path, kind string, node *yaml.Node) (*PredicateStage, []Diagnostic) {
	diagnostics := []Diagnostic{}
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, []Diagnostic{diag("PREDICATE_GROUP_INVALID", path, node, kind+" must be a mapping")}
	}
	stage := &PredicateStage{Kind: kind, Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, kind+" keys must be strings"))
			continue
		}
		switch key.Value {
		case "predicates":
			if value == nil || value.Kind != yaml.SequenceNode || len(value.Content) == 0 {
				diagnostics = append(diagnostics, diag("PREDICATE_GROUP_INVALID", path, value, kind+".predicates must be a non-empty list"))
				continue
			}
			for _, callNode := range value.Content {
				call, callDiagnostics := parsePredicateCall(path, callNode)
				diagnostics = append(diagnostics, callDiagnostics...)
				if call != nil {
					stage.Predicates = append(stage.Predicates, *call)
				}
			}
		case "routes":
			stage.Routes = append(stage.Routes, parseRoutes(path, value, &diagnostics)...)
		default:
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported "+kind+" field: "+key.Value))
		}
	}
	if len(stage.Predicates) == 0 {
		diagnostics = append(diagnostics, diag("PREDICATE_GROUP_INVALID", path, node, kind+".predicates is required"))
	}
	return stage, diagnostics
}

func parsePredicateCall(path string, node *yaml.Node) (*PredicateCall, []Diagnostic) {
	diagnostics := []Diagnostic{}
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, []Diagnostic{diag("PREDICATE_CALL_ARGUMENT_INVALID", path, node, "predicate call must be a mapping")}
	}
	call := &PredicateCall{Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	hasArguments := false
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "predicate call keys must be strings"))
			continue
		}
		switch key.Value {
		case "predicate":
			if predicate, ok := scalarString(value); ok {
				call.Predicate = predicate
			} else {
				diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, value, "predicate must be a non-empty id"))
			}
		case "arguments":
			if value == nil || value.Kind != yaml.SequenceNode {
				diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, value, "predicate arguments must be a list"))
				continue
			}
			hasArguments = true
			call.Arguments = value.Content
		default:
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported predicate call field: "+key.Value))
		}
	}
	if call.Predicate == "" {
		diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, node, "predicate call must name a predicate"))
	}
	if !hasArguments {
		diagnostics = append(diagnostics, diag("PREDICATE_CALL_ARGUMENT_INVALID", path, node, "predicate call must declare arguments"))
	}
	return call, diagnostics
}

func parseRoutes(path string, node *yaml.Node, diagnostics *[]Diagnostic) []Route {
	routes := []Route{}
	if node == nil || node.Kind != yaml.MappingNode {
		*diagnostics = append(*diagnostics, diag("ROUTE_INVALID", path, node, "routes must be a mapping"))
		return routes
	}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		outcome, ok := scalarString(key)
		target, targetOK := scalarString(value)
		if !ok || !targetOK {
			*diagnostics = append(*diagnostics, diag("ROUTE_INVALID", path, key, "route outcome and target must be non-empty strings"))
			continue
		}
		routes = append(routes, Route{Outcome: outcome, Target: target, Ref: Ref{Node: value, Path: path, Line: value.Line, Column: value.Column}})
	}
	return routes
}

// ParsePredicates parses and structurally validates one predicates.yaml.
func ParsePredicates(path string, data []byte) (*PredicateSet, []Diagnostic) {
	diagnostics := []Diagnostic{}
	root, err := yaml.Parse(data)
	if err != nil {
		line, column := yaml.ParseErrorLocation(err)
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "YAML_PARSE_ERROR", Path: path, Line: line, Column: column, Message: err.Error()})
		return nil, diagnostics
	}
	set := &PredicateSet{Path: path, Raw: root}
	for _, entry := range mappingEntries(root) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "PredicateSet keys must be strings"))
			continue
		}
		if key.Value != "predicates" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported PredicateSet field: "+key.Value))
			continue
		}
		if value == nil || value.Kind != yaml.MappingNode {
			diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, value, "predicates must be a mapping"))
			continue
		}
		for index := 0; index+1 < len(value.Content); index += 2 {
			idNode, definition := unalias(value.Content[index]), unalias(value.Content[index+1])
			id, ok := scalarString(idNode)
			if !ok {
				diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, idNode, "Predicate id must be a non-empty string"))
				continue
			}
			parsed, definitionDiagnostics := parsePredicateDefinition(path, id, definition)
			diagnostics = append(diagnostics, definitionDiagnostics...)
			if parsed != nil {
				set.Definitions = append(set.Definitions, parsed)
			}
		}
	}
	diagnostics = append(diagnostics, validatePredicateEvidence(set, path)...)
	sortDiagnostics(diagnostics)
	return set, diagnostics
}

// validatePredicateEvidence enforces the CA-SL 1.6.0 §8.1 / published
// predicates.schema.json Evidence shape: one closed `evidence` object with a
// `requires` map, each value a non-empty list of non-empty guarantee strings,
// and every `requires` key naming a declared Predicate parameter. Guarantee
// ownership/linkage against dependency exports is a separate pass.
func validatePredicateEvidence(set *PredicateSet, path string) []Diagnostic {
	diagnostics := []Diagnostic{}
	if set == nil {
		return diagnostics
	}
	for _, definition := range set.Definitions {
		if definition.Evidence == nil {
			continue
		}
		parameters := map[string]bool{}
		for _, parameter := range definition.Params {
			parameters[parameter.Name] = true
		}
		seenRequires := false
		for _, entry := range mappingEntries(definition.Evidence) {
			key, ok := scalarString(entry[0])
			if !ok || key != "requires" {
				diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, entry[0], "Unsupported evidence field: "+key))
				continue
			}
			seenRequires = true
			requires := entry[1]
			if requires == nil || requires.Kind != yaml.MappingNode {
				diagnostics = append(diagnostics, diag("PREDICATE_EVIDENCE_REQUIRED", path, requires, "evidence.requires must be a mapping"))
				continue
			}
			for _, requirement := range mappingEntries(requires) {
				name, ok := scalarString(requirement[0])
				if !ok || name == "" {
					diagnostics = append(diagnostics, diag("EVIDENCE_GUARANTEE_LINK_INVALID", path, requirement[0], "evidence.requires key must be a Predicate parameter name"))
					continue
				}
				if !parameters[name] {
					diagnostics = append(diagnostics, diag("EVIDENCE_GUARANTEE_LINK_INVALID", path, requirement[0],
						"evidence.requires references an undeclared Predicate parameter: "+name))
				}
				values := requirement[1]
				if values == nil || values.Kind != yaml.SequenceNode || len(values.Content) == 0 {
					diagnostics = append(diagnostics, diag("PREDICATE_EVIDENCE_UNSATISFIABLE", path, requirement[1],
						"evidence.requires."+name+" must be a non-empty guarantee list"))
					continue
				}
				seenGuarantees := map[string]bool{}
				for _, item := range values.Content {
					guarantee, ok := scalarString(item)
					if !ok || guarantee == "" {
						diagnostics = append(diagnostics, diag("PREDICATE_EVIDENCE_UNSATISFIABLE", path, item,
							"evidence guarantee reference must be a non-empty string"))
						continue
					}
					if seenGuarantees[guarantee] {
						diagnostics = append(diagnostics, diag("EVIDENCE_GUARANTEE_LINK_INVALID", path, item,
							"duplicate evidence guarantee reference: "+guarantee))
						continue
					}
					seenGuarantees[guarantee] = true
					definition.EvidenceRequirements = append(definition.EvidenceRequirements, EvidenceRequirement{
						Parameter: name, Guarantee: guarantee,
						Ref: Ref{Node: item, Path: path, Line: item.Line, Column: item.Column},
					})
				}
			}
		}
		if !seenRequires {
			diagnostics = append(diagnostics, diag("PREDICATE_EVIDENCE_REQUIRED", path, definition.Evidence, "evidence requires a `requires` mapping"))
		}
	}
	return diagnostics
}

func parsePredicateDefinition(path, id string, node *yaml.Node) (*PredicateDef, []Diagnostic) {
	diagnostics := []Diagnostic{}
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, []Diagnostic{diag("PREDICATE_SHAPE_INVALID", path, node, "predicate definition must be a mapping")}
	}
	definition := &PredicateDef{ID: id, Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "predicate keys must be strings"))
			continue
		}
		switch key.Value {
		case "parameters":
			if value == nil || value.Kind != yaml.SequenceNode || len(value.Content) == 0 {
				diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, value, "predicate.parameters must be a non-empty list"))
				continue
			}
			for _, parameterNode := range value.Content {
				entries := mappingEntries(parameterNode)
				if len(entries) != 1 {
					diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, parameterNode, "each parameter must be a single name: type entry"))
					continue
				}
				// CA-SL 1.6.0 §6.1 / §8.1: ParameterDeclaration is
				// map(ParameterName: PrimitiveType | SchemaReference), i.e. the
				// parameter name is the key and the type is the value.
				name, nameOK := scalarString(entries[0][0])
				parameterType, typeOK := scalarString(entries[0][1])
				if !nameOK || !typeOK {
					diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, parameterNode, "parameter name and type must be non-empty strings"))
					continue
				}
				if name == "evidence" {
					diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, parameterNode, "`evidence` is the reserved Host-injected Predicate namespace and cannot be a business parameter"))
					continue
				}
				for _, existing := range definition.Params {
					if existing.Name == name {
						diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, parameterNode, "duplicate Predicate parameter name: "+name))
					}
				}
				definition.Params = append(definition.Params, Parameter{Name: name, Type: parameterType, Ref: Ref{Node: parameterNode, Path: path, Line: parameterNode.Line, Column: parameterNode.Column}})
			}
		case "evidence":
			if value == nil || value.Kind != yaml.MappingNode {
				diagnostics = append(diagnostics, diag("PREDICATE_EVIDENCE_REQUIRED", path, value, "predicate.evidence must be a mapping"))
				continue
			}
			definition.Evidence = value
		case "evaluator":
			if value == nil || value.Kind != yaml.MappingNode {
				diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, value, "predicate.evaluator must be a mapping"))
				continue
			}
			for _, evaluatorEntry := range mappingEntries(value) {
				evaluatorKey, evaluatorValue := evaluatorEntry[0], evaluatorEntry[1]
				if evaluatorKey == nil {
					continue
				}
				switch evaluatorKey.Value {
				case "type":
					definition.Evaluator, _ = scalarString(evaluatorValue)
				case "expression", "script":
					definition.Body, _ = scalarString(evaluatorValue)
				default:
					diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, evaluatorKey, "Unsupported evaluator field: "+evaluatorKey.Value))
				}
			}
			if definition.Evaluator != "cel" && definition.Evaluator != "script" {
				diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, value, "evaluator.type must be cel or script"))
			}
			if definition.Body == "" {
				diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, value, "evaluator must declare expression or script"))
			}
		default:
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported predicate field: "+key.Value))
		}
	}
	if len(definition.Params) == 0 {
		diagnostics = append(diagnostics, diag("PREDICATE_SHAPE_INVALID", path, node, "predicate.parameters is required"))
	}
	return definition, diagnostics
}
