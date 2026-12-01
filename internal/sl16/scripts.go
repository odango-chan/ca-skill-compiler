package sl16

// CA-SL 1.6.0 §8.2 / §8.3 Script Registry and Script contract.
//
// `scripts/manifest.yaml` is the single registry of local Scripts. This file
// parses that registry structurally, validates the referenced local Schemas
// through the same G.4 closure gate as Contract.requestSchema, and binds every
// Procedure `operation.script` / Predicate `evaluator.script` reference to one
// registry entry with the exact required purpose. Procedure arguments are bound
// to the transform inputSchema by the shared argument pass; a Predicate Script's
// inputSchema must describe every declared business parameter plus the reserved
// Host-injected `evidence` projection.
//
// Script execution itself is a Host responsibility: the Compiler proves only
// the static registry, reference, purpose, Schema and argument contract.

import (
	"regexp"
	"sort"
	"strings"

	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

var (
	scriptIDPattern      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)
	scriptEntrypointExpr = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	scriptFilePattern    = regexp.MustCompile(`^scripts/(?:[A-Za-z0-9_.-]+/)*[A-Za-z0-9_.-]+$`)
	scriptSchemaPattern  = regexp.MustCompile(`^schemas/(?:[A-Za-z0-9_.-]+/)*[A-Za-z0-9_.-]+$`)
	topLevelFunction     = regexp.MustCompile(`(?m)^(?:async[ \t]+)?def[ \t]+([A-Za-z_][A-Za-z0-9_]*)[ \t]*\(`)
)

// Script is one checked Script Registry entry.
type Script struct {
	ID           string
	File         string
	Entrypoint   string
	Purpose      string
	InputSchema  string
	OutputSchema string
	Ref          Ref

	InputClosure  *RequestSchemaClosure
	OutputClosure *RequestSchemaClosure
}

// ScriptRegistry is one parsed scripts/manifest.yaml.
type ScriptRegistry struct {
	Path    string
	Raw     *yaml.Node
	Scripts []*Script
	ByID    map[string]*Script
}

var scriptRegistryKeys = map[string]bool{
	"file": true, "entrypoint": true, "purpose": true,
	"inputSchema": true, "outputSchema": true,
}

// ParseScriptRegistry parses and structurally validates scripts/manifest.yaml.
// File existence, Python entrypoint presence and Schema validity are checked by
// validateScriptRegistry because they need the whole Skill package.
func ParseScriptRegistry(path string, data []byte) (*ScriptRegistry, []Diagnostic) {
	diagnostics := []Diagnostic{}
	root, err := yaml.Parse(data)
	if err != nil {
		line, column := yaml.ParseErrorLocation(err)
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "YAML_PARSE_ERROR",
			Path: path, Line: line, Column: column, Message: err.Error(),
		})
		return nil, diagnostics
	}
	if root == nil || root.Kind != yaml.MappingNode {
		return nil, []Diagnostic{diag("SCRIPT_REGISTRY_INVALID", path, root, "scripts/manifest.yaml must be a mapping with one `scripts` key")}
	}
	registry := &ScriptRegistry{Path: path, Raw: root, ByID: map[string]*Script{}}
	scriptsNode := (*yaml.Node)(nil)
	for _, entry := range mappingEntries(root) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" || key.Value != "scripts" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "the only Script Registry root field is `scripts`"))
			continue
		}
		if value == nil || value.Kind != yaml.MappingNode {
			diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, value, "`scripts` must be a mapping of Script ID to entry"))
			continue
		}
		scriptsNode = value
	}
	if scriptsNode == nil {
		diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, root, "Script Registry requires a non-empty `scripts` mapping"))
		return registry, diagnostics
	}
	for _, entry := range mappingEntries(scriptsNode) {
		idNode, definition := entry[0], entry[1]
		id, ok := scalarString(idNode)
		if !ok || !scriptIDPattern.MatchString(id) {
			diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, idNode, "Script ID must be a non-empty stable identifier"))
			continue
		}
		if _, exists := registry.ByID[id]; exists {
			diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, idNode, "duplicate Script ID: "+id))
			continue
		}
		script, scriptDiagnostics := parseScript(path, id, definition)
		diagnostics = append(diagnostics, scriptDiagnostics...)
		if script != nil {
			registry.Scripts = append(registry.Scripts, script)
			registry.ByID[id] = script
		}
	}
	if len(registry.Scripts) == 0 && len(diagnostics) == 0 {
		diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, scriptsNode, "Script Registry must declare at least one Script"))
	}
	sort.SliceStable(registry.Scripts, func(i, j int) bool { return registry.Scripts[i].ID < registry.Scripts[j].ID })
	sortDiagnostics(diagnostics)
	return registry, diagnostics
}

