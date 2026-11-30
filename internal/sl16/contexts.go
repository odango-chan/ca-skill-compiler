package sl16

// Context -> dependency Schema Export binding.
//
// Contract.contexts is the only author entry that may bring a Host Context
// Schema-only Interface Package into the dependency closure. A Context must
// reference an exact Schema export of an already declared dependency alias; the
// same Schema may not be declared twice, and Procedure.inputs must bind an
// exact context SourcePath that exists in the exported Schema.
//
// A Schema-only Package (zero Capability and zero Callable exports) is a legal
// context dependency. No synthetic Capability or Callable is ever created.

import (
	"sort"
	"strconv"
	"strings"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// ContextBinding is one resolved Context name to exact Schema export binding.
type ContextBinding struct {
	Name            string
	DependencyID    string
	StablePackageID string
	SchemaID        string
	Dialect         string
	SchemaPath      string
}

func linkContexts(skill *CheckedSkill, resolved []resolvedSnapshot) ([]ContextBinding, map[string]map[string]bool, []Diagnostic) {
	diagnostics := []Diagnostic{}
	schemaRefs := map[string]map[string]bool{}
	if skill == nil || skill.Contract == nil || len(skill.Contract.Contexts) == 0 {
		return []ContextBinding{}, schemaRefs, diagnostics
	}
	declared := map[string]bool{}
	for _, dependency := range skill.Contract.Dependencies {
		declared[dependency.Alias] = true
	}
	byAlias := map[string]resolvedSnapshot{}
	for _, candidate := range resolved {
		byAlias[candidate.snapshot.Alias] = candidate
	}

	ordered := append([]Context(nil), skill.Contract.Contexts...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Name < ordered[j].Name })

	bindings := []ContextBinding{}
	names := map[string]bool{}
	schemaIDs := map[string]bool{}
	for _, context := range ordered {
		if !celIdentifier.MatchString(context.Name) {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_MISMATCH", context, skill.Contract.Path,
				"Context name must be a CEL identifier: "+context.Name))
			continue
		}
		if names[context.Name] {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_MISMATCH", context, skill.Contract.Path,
				"Context name is declared more than once: "+context.Name))
			continue
		}
		names[context.Name] = true
		if schemaIDs[context.SchemaID] {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_MISMATCH", context, skill.Contract.Path,
				"the same Context Schema is declared more than once: "+context.SchemaID))
			continue
		}
		if !declared[context.Alias] {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_UNDECLARED", context, skill.Contract.Path,
				"Context references an undeclared dependency alias: "+context.Alias))
			continue
		}
		candidate, ok := byAlias[context.Alias]
		if !ok {
			// resolveSnapshots already reports DEPENDENCY_SNAPSHOT_MISSING for a
			// declared alias without a snapshot; do not duplicate the root cause.
			continue
		}
		export, ok := schemaExport(*candidate.manifest, context.SchemaID)
		if !ok {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_MISMATCH", context, candidate.snapshot.InterfacePackagePath,
				"Context Schema id is not exported by the declared dependency: "+context.SchemaID))
			continue
		}
		if export.Dialect != "g4" && export.Dialect != "openapi-3.0" {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_MISMATCH", context, candidate.snapshot.InterfacePackagePath,
				"Context Schema dialect is unsupported: "+export.Dialect))
			continue
		}
		if _, ok := candidate.snapshot.Files[export.Path]; !ok {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_MISMATCH", context, candidate.snapshot.InterfacePackagePath,
				"Context Schema export file is absent from the snapshot: "+export.Path))
			continue
		}
		schemaIDs[context.SchemaID] = true
		bindings = append(bindings, ContextBinding{
			Name: context.Name, DependencyID: context.Alias,
			StablePackageID: candidate.snapshot.StablePackageID,
			SchemaID:        context.SchemaID, Dialect: export.Dialect, SchemaPath: export.Path,
		})
	}

	bindingsByName := map[string]ContextBinding{}
	indexes := map[string]*snapshotSchemaIndex{}
	for _, binding := range bindings {
		bindingsByName[binding.Name] = binding
		index, ok := indexes[binding.DependencyID]
		if !ok {
			candidate := byAlias[binding.DependencyID]
			index = newSnapshotSchemaIndex(candidate.snapshot)
			indexes[binding.DependencyID] = index
		}
		closure, problem := index.schemaClosure(binding.SchemaPath)
		if problem != "" {
			diagnostics = append(diagnostics, contextDiagnostic("CONTEXT_SCHEMA_MISMATCH", contextForName(skill, binding.Name), candidatePath(byAlias, binding.DependencyID), problem))
			continue
		}
		if schemaRefs[binding.DependencyID] == nil {
			schemaRefs[binding.DependencyID] = map[string]bool{}
		}
		for id := range closure {
			schemaRefs[binding.DependencyID][id] = true
		}
	}
	for _, input := range inputsOf(skill) {
		name, rest, ok := splitContextSource(input.Source)
		if !ok {
			continue
		}
		binding, ok := bindingsByName[name]
		if !ok {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SOURCE_PATH_INVALID",
				Path: input.Ref.Path, Line: input.Ref.Line, Column: input.Ref.Column,
				Message: "Procedure input source does not bind a declared Context: " + input.Source,
			})
			continue
		}
		index, ok := indexes[binding.DependencyID]
		if !ok {
			candidate := byAlias[binding.DependencyID]
			index = newSnapshotSchemaIndex(candidate.snapshot)
			indexes[binding.DependencyID] = index
		}
		if problem := validateContextSourcePath(index, binding, rest); problem != "" {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SOURCE_PATH_INVALID",
				Path: input.Ref.Path, Line: input.Ref.Line, Column: input.Ref.Column, Message: problem,
			})
		}
	}
	return bindings, schemaRefs, sortedDiagnostics(diagnostics)
}

