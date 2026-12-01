package sl16

// CA-SL 1.6.0 local G.4 Request Schema validation and reference closure.
//
// Rules are taken verbatim from the published language spec section 12 and the
// author-profile.json "schema.local" block: a closed finite JSON Schema
// subset, object nodes closed with additionalProperties:false, type either a
// single scalar or exactly [T, "null"], single-schema items, local references
// resolving to an exact local Schema and rejecting cycles.
//
// External OpenAPI 3.0 references are a different dialect and are gated on the
// SR-031 Source Bundle. They are detected and rejected here with an explicit
// diagnostic rather than being silently treated as G.4.

import (
	"strings"

	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// LocalSchema is one resolved local G.4 schema resource.
type LocalSchema struct {
	Path   string
	ID     string
	Raw    *yaml.Node
	Source string // "root" or "$ref"
}

// RequestSchemaClosure is the validated requestSchema root for one Skill. It is
// either a local G.4 closure or an external OpenAPI 3.0 root alias. An external
// closure has no local Root/Resources and carries the exact export reference;
// LinkCapabilities resolves it against the pinned dependency snapshot.
type RequestSchemaClosure struct {
	SkillName string
	SourceRef string
	Dialect   string // "g4" or "openapi-3.0"
	Root      *LocalSchema
	Resources []*LocalSchema // sorted, excludes the root
	External  *ExternalRequestSchema
}

var g4Annotations = map[string]bool{
	"$schema": true, "$id": true, "title": true, "description": true, "default": true, "examples": true,
}

var g4Assertions = map[string]bool{
	"$ref": true, "type": true, "properties": true, "required": true, "additionalProperties": true,
	"items": true, "minItems": true, "maxItems": true, "minLength": true, "maxLength": true,
	"minimum": true, "maximum": true, "exclusiveMinimum": true, "exclusiveMaximum": true,
	"enum": true, "const": true,
}

var g4Forbidden = map[string]bool{
	"$defs": true, "definitions": true, "allOf": true, "anyOf": true, "oneOf": true, "not": true,
	"if": true, "then": true, "else": true, "pattern": true, "patternProperties": true,
	"unevaluatedProperties": true, "contains": true, "prefixItems": true, "format": true,
	"dynamicRef": true, "dynamicAnchor": true, "$anchor": true, "propertyNames": true,
	"dependentRequired": true, "dependentSchemas": true, "minProperties": true, "maxProperties": true,
	"uniqueItems": true, "multipleOf": true,
}

var g4Types = map[string]bool{
	"string": true, "integer": true, "number": true, "boolean": true,
	"object": true, "array": true, "null": true,
}

type g4Validator struct {
	skillName string
	files     map[string][]byte
	byID      map[string]*LocalSchema
	byPath    map[string]*LocalSchema
	stack     map[string]bool
	visited   map[string]bool
	order     []*LocalSchema
}

// ValidateLocalRequestSchema validates one Skill requestSchema entry and its
// reachable local G.4 closure.
func ValidateLocalRequestSchema(skillName, sourceRef string, files map[string][]byte) (*RequestSchemaClosure, []Diagnostic) {
	diagnostics := []Diagnostic{}
	entryPath := "skills/" + skillName + "/" + sourceRef
	data, ok := files[entryPath]
	if !ok {
		return nil, []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "REQUEST_SCHEMA_MISSING",
			Path: entryPath, Message: "requestSchema entry file does not exist in the Skill package",
		}}
	}
	root, err := yaml.Parse(data)
	if err != nil {
		line, column := yaml.ParseErrorLocation(err)
		return nil, []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "REQUEST_SCHEMA_INVALID",
			Path: entryPath, Line: line, Column: column, Message: err.Error(),
		}}
	}
	if root == nil || root.Kind != yaml.MappingNode {
		return nil, []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "REQUEST_SCHEMA_INVALID",
			Path: entryPath, Message: "requestSchema root must be a JSON Schema object",
		}}
	}
	if isExternalOAS3Alias(root) {
		// A pure OAS3 root alias is parsed and linked separately; the local G.4
		// validator must not misclassify it as a local Schema.
		return nil, []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID",
			Path: entryPath, Line: root.Line, Column: root.Column,
			Message: "external OpenAPI 3.0 requestSchema root must be handled by the external Schema link pass",
		}}
	}

	validator := &g4Validator{
		skillName: skillName, files: files,
		byID: map[string]*LocalSchema{}, byPath: map[string]*LocalSchema{},
		stack: map[string]bool{}, visited: map[string]bool{},
	}
	validator.indexLocalSchemas(&diagnostics)

	rootSchema := &LocalSchema{Path: entryPath, Raw: root, Source: "root"}
	if id := annotation(root, "$id"); id != "" {
		rootSchema.ID = id
	}
	validator.visited[entryPath] = true
	validator.validateNode(entryPath, root, true, &diagnostics)

	closure := &RequestSchemaClosure{SkillName: skillName, SourceRef: sourceRef, Dialect: "g4", Root: rootSchema}
	for _, resource := range validator.order {
		if resource.Path != entryPath {
			closure.Resources = append(closure.Resources, resource)
		}
	}
	sortDiagnostics(diagnostics)
	return closure, diagnostics
}