func parseScript(path, id string, node *yaml.Node) (*Script, []Diagnostic) {
	diagnostics := []Diagnostic{}
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, []Diagnostic{diag("SCRIPT_REGISTRY_INVALID", path, node, "Script "+id+" must be a mapping")}
	}
	script := &Script{ID: id, Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	seen := map[string]bool{}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		name, ok := scalarString(key)
		if !ok {
			diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, key, "Script "+id+" field names must be strings"))
			continue
		}
		if !scriptRegistryKeys[name] {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported Script field: "+name))
			continue
		}
		if seen[name] {
			diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, key, "duplicate Script field: "+name))
			continue
		}
		seen[name] = true
		text, ok := scalarString(value)
		if !ok {
			diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, value, "Script "+id+" field "+name+" must be a non-empty string"))
			continue
		}
		switch name {
		case "file":
			if !isLocalScriptPath(text) {
				diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, value, "Script file must be a normalized scripts/*.py Package path"))
				continue
			}
			script.File = text
		case "entrypoint":
			if !scriptEntrypointExpr.MatchString(text) {
				diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, value, "Script entrypoint must be one top-level Python function name"))
				continue
			}
			script.Entrypoint = text
		case "purpose":
			if text != "transform" && text != "predicate" {
				diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, value, "Script purpose must be transform or predicate"))
				continue
			}
			script.Purpose = text
		case "inputSchema":
			if !isLocalScriptSchemaPath(text) {
				diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, value, "Script inputSchema must be a normalized schemas/*.schema.yaml Package path"))
				continue
			}
			script.InputSchema = text
		case "outputSchema":
			if !isLocalScriptSchemaPath(text) {
				diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, value, "Script outputSchema must be a normalized schemas/*.schema.yaml Package path"))
				continue
			}
			script.OutputSchema = text
		}
	}
	for _, required := range []string{"file", "entrypoint", "purpose", "inputSchema"} {
		if !seen[required] {
			diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, node, "Script "+id+" requires field: "+required))
		}
	}
	if script.Purpose == "transform" && !seen["outputSchema"] {
		diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, node, "transform Script "+id+" requires an outputSchema"))
	}
	if script.Purpose == "predicate" && seen["outputSchema"] {
		diagnostics = append(diagnostics, diag("SCRIPT_REGISTRY_INVALID", path, node, "predicate Script "+id+" must not declare outputSchema"))
	}
	sortDiagnostics(diagnostics)
	return script, diagnostics
}

func isLocalScriptPath(value string) bool {
	if !strings.HasPrefix(value, "scripts/") || !strings.HasSuffix(value, ".py") {
		return false
	}
	if strings.Contains(value, "..") || strings.Contains(value, "\\") || strings.Contains(value, "//") || strings.Contains(value, ":") {
		return false
	}
	return scriptFilePattern.MatchString(value)
}

func isLocalScriptSchemaPath(value string) bool {
	if !strings.HasPrefix(value, "schemas/") || !strings.HasSuffix(value, ".schema.yaml") {
		return false
	}
	if strings.Contains(value, "..") || strings.Contains(value, "\\") || strings.Contains(value, "//") || strings.Contains(value, ":") {
		return false
	}
	return scriptSchemaPattern.MatchString(value)
}