func contextForName(skill *CheckedSkill, name string) Context {
	for _, context := range skill.Contract.Contexts {
		if context.Name == name {
			return context
		}
	}
	return Context{Name: name}
}

func candidatePath(byAlias map[string]resolvedSnapshot, alias string) string {
	candidate := byAlias[alias]
	return candidate.snapshot.InterfacePackagePath
}

func contextDiagnostic(code string, context Context, path string, message string) Diagnostic {
	return Diagnostic{
		Severity: "error", Phase: "C_STATIC", Code: code,
		Path: path, Line: context.Ref.Line, Column: context.Ref.Column, Message: message,
	}
}

func inputsOf(skill *CheckedSkill) []Input {
	if skill == nil || skill.Procedure == nil {
		return nil
	}
	return skill.Procedure.Inputs
}

func splitContextSource(source string) (string, string, bool) {
	if !strings.HasPrefix(source, "context.") {
		return "", "", false
	}
	rest := strings.TrimPrefix(source, "context.")
	if rest == "" {
		return "", "", false
	}
	name, tail, found := strings.Cut(rest, ".")
	if name == "" {
		return "", "", false
	}
	if !found {
		return name, "", true
	}
	if tail == "" || strings.HasSuffix(tail, ".") || strings.Contains(tail, "..") {
		return "", "", false
	}
	return name, tail, true
}

func schemaExport(manifest api2.InterfacePackage, schemaID string) (api2.Export, bool) {
	for _, export := range manifest.Exports {
		if export.Kind == "schema" && export.ID == schemaID {
			return export, true
		}
	}
	return api2.Export{}, false
}

// validateContextSourcePath walks context.<name>.<path> through the exported
// Schema. Local $refs are followed inside the same immutable snapshot; an
// unresolved reference, a non-object hop or a missing property fails closed.
func validateContextSourcePath(index *snapshotSchemaIndex, binding ContextBinding, rest string) string {
	root, ok := index.rootByPath(binding.SchemaPath)
	if !ok {
		return "Context Schema export cannot be parsed: " + binding.SchemaPath
	}
	node, currentPath := root, binding.SchemaPath
	if rest == "" {
		return ""
	}
	for _, segment := range strings.Split(rest, ".") {
		if segment == "" || strings.ContainsAny(segment, "[]()") || !celIdentifier.MatchString(segment) {
			return "Context SourcePath segment is not a CEL field identifier: " + segment
		}
		var problem string
		node, currentPath, problem = index.deref(node, currentPath)
		if problem != "" {
			return problem
		}
		properties := child(node, "properties")
		next := child(properties, segment)
		if next == nil {
			return "Context SourcePath does not exist in Schema " + binding.SchemaID + ": " + segment
		}
		node = next
	}
	return ""
}

type snapshotSchemaIndex struct {
	roots    map[string]*yaml.Node
	byID     map[string]*yaml.Node
	idPath   map[string]string
	parseErr map[string]string
}

func newSnapshotSchemaIndex(snapshot Snapshot) *snapshotSchemaIndex {
	index := &snapshotSchemaIndex{
		roots: map[string]*yaml.Node{},
		byID:  map[string]*yaml.Node{}, idPath: map[string]string{}, parseErr: map[string]string{},
	}
	paths := make([]string, 0, len(snapshot.Files))
	for path := range snapshot.Files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		root, err := yaml.Parse(snapshot.Files[path])
		if err != nil {
			index.parseErr[path] = err.Error()
			continue
		}
		index.roots[path] = root
		if id := annotation(root, "$id"); id != "" {
			if _, exists := index.byID[id]; exists {
				index.parseErr[path] = "duplicate Schema $id in the Context dependency snapshot: " + id
				continue
			}
			index.byID[id] = root
			index.idPath[id] = path
		}
	}
	return index
}

func (i *snapshotSchemaIndex) rootByPath(path string) (*yaml.Node, bool) {
	if _, failed := i.parseErr[path]; failed {
		return nil, false
	}
	root, ok := i.roots[path]
	return root, ok
}