func isExternalOAS3Alias(root *yaml.Node) bool {
	entries := mappingEntries(root)
	if len(entries) != 1 {
		return false
	}
	key, value := entries[0][0], entries[0][1]
	if key == nil || key.Value != "$ref" {
		return false
	}
	reference, ok := scalarString(value)
	if !ok {
		return false
	}
	return !strings.HasPrefix(reference, "#") &&
		!strings.HasPrefix(reference, "schemas/") &&
		!strings.HasSuffix(reference, ".schema.yaml")
}

func annotation(node *yaml.Node, name string) string {
	value := child(node, name)
	text, _ := scalarString(value)
	return text
}

func (v *g4Validator) indexLocalSchemas(diagnostics *[]Diagnostic) {
	prefix := "skills/" + v.skillName + "/"
	for path, data := range v.files {
		// Any package-local Schema file may be referenced; the entry file itself
		// is still required to live under schemas/ by Contract.requestSchema.
		if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, ".schema.yaml") {
			continue
		}
		// Unreachable local Schemas are outside the selected closure: a parse
		// failure is reported only if a reachable $ref actually targets the file.
		root, err := yaml.Parse(data)
		if err != nil {
			continue
		}
		schema := &LocalSchema{Path: path, Raw: root, Source: "$ref"}
		if id := annotation(root, "$id"); id != "" {
			schema.ID = id
			if previous, exists := v.byID[id]; exists && previous.Path != path {
				*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "DUPLICATE_ID", Path: path, Message: "duplicate local G.4 $id: " + id})
				continue
			}
			v.byID[id] = schema
		}
		v.byPath[path] = schema
	}
}

func (v *g4Validator) resolveReference(fromPath, reference string) *LocalSchema {
	if strings.HasPrefix(reference, "#") {
		if reference == "#" {
			return v.byPath[fromPath]
		}
		return nil
	}
	if schema, ok := v.byID[reference]; ok {
		return schema
	}
	candidates, err := referenceCandidates(fromPath, "skills/"+v.skillName, reference)
	if err != nil {
		return nil
	}
	for _, candidate := range candidates {
		if schema, ok := v.byPath[candidate]; ok {
			return schema
		}
	}
	return nil
}

