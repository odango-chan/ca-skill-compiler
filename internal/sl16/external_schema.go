package sl16

// CA-SL 1.6.0 §12.1 / SR-013 AC-013-06: the Skill-owned requestSchema entry may
// be a pure OpenAPI 3.0 root alias instead of a local G.4 root. The alias names
// an exact Schema export of a declared Schema-only Interface Package:
//
//   schemas/req.schema.yaml:
//     $ref: 3gpp-common::urn:example:3gpp:SmContextCreateData
//
// The Compiler never copies, rewrites or projects the original OAS3 document.
// It validates the export identity, the exact JSON Pointer, the pinned snapshot
// file set and the reachable OAS3 `$ref` closure with OAS 3.0 Schema Object
// semantics. A pure alias is required: the root file has exactly one `$ref` key
// and no sibling Schema keywords.
//
// The author-side `alias::exportId` spelling is a candidate for the formal
// CA-SL / Compiler contract: CA-SL §12.1 explicitly leaves the wire spelling to
// the Compiler Owner and the frozen Golden, so this implementation records it as
// PENDING independent review rather than claiming it is frozen.

import (
	"regexp"
	"sort"
	"strings"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// ExternalRequestSchema is one parsed pure `$ref` requestSchema root alias.
type ExternalRequestSchema struct {
	Alias    string
	ExportID string
	Ref      Ref
}

// ExternalSchemaBinding is the linked external requestSchema root and its exact
// reachable export closure. It is attached to CheckedSkill by LinkCapabilities
// and consumed by artifact assembly.
type ExternalSchemaBinding struct {
	DependencyID    string
	StablePackageID string
	ExportID        string
	SourceFile      string
	Pointer         string
	Resources       []api2.SchemaResource
}

var externalAliasPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// ParseExternalRequestSchema detects a pure OAS3 root alias. It returns
// isExternal=false for a local G.4 root (including a local $ref), so the caller
// keeps using the G.4 validator. A malformed external alias is returned with
// diagnostics and isExternal=true.
func ParseExternalRequestSchema(entryPath string, data []byte) (*ExternalRequestSchema, bool, []Diagnostic) {
	if len(data) == 0 {
		return nil, false, nil
	}
	root, err := yaml.Parse(data)
	if err != nil {
		// The G.4 validator owns the YAML diagnostics for a local root. A file
		// that cannot be parsed cannot be a valid external alias either.
		return nil, false, nil
	}
	if root == nil || root.Kind != yaml.MappingNode {
		return nil, false, nil
	}
	refNode := child(root, "$ref")
	if refNode == nil {
		return nil, false, nil
	}
	reference, ok := scalarString(refNode)
	if !ok {
		return nil, false, nil
	}
	if !strings.Contains(reference, "::") {
		// A local `#`/`schemas/` reference stays a local G.4 root; anything else
		// is an unsupported external spelling and must not be treated as local.
		if strings.HasPrefix(reference, "#") || strings.HasPrefix(reference, "schemas/") {
			return nil, false, nil
		}
		return nil, true, []Diagnostic{diag("SCHEMA_INVALID", entryPath, refNode,
			"external requestSchema must be an exact <alias>::<exportId> reference")}
	}
	if len(mappingEntries(root)) != 1 {
		return nil, true, []Diagnostic{diag("SCHEMA_INVALID", entryPath, root,
			"external OAS3 requestSchema root must contain exactly one $ref and no sibling Schema keywords")}
	}
	alias, exportID, _ := strings.Cut(reference, "::")
	if !externalAliasPattern.MatchString(alias) || exportID == "" || strings.Contains(exportID, "::") {
		return nil, true, []Diagnostic{diag("SCHEMA_INVALID", entryPath, refNode,
			"external requestSchema $ref must be <alias>::<exportId> with a valid alias and non-empty export id")}
	}
	external := &ExternalRequestSchema{
		Alias: alias, ExportID: exportID,
		Ref: Ref{Node: refNode, Path: entryPath, Line: refNode.Line, Column: refNode.Column},
	}
	return external, true, nil
}

// linkExternalRequestSchema resolves the alias to exactly one openapi-3.0 Schema
// export of a declared dependency, validates the pinned OAS3 closure and builds
// the exact dependency projection. It is called from LinkCapabilities where the
// resolved snapshots are available.
func linkExternalRequestSchema(skill *CheckedSkill, resolved []resolvedSnapshot) (*ExternalSchemaBinding, []PackageClosure, []Diagnostic) {
	if skill == nil || skill.RequestSchema == nil || skill.RequestSchema.Dialect != "openapi-3.0" || skill.RequestSchema.External == nil {
		return nil, nil, nil
	}
	external := skill.RequestSchema.External
	diagnostics := []Diagnostic{}
	var selected *resolvedSnapshot
	for index := range resolved {
		if resolved[index].snapshot.Alias == external.Alias {
			selected = &resolved[index]
			break
		}
	}
	if selected == nil {
		return nil, nil, []Diagnostic{diag("DEPENDENCY_SNAPSHOT_MISSING", external.Ref.Path, external.Ref.Node,
			"requestSchema external reference names a dependency alias with no resolved snapshot: "+external.Alias)}
	}
	var export *api2.Export
	for index := range selected.manifest.Exports {
		candidate := &selected.manifest.Exports[index]
		if candidate.Kind == "schema" && candidate.ID == external.ExportID {
			export = candidate
			break
		}
	}
	if export == nil {
		return nil, nil, []Diagnostic{diag("SCHEMA_MISSING", external.Ref.Path, external.Ref.Node,
			"requestSchema external reference names a Schema export that the dependency does not declare: "+external.ExportID)}
	}
	if export.Dialect != "openapi-3.0" {
		return nil, nil, []Diagnostic{diag("SCHEMA_INVALID", external.Ref.Path, external.Ref.Node,
			"requestSchema external reference must target an openapi-3.0 Schema export, got "+export.Dialect)}
	}
	if export.Path == "" || !strings.HasPrefix(export.Pointer, "#/components/schemas/") {
		return nil, nil, []Diagnostic{diag("SCHEMA_INVALID", external.Ref.Path, external.Ref.Node,
			"requestSchema external Schema export must select an exact #/components/schemas pointer")}
	}
	allowed := allowedSnapshotFiles(*selected.manifest, selected.snapshot.InterfacePackagePath)
	index := newSnapshotSchemaIndex(selected.snapshot, selected.manifest.Exports, allowed)
	root, problem := index.exportedRoot(export.Path, export.Pointer)
	if problem != "" || root == nil {
		if problem == "" {
			problem = "the selected OAS3 Schema Object is empty"
		}
		return nil, nil, []Diagnostic{diag("SCHEMA_INVALID", external.Ref.Path, external.Ref.Node,
			"requestSchema external Schema export does not resolve inside the pinned snapshot: "+problem)}
	}
	if problem := validateOAS3Closure(index, root, export.Path, export.Pointer, external.ExportID); problem != "" {
		return nil, nil, []Diagnostic{diag("SCHEMA_INVALID", external.Ref.Path, external.Ref.Node,
			"requestSchema external OAS3 closure is invalid: "+problem)}
	}
	closureIDs, problem := index.schemaClosure(export.Path, export.Pointer, export.ID)
	if problem != "" {
		return nil, nil, []Diagnostic{diag("SCHEMA_INVALID", external.Ref.Path, external.Ref.Node,
			"requestSchema external OAS3 closure cannot be collected: "+problem)}
	}
	closureIDs[export.ID] = true
	ordered := make([]string, 0, len(closureIDs))
	for id := range closureIDs {
		ordered = append(ordered, id)
	}
	sort.Strings(ordered)
	schemaExports := []api2.SchemaExportRef{}
	resources := []api2.SchemaResource{}
	for _, id := range ordered {
		var reached *api2.Export
		for index := range selected.manifest.Exports {
			candidate := &selected.manifest.Exports[index]
			if candidate.Kind == "schema" && candidate.ID == id {
				reached = candidate
				break
			}
		}
		if reached == nil {
			return nil, nil, []Diagnostic{diag("SCHEMA_INVALID", external.Ref.Path, external.Ref.Node,
				"requestSchema external OAS3 closure reaches an undeclared Schema export: "+id)}
		}
		schemaExports = append(schemaExports, api2.SchemaExportRef{ID: reached.ID, Dialect: reached.Dialect})
		resources = append(resources, api2.SchemaResource{
			Dialect: "openapi-3.0", DependencyID: selected.snapshot.Alias,
			SourceFile: reached.Path, Pointer: reached.Pointer,
		})
	}
	binding := &ExternalSchemaBinding{
		DependencyID: selected.snapshot.Alias, StablePackageID: selected.snapshot.StablePackageID,
		ExportID: export.ID, SourceFile: export.Path, Pointer: export.Pointer,
		Resources: resources,
	}
	// An input-typed when over an external root is compiled here, where the
	// pinned snapshot and the exact Schema export are available. The
	// snapshot-less Check pass defers this step to the Build/CheckRequest
	// pipeline. A typing failure fails the Build closed: there is no artifact
	// with an approximated input type.
	if skill.Contract != nil && skill.Contract.When != nil && expressionReferencesInput(skill.Contract.When.Expr) {
		program, whenDiagnostics := CompileOAS3InputWhen(
			skill.Contract.When.Expr, index, root, export.Path, skill.Name, skill.Contract.When.Ref)
		diagnostics = append(diagnostics, whenDiagnostics...)
		if program != nil {
			skill.When = program
		}
	}
	closure := []PackageClosure{{
		Alias: selected.snapshot.Alias, StablePackageID: selected.snapshot.StablePackageID,
		Version: selected.snapshot.Version, Publisher: selected.snapshot.Publisher,
		CallableExports: []api2.CallableExportRef{}, SchemaExports: schemaExports, SchemaOnly: true,
	}}
	return binding, closure, sortedDiagnostics(diagnostics)
}

// oas3SchemaKeywords is the closed OpenAPI 3.0 Schema Object keyword set used by
// this resolver. It includes the OAS3 3.0 constructs the spec requires us to
// preserve; JSON-Schema-2020-only constructs are rejected explicitly.
var oas3SchemaKeywords = map[string]bool{
	"$ref": true, "type": true, "format": true, "title": true, "description": true,
	"default": true, "multipleOf": true, "maximum": true, "exclusiveMaximum": true,
	"minimum": true, "exclusiveMinimum": true, "maxLength": true, "minLength": true,
	"pattern": true, "maxItems": true, "minItems": true, "uniqueItems": true,
	"maxProperties": true, "minProperties": true, "required": true, "enum": true,
	"properties": true, "additionalProperties": true, "items": true, "allOf": true,
	"anyOf": true, "oneOf": true, "not": true, "nullable": true, "discriminator": true,
	"readOnly": true, "writeOnly": true, "xml": true, "externalDocs": true,
	"example": true, "deprecated": true,
}

var oas3ExplicitlyRejected = map[string]bool{
	"$id": true, "$schema": true, "$defs": true, "definitions": true, "if": true,
	"then": true, "else": true, "patternProperties": true, "unevaluatedProperties": true,
	"contains": true, "prefixItems": true, "const": true, "dependentSchemas": true,
	"dependentRequired": true, "$dynamicRef": true, "$dynamicAnchor": true, "$anchor": true,
	"propertyNames": true, "minContains": true, "maxContains": true,
}

var oas3Types = map[string]bool{
	"string": true, "integer": true, "number": true, "boolean": true,
	"object": true, "array": true,
}

var oas3PointerPattern = regexp.MustCompile(`^/components/schemas/[^/]+(?:/.*)?$`)

// validateOAS3Closure walks the selected Schema Object and every reachable
// `$ref`, enforcing OAS 3.0 semantics. Local G.4 rules are deliberately not
// applied here: the external target stays OAS3 and is never projected.
func validateOAS3Closure(index *snapshotSchemaIndex, root *yaml.Node, rootPath, rootPointer, exportID string) string {
	visiting := map[*yaml.Node]bool{}
	var walk func(node *yaml.Node, currentPath string) string
	walk = func(node *yaml.Node, currentPath string) string {
		resolved, resolvedPath, problem := resolveOAS3Node(index, node, currentPath)
		if problem != "" {
			return problem
		}
		if visiting[resolved] {
			return "OAS3 Schema reference cycle at " + resolvedPath
		}
		visiting[resolved] = true
		defer delete(visiting, resolved)
		if resolved.Kind != yaml.MappingNode {
			return "OAS3 Schema Object must be a mapping at " + resolvedPath
		}
		for _, entry := range mappingEntries(resolved) {
			key, value := entry[0], entry[1]
			name, ok := scalarString(key)
			if !ok {
				return "OAS3 Schema keyword must be a string at " + resolvedPath
			}
			if oas3ExplicitlyRejected[name] {
				return "OAS3 Schema keyword is not allowed in 1.6.0 external references: " + name
			}
			if !oas3SchemaKeywords[name] {
				return "unsupported OAS3 Schema keyword: " + name
			}
			switch name {
			case "$ref":
				return "OAS3 $ref must not carry sibling Schema keywords at " + resolvedPath
			case "type":
				typeName, ok := scalarString(value)
				if !ok || !oas3Types[typeName] {
					return "OAS3 type must be one of string/integer/number/boolean/object/array at " + resolvedPath
				}
			case "nullable", "readOnly", "writeOnly", "deprecated", "uniqueItems":
				if value == nil || value.Kind != yaml.ScalarNode || value.Tag != "!!bool" {
					return "OAS3 " + name + " must be a boolean at " + resolvedPath
				}
			case "properties":
				if value == nil || value.Kind != yaml.MappingNode {
					return "OAS3 properties must be a mapping at " + resolvedPath
				}
				for _, property := range mappingEntries(value) {
					propertyName, ok := scalarString(property[0])
					if !ok || propertyName == "" {
						return "OAS3 property name must be a non-empty string at " + resolvedPath
					}
					if problem := walk(property[1], resolvedPath); problem != "" {
						return problem
					}
				}
			case "items":
				if problem := walk(value, resolvedPath); problem != "" {
					return problem
				}
			case "additionalProperties":
				if value == nil {
					return "OAS3 additionalProperties is empty at " + resolvedPath
				}
				if value.Kind == yaml.ScalarNode && value.Tag == "!!bool" {
					break
				}
				if problem := walk(value, resolvedPath); problem != "" {
					return problem
				}
			case "allOf", "anyOf", "oneOf":
				if value == nil || value.Kind != yaml.SequenceNode || len(value.Content) == 0 {
					return "OAS3 " + name + " must be a non-empty Schema list at " + resolvedPath
				}
				for _, child := range value.Content {
					if problem := walk(child, resolvedPath); problem != "" {
						return problem
					}
				}
			case "not":
				if problem := walk(value, resolvedPath); problem != "" {
					return problem
				}
			case "required":
				if value == nil || value.Kind != yaml.SequenceNode {
					return "OAS3 required must be a list at " + resolvedPath
				}
				seen := map[string]bool{}
				for _, item := range value.Content {
					required, ok := scalarString(item)
					if !ok || required == "" {
						return "OAS3 required entries must be non-empty strings at " + resolvedPath
					}
					if seen[required] {
						return "OAS3 required contains a duplicate property at " + resolvedPath
					}
					seen[required] = true
				}
			case "enum":
				if value == nil || value.Kind != yaml.SequenceNode || len(value.Content) == 0 {
					return "OAS3 enum must be a non-empty list at " + resolvedPath
				}
			case "pattern":
				pattern, ok := scalarString(value)
				if !ok {
					return "OAS3 pattern must be a string at " + resolvedPath
				}
				if _, err := regexp.Compile(pattern); err != nil {
					return "OAS3 pattern is not a valid regular expression at " + resolvedPath
				}
			case "format", "title", "description":
				if _, ok := scalarString(value); !ok {
					return "OAS3 " + name + " must be a string at " + resolvedPath
				}
			case "multipleOf", "maximum", "exclusiveMaximum", "minimum", "exclusiveMinimum",
				"maxLength", "minLength", "maxItems", "minItems", "maxProperties", "minProperties":
				if value == nil || value.Kind != yaml.ScalarNode || (value.Tag != "!!int" && value.Tag != "!!float") {
					return "OAS3 " + name + " must be numeric at " + resolvedPath
				}
			case "discriminator", "xml", "externalDocs":
				if value == nil || value.Kind != yaml.MappingNode {
					return "OAS3 " + name + " must be a mapping at " + resolvedPath
				}
			case "default", "example":
				// Any JSON value; no structural constraint here.
			}
		}
		return ""
	}
	if problem := walk(root, rootPath); problem != "" {
		return problem
	}
	return ""
}

// resolveOAS3Node follows a chain of OAS3 `$ref`s before the structural walk.
// Every hop must be a Schema Object pointer inside the pinned snapshot; the
// reference must not carry siblings, a scheme/authority, or a non-Schema
// fragment.
func resolveOAS3Node(index *snapshotSchemaIndex, node *yaml.Node, currentPath string) (*yaml.Node, string, string) {
	seen := map[*yaml.Node]bool{}
	for {
		node = unalias(node)
		if node == nil {
			return nil, currentPath, "OAS3 Schema node is empty at " + currentPath
		}
		refNode := child(node, "$ref")
		if refNode == nil {
			return node, currentPath, ""
		}
		if len(mappingEntries(node)) != 1 {
			return nil, currentPath, "OAS3 $ref must not carry sibling Schema keywords at " + currentPath
		}
		reference, ok := scalarString(refNode)
		if !ok {
			return nil, currentPath, "OAS3 $ref must be a non-empty string at " + currentPath
		}
		if problem := validateOAS3Reference(reference); problem != "" {
			return nil, currentPath, problem
		}
		target, targetPath, problem := index.resolveTarget(currentPath, reference)
		if problem != "" {
			return nil, currentPath, "OAS3 reference cannot resolve inside the pinned snapshot: " + problem
		}
		if seen[target] {
			return nil, currentPath, "OAS3 Schema reference cycle: " + reference
		}
		seen[target] = true
		node, currentPath = target, targetPath
	}
}

func validateOAS3Reference(reference string) string {
	if reference == "" || strings.HasPrefix(reference, "#") && reference == "#" {
		return "OAS3 $ref must not be empty or a whole-document reference"
	}
	if strings.Contains(reference, "\\") {
		return "OAS3 $ref must use POSIX separators"
	}
	filePart, fragment, hasFragment := strings.Cut(reference, "#")
	if !hasFragment {
		return "OAS3 $ref must target an exact #/components/schemas JSON Pointer"
	}
	if filePart != "" {
		if strings.Contains(filePart, "://") || strings.HasPrefix(filePart, "/") || strings.Contains(filePart, "..") {
			return "OAS3 $ref file part must be a package-relative path inside the pinned snapshot"
		}
	}
	if !oas3PointerPattern.MatchString(fragment) {
		return "OAS3 $ref fragment must select #/components/schemas/<name>"
	}
	return ""
}