// schemaClosure collects the exported Schema ids reachable from one Context
// Schema export. $ref edges are followed inside the immutable snapshot; an
// unresolved reference or a cycle fails the Context closed instead of producing
// a partial Schema dependency closure.
func (i *snapshotSchemaIndex) schemaClosure(rootPath string) (map[string]bool, string) {
	result := map[string]bool{}
	visiting := map[*yaml.Node]bool{}
	var walk func(node *yaml.Node, currentPath string) string
	walk = func(node *yaml.Node, currentPath string) string {
		resolved, resolvedPath, problem := i.deref(node, currentPath)
		if problem != "" {
			return problem
		}
		if visiting[resolved] {
			return "Context Schema reference cycle at " + resolvedPath
		}
		visiting[resolved] = true
		defer delete(visiting, resolved)
		if id := annotation(resolved, "$id"); id != "" {
			result[id] = true
		}
		properties := child(resolved, "properties")
		if properties != nil && properties.Kind == yaml.MappingNode {
			for _, entry := range mappingEntries(properties) {
				if problem := walk(entry[1], resolvedPath); problem != "" {
					return problem
				}
			}
		}
		for _, key := range []string{"items", "additionalProperties", "not"} {
			value := child(resolved, key)
			if value == nil {
				continue
			}
			switch value.Kind {
			case yaml.MappingNode:
				if problem := walk(value, resolvedPath); problem != "" {
					return problem
				}
			case yaml.SequenceNode:
				for _, item := range value.Content {
					if problem := walk(item, resolvedPath); problem != "" {
						return problem
					}
				}
			}
		}
		for _, key := range []string{"allOf", "anyOf", "oneOf"} {
			value := child(resolved, key)
			if value == nil || value.Kind != yaml.SequenceNode {
				continue
			}
			for _, item := range value.Content {
				if problem := walk(item, resolvedPath); problem != "" {
					return problem
				}
			}
		}
		return ""
	}
	if problem := walk(i.roots[rootPath], rootPath); problem != "" {
		return nil, problem
	}
	return result, ""
}

func (i *snapshotSchemaIndex) deref(node *yaml.Node, currentPath string) (*yaml.Node, string, string) {
	seen := map[*yaml.Node]bool{}
	for {
		node = unalias(node)
		if node == nil {
			return nil, currentPath, "Context Schema node is empty"
		}
		refNode := child(node, "$ref")
		if refNode == nil {
			return node, currentPath, ""
		}
		reference, ok := scalarString(refNode)
		if !ok {
			return nil, currentPath, "Context Schema $ref must be a non-empty string"
		}
		switch {
		case reference == "#":
			return nil, currentPath, "Context Schema self reference is a cycle: " + currentPath
		case strings.HasPrefix(reference, "#/"):
			root, ok := i.rootByPath(currentPath)
			if !ok {
				return nil, currentPath, "Context Schema pointer root cannot be parsed: " + currentPath
			}
			target, problem := jsonPointer(root, strings.TrimPrefix(reference, "#/"))
			if problem != "" {
				return nil, currentPath, problem
			}
			if seen[target] {
				return nil, currentPath, "Context Schema reference cycle: " + reference
			}
			seen[target] = true
			node = target
		default:
			target, targetPath, problem := i.resolveTarget(currentPath, reference)
			if problem != "" {
				return nil, currentPath, problem
			}
			if seen[target] {
				return nil, currentPath, "Context Schema reference cycle: " + reference
			}
			seen[target] = true
			node, currentPath = target, targetPath
		}
	}
}

func (i *snapshotSchemaIndex) resolveTarget(fromPath, reference string) (*yaml.Node, string, string) {
	if root, ok := i.byID[reference]; ok {
		return root, i.idPath[reference], ""
	}
	trimmed := strings.TrimSuffix(reference, "#")
	base := ""
	if index := strings.LastIndex(fromPath, "/"); index >= 0 {
		base = fromPath[:index+1]
	}
	candidate := base + trimmed
	for strings.Contains(candidate, "/../") {
		candidate = strings.Replace(candidate, "/../", "/", 1)
	}
	if root, ok := i.roots[candidate]; ok {
		return root, candidate, ""
	}
	return nil, "", "Context Schema reference does not resolve inside the snapshot: " + reference
}

func jsonPointer(root *yaml.Node, pointer string) (*yaml.Node, string) {
	node := unalias(root)
	for _, raw := range strings.Split(pointer, "/") {
		segment := strings.ReplaceAll(strings.ReplaceAll(raw, "~1", "/"), "~0", "~")
		switch node.Kind {
		case yaml.MappingNode:
			node = unalias(child(node, segment))
		case yaml.SequenceNode:
			position, err := strconv.Atoi(segment)
			if err != nil {
				return nil, "Context Schema pointer index is invalid: " + segment
			}
			if position < 0 || position >= len(node.Content) {
				return nil, "Context Schema pointer index is out of range: " + segment
			}
			node = unalias(node.Content[position])
		default:
			return nil, "Context Schema pointer traverses a non-container node: " + segment
		}
		if node == nil {
			return nil, "Context Schema pointer does not resolve: " + pointer
		}
	}
	return node, ""
}