// validateScriptRegistry performs the package-dependent Script checks: every
// referenced file and Schema exists, the entrypoint is a real top-level Python
// function, and each local Schema resolves to a complete local G.4 closure.
func validateScriptRegistry(skill *Skill) []Diagnostic {
	diagnostics := []Diagnostic{}
	if skill == nil || skill.Scripts == nil {
		return diagnostics
	}
	base := "skills/" + skill.Name + "/"
	schemaCache := map[string]*RequestSchemaClosure{}
	for _, script := range skill.Scripts.Scripts {
		path := base + script.File
		data, ok := skill.Files[path]
		if !ok {
			diagnostics = append(diagnostics, diag("SCRIPT_CONTRACT_INVALID", script.Ref.Path, script.Ref.Node, "Script file is absent from the Skill Package: "+script.File))
		} else if count := countTopLevelFunctions(data, script.Entrypoint); count != 1 {
			diagnostics = append(diagnostics, diag("SCRIPT_CONTRACT_INVALID", script.Ref.Path, script.Ref.Node,
				"Script entrypoint must resolve to exactly one top-level function in "+script.File+": "+script.Entrypoint))
		}
		script.InputClosure = validateScriptSchema(skill, script.InputSchema, schemaCache, &diagnostics)
		if script.OutputSchema != "" {
			script.OutputClosure = validateScriptSchema(skill, script.OutputSchema, schemaCache, &diagnostics)
		}
	}
	sortDiagnostics(diagnostics)
	return diagnostics
}

func validateScriptSchema(skill *Skill, packagePath string, cache map[string]*RequestSchemaClosure, diagnostics *[]Diagnostic) *RequestSchemaClosure {
	if closure, ok := cache[packagePath]; ok {
		return closure
	}
	fullPath := "skills/" + skill.Name + "/" + packagePath
	if _, ok := skill.Files[fullPath]; !ok {
		*diagnostics = append(*diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCRIPT_CONTRACT_INVALID", Path: fullPath,
			Message: "Script Schema file is absent from the Skill Package: " + packagePath,
		})
		cache[packagePath] = nil
		return nil
	}
	closure, schemaDiagnostics := ValidateLocalRequestSchema(skill.Name, packagePath, skill.Files)
	if len(schemaDiagnostics) > 0 {
		first := schemaDiagnostics[0]
		*diagnostics = append(*diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCRIPT_CONTRACT_INVALID",
			Path: first.Path, Line: first.Line, Column: first.Column,
			Message: "Script Schema " + packagePath + " failed the local G.4 closure gate: " + first.Message,
		})
		cache[packagePath] = nil
		return nil
	}
	cache[packagePath] = closure
	return closure
}

// countTopLevelFunctions counts Python top-level definitions of one name. The
// Compiler does not execute Python; it only rejects a registry entry whose
// entrypoint is not present as a top-level function, which is the static part of
// "exactly one entrypoint" usable without a Python parser.
func countTopLevelFunctions(data []byte, entrypoint string) int {
	count := 0
	for _, match := range topLevelFunction.FindAllStringSubmatch(string(data), -1) {
		if len(match) > 1 && match[1] == entrypoint {
			count++
		}
	}
	return count
}