func (v *g4Validator) validateNode(path string, node *yaml.Node, isRoot bool, diagnostics *[]Diagnostic) {
	bad := func(n *yaml.Node, message string) {
		line, column := 0, 0
		if n != nil {
			line, column = n.Line, n.Column
		}
		*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: path, Line: line, Column: column, Message: message})
	}
	if node == nil || node.Kind != yaml.MappingNode {
		bad(node, "G.4 schema node must be an object")
		return
	}
	typeName := ""
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			bad(key, "G.4 schema keys must be strings")
			continue
		}
		if g4Forbidden[key.Value] {
			bad(key, "G.4 does not support the "+key.Value+" keyword")
			continue
		}
		if !g4Assertions[key.Value] && !g4Annotations[key.Value] {
			bad(key, "unsupported local G.4 keyword: "+key.Value)
			continue
		}
		switch key.Value {
		case "$ref":
			reference, ok := scalarString(value)
			if !ok {
				bad(value, "$ref must be a string")
				continue
			}
			if strings.HasPrefix(reference, "#") && reference != "#" {
				bad(value, "local G.4 $ref fragments are not supported; reference an exact local Schema $id or package path: "+reference)
				continue
			}
			if hasRefSiblings(node) {
				bad(value, "referenced local G.4 Schema node must not carry assertion keywords beside $ref")
				continue
			}
			target := v.resolveReference(path, reference)
			if target == nil {
				bad(value, "local G.4 reference does not resolve to a package-local Schema: "+reference)
				continue
			}
			if v.stack[target.Path] || target.Path == path {
				bad(value, "local G.4 reference cycle is not allowed: "+reference)
				continue
			}
			v.stack[target.Path] = true
			v.validateNode(target.Path, target.Raw, false, diagnostics)
			delete(v.stack, target.Path)
			if !v.visited[target.Path] {
				v.visited[target.Path] = true
				v.order = append(v.order, target)
			}
		case "type":
			names, ok := g4TypeNames(value)
			if !ok {
				bad(value, "G.4 type must be one scalar type or exactly [T, \"null\"]")
				continue
			}
			for _, name := range names {
				if name != "null" {
					typeName = name
				}
			}
			if typeName == "" && len(names) == 2 {
				bad(value, "G.4 [T, \"null\"] must name a non-null type")
			}
			if typeName == "" && len(names) == 1 {
				typeName = names[0]
			}
		case "properties":
			if value == nil || value.Kind != yaml.MappingNode {
				bad(value, "properties must be a mapping")
				continue
			}
			for _, propertyEntry := range mappingEntries(value) {
				propertyKey, propertyValue := propertyEntry[0], propertyEntry[1]
				name, ok := scalarString(propertyKey)
				if !ok {
					bad(propertyKey, "property name must be a non-empty string")
					continue
				}
				_ = name
				v.validateNode(path, propertyValue, false, diagnostics)
			}
		case "required":
			if value == nil || value.Kind != yaml.SequenceNode {
				bad(value, "required must be a list of property names")
				continue
			}
			seen := map[string]bool{}
			properties := child(node, "properties")
			for _, item := range value.Content {
				name, ok := scalarString(item)
				if !ok {
					bad(item, "required entries must be non-empty strings")
					continue
				}
				if seen[name] {
					bad(item, "required contains a duplicate property: "+name)
					continue
				}
				seen[name] = true
				if child(properties, name) == nil {
					bad(item, "required property is not declared in properties: "+name)
				}
			}
		case "additionalProperties":
			if value == nil || value.Kind != yaml.ScalarNode || value.Tag != "!!bool" {
				bad(value, "G.4 additionalProperties must be true or false")
				continue
			}
			if value.Value == "false" && (typeName == "object" || child(node, "properties") != nil) {
				// closed object: the required shape for SourcePath use
			}
		case "items":
			if value == nil || value.Kind != yaml.MappingNode {
				bad(value, "G.4 items must be a single Schema, not a tuple")
				continue
			}
			v.validateNode(path, value, false, diagnostics)
		case "minItems", "maxItems", "minLength", "maxLength", "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum":
			if value == nil || value.Kind != yaml.ScalarNode || (value.Tag != "!!int" && value.Tag != "!!float") {
				bad(value, key.Value+" must be numeric")
			}
		case "enum":
			if value == nil || value.Kind != yaml.SequenceNode || len(value.Content) == 0 {
				bad(value, "G.4 enum must be a non-empty list")
			}
		case "const":
			if value == nil || value.Kind != yaml.ScalarNode {
				bad(value, "G.4 const must be a scalar")
			}
		case "$id":
			if id, ok := scalarString(value); !ok || id == "" {
				bad(value, "$id must be a non-empty string")
			}
		}
	}

	isObject := typeName == "object" || child(node, "properties") != nil
	if isObject {
		additional := child(node, "additionalProperties")
		if additional == nil || additional.Tag != "!!bool" || additional.Value != "false" {
			bad(node, "local G.4 object must be closed with additionalProperties: false")
		}
	}
	if isRoot && typeName != "object" && child(node, "properties") == nil {
		bad(node, "local G.4 requestSchema root must be an object Schema")
	}
}

func g4TypeNames(node *yaml.Node) ([]string, bool) {
	node = unalias(node)
	if node == nil {
		return nil, false
	}
	if node.Kind == yaml.ScalarNode {
		if node.Tag != "!!str" || !g4Types[node.Value] {
			return nil, false
		}
		return []string{node.Value}, true
	}
	if node.Kind != yaml.SequenceNode || len(node.Content) != 2 {
		return nil, false
	}
	names := []string{}
	for _, item := range node.Content {
		item = unalias(item)
		if item == nil || item.Kind != yaml.ScalarNode || item.Tag != "!!str" || !g4Types[item.Value] {
			return nil, false
		}
		names = append(names, item.Value)
	}
	// The only admitted union is exactly [T, "null"]. [null, T], [null, null],
	// [T, T] and every other order or multiplicity are rejected rather than
	// silently reordered or degraded to T.
	if names[1] != "null" || names[0] == "null" {
		return nil, false
	}
	return names, true
}