// validateScriptReferences binds every static Script reference to one registry
// entry with the exact required purpose, and checks the Predicate Script input
// contract. It runs in Check because it needs no dependency snapshot.
func validateScriptReferences(skill *Skill) ([]*Script, []Diagnostic) {
	diagnostics := []Diagnostic{}
	if skill == nil {
		return nil, diagnostics
	}
	referenced := map[string]*Script{}
	reference := func(id, purpose, path string, node *yaml.Node, source string) *Script {
		if skill.Scripts == nil {
			diagnostics = append(diagnostics, diag("SCRIPT_CONTRACT_INVALID", path, node,
				source+" references Script "+id+" but the Skill has no scripts/manifest.yaml"))
			return nil
		}
		script, ok := skill.Scripts.ByID[id]
		if !ok {
			diagnostics = append(diagnostics, diag("SCRIPT_CONTRACT_INVALID", path, node,
				source+" references an undeclared Script: "+id))
			return nil
		}
		if script.Purpose != purpose {
			diagnostics = append(diagnostics, diag("SCRIPT_CONTRACT_INVALID", path, node,
				"Script "+id+" has purpose "+script.Purpose+" but "+source+" requires purpose "+purpose))
			return nil
		}
		referenced[id] = script
		return script
	}

	if skill.Procedure != nil {
		for _, node := range skill.Procedure.Nodes {
			if node.Operation == nil || node.Operation.Script == "" {
				continue
			}
			reference(node.Operation.Script, "transform", skill.Procedure.Path, node.Operation.Ref.Node, "operation.script")
		}
	}
	if skill.Predicates != nil {
		for _, definition := range skill.Predicates.Definitions {
			if definition.Evaluator != "script" {
				continue
			}
			script := reference(definition.Body, "predicate", skill.Predicates.Path, definition.Ref.Node, "predicate.evaluator.script")
			if script != nil {
				diagnostics = append(diagnostics, validatePredicateScriptInput(definition, script, skill.Predicates.Path)...)
			}
		}
	}

	result := make([]*Script, 0, len(referenced))
	for _, script := range referenced {
		result = append(result, script)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	sortDiagnostics(diagnostics)
	return result, diagnostics
}

// validatePredicateScriptInput enforces CA-SL 1.6.0 §8.3: a Predicate Script
// inputSchema describes every declared business parameter plus the reserved
// Host-injected `evidence` projection `{ parameter: { refs: string[] } }`.
func validatePredicateScriptInput(definition *PredicateDef, script *Script, path string) []Diagnostic {
	local := []Diagnostic{}
	if script.InputClosure == nil || script.InputClosure.Root == nil {
		return local
	}
	root := script.InputClosure.Root.Raw
	if typeName, _, ok := schemaNodeType(root); !ok || typeName != "object" {
		return []Diagnostic{diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
			"Predicate Script "+script.ID+" inputSchema root must be an object describing the business parameters and the evidence projection")}
	}
	properties := child(root, "properties")
	required := map[string]bool{}
	for _, name := range requiredNames(root) {
		required[name] = true
	}
	expected := map[string]bool{"evidence": true}
	for _, parameter := range definition.Params {
		expected[parameter.Name] = true
		if child(properties, parameter.Name) == nil {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" inputSchema does not describe parameter: "+parameter.Name))
		} else if parameter.Type == "string" || parameter.Type == "integer" || parameter.Type == "number" || parameter.Type == "boolean" {
			property := child(properties, parameter.Name)
			typeName, _, ok := schemaNodeType(property)
			if !ok || typeName != parameter.Type {
				local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
					"Predicate Script "+script.ID+" inputSchema parameter "+parameter.Name+" must be typed "+parameter.Type))
			}
		}
		if !required[parameter.Name] {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" inputSchema must require parameter: "+parameter.Name))
		}
	}
	for _, entry := range mappingEntries(properties) {
		name, ok := scalarString(entry[0])
		if !ok || !expected[name] {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" inputSchema describes an undeclared business property"))
		}
	}
	evidence := child(properties, "evidence")
	if evidence == nil {
		local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
			"Predicate Script "+script.ID+" inputSchema must describe the reserved evidence projection"))
		return local
	}
	if typeName, _, ok := schemaNodeType(evidence); !ok || typeName != "object" {
		local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
			"Predicate Script "+script.ID+" inputSchema evidence projection must be an object"))
		return local
	}
	if !required["evidence"] {
		local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
			"Predicate Script "+script.ID+" inputSchema must require the evidence projection"))
	}
	evidenceProperties := child(evidence, "properties")
	declaredEvidence := map[string]bool{}
	for _, parameter := range definition.Params {
		declaredEvidence[parameter.Name] = true
		refs := child(evidenceProperties, parameter.Name)
		if refs == nil {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" evidence projection omits parameter: "+parameter.Name))
			continue
		}
		if typeName, _, ok := schemaNodeType(refs); !ok || typeName != "object" {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" evidence projection "+parameter.Name+" must be an object with refs"))
			continue
		}
		if !requiredName(refs, "refs") {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" evidence projection "+parameter.Name+" must require refs"))
		}
		items := child(child(refs, "properties"), "refs")
		if items == nil || !isStringArraySchema(items) {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" evidence projection "+parameter.Name+" must declare refs as a string array"))
		}
	}
	for _, entry := range mappingEntries(evidenceProperties) {
		name, ok := scalarString(entry[0])
		if !ok || !declaredEvidence[name] {
			local = append(local, diag("SCRIPT_CONTRACT_INVALID", path, definition.Ref.Node,
				"Predicate Script "+script.ID+" evidence projection describes an undeclared parameter"))
		}
	}
	return local
}

func requiredName(node *yaml.Node, name string) bool {
	for _, candidate := range requiredNames(node) {
		if candidate == name {
			return true
		}
	}
	return false
}

func isStringArraySchema(node *yaml.Node) bool {
	if typeName, _, ok := schemaNodeType(node); !ok || typeName != "array" {
		return false
	}
	items := child(node, "items")
	if items == nil {
		return false
	}
	typeName, _, ok := schemaNodeType(items)
	return ok && typeName == "string"
}
