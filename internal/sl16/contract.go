// Package sl16 owns the CA-SL 1.6.0 author-source parse and structural
// admission. It sits on the single existing normalized YAML AST
// (internal/compiler/yamlast): it does not add a second YAML parser and it
// never reads a v1alpha5 shape.
//
// This package is structural only. CEL type checking, G.4 Schema validation,
// Capability linking and artifact assembly are separate passes in the /2 core.
package sl16

import (
	"fmt"
	"sort"
	"strings"

	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// Diagnostic is one structural admission error with its exact source position.
type Diagnostic struct {
	Severity string
	Phase    string
	Code     string
	Path     string
	Line     int
	Column   int
	Message  string
}

// Ref is a source-positioned author node.
type Ref struct {
	Node   *yaml.Node
	Path   string
	Line   int
	Column int
}

// When is the unique optional Contract top-level CEL selection expression.
type When struct {
	Expr string
	Ref  Ref
}

// RequestSchema is the Skill-owned request root path declaration.
type RequestSchema struct {
	Path string
	Ref  Ref
}

// Context is one Host Context Schema reference.
type Context struct {
	Name     string
	Alias    string
	SchemaID string
	Ref      Ref
}

// Dependency is one alias -> stable package id declaration.
type Dependency struct {
	Alias     string
	PackageID string
	Ref       Ref
}

// Capability is one requested Skill-facing Capability id.
type Capability struct {
	ID  string
	Ref Ref
}

// Limits is the optional action budget.
type Limits struct {
	MaxActions int
	Present    bool
	Ref        Ref
}

// Contract is the parsed CA-SL 1.6.0 assurance/contract.yaml.
type Contract struct {
	Path          string
	Raw           *yaml.Node
	When          *When
	Precondition  *Ref
	RequestSchema *RequestSchema
	Contexts      []Context
	Dependencies  []Dependency
	Capabilities  []Capability
	Limits        *Limits
}

// Skill is one parsed package. A Skill without assurance/contract.yaml is a
// Skill-only package: it is valid, it declares no when, and it is not a
// Compiler build target.
type Skill struct {
	Name         string
	Files        map[string][]byte
	HasAssurance bool
	HasSkillMD   bool
	Contract     *Contract
	Procedure    *Procedure
	Predicates   *PredicateSet
	Scripts      *ScriptRegistry
	FrontMatter  *yaml.Node
}

// Package is the parsed source tree for one BuildRequest.
type Package struct {
	Skills []*Skill
	ByName map[string]*Skill
}

func diag(code, path string, node *yaml.Node, message string) Diagnostic {
	line, column := 0, 0
	if node != nil {
		line, column = node.Line, node.Column
	}
	return Diagnostic{Severity: "error", Phase: "C_STATIC", Code: code, Path: path, Line: line, Column: column, Message: message}
}

func unalias(node *yaml.Node) *yaml.Node {
	for node != nil && node.Alias != nil {
		node = node.Alias
	}
	return node
}

func child(node *yaml.Node, key string) *yaml.Node {
	node = unalias(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode := unalias(node.Content[i])
		if keyNode != nil && keyNode.Value == key {
			return unalias(node.Content[i+1])
		}
	}
	return nil
}

func mappingEntries(node *yaml.Node) [][2]*yaml.Node {
	node = unalias(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	entries := make([][2]*yaml.Node, 0, len(node.Content)/2)
	for i := 0; i+1 < len(node.Content); i += 2 {
		entries = append(entries, [2]*yaml.Node{unalias(node.Content[i]), unalias(node.Content[i+1])})
	}
	return entries
}

// ParsePackage parses every CA-SL source file and returns the structurally
// admitted package plus all structural diagnostics. Source paths are expected
// to be normalized already (BuildRequest admission owns that).
func ParsePackage(files map[string][]byte) (*Package, []Diagnostic) {
	diagnostics := []Diagnostic{}
	pkg := &Package{ByName: map[string]*Skill{}}

	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	for _, path := range paths {
		segments := strings.Split(path, "/")
		if len(segments) < 3 || segments[0] != "skills" {
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "PATH_INVALID", Path: path, Message: "source path must be skills/<skill>/..."})
			continue
		}
		skill := pkg.ByName[segments[1]]
		if skill == nil {
			skill = &Skill{Name: segments[1], Files: map[string][]byte{}}
			pkg.ByName[segments[1]] = skill
			pkg.Skills = append(pkg.Skills, skill)
		}
		skill.Files[path] = files[path]
	}

	sort.Slice(pkg.Skills, func(i, j int) bool { return pkg.Skills[i].Name < pkg.Skills[j].Name })

	for _, skill := range pkg.Skills {
		base := "skills/" + skill.Name + "/"
		contractPath := base + "assurance/contract.yaml"
		if data, ok := files[contractPath]; ok {
			skill.HasAssurance = true
			contract, contractDiagnostics := ParseContract(contractPath, data)
			diagnostics = append(diagnostics, contractDiagnostics...)
			skill.Contract = contract
		}
		if data, ok := files[base+"SKILL.md"]; ok {
			skill.HasSkillMD = true
			frontMatter, frontMatterDiagnostics := parseFrontMatter(base+"SKILL.md", data)
			diagnostics = append(diagnostics, frontMatterDiagnostics...)
			skill.FrontMatter = frontMatter
		}
		if data, ok := files[base+"assurance/procedure.yaml"]; ok {
			procedure, procedureDiagnostics := ParseProcedure(base+"assurance/procedure.yaml", data)
			diagnostics = append(diagnostics, procedureDiagnostics...)
			skill.Procedure = procedure
		}
		if data, ok := files[base+"assurance/predicates.yaml"]; ok {
			predicates, predicateDiagnostics := ParsePredicates(base+"assurance/predicates.yaml", data)
			diagnostics = append(diagnostics, predicateDiagnostics...)
			skill.Predicates = predicates
		}
		if data, ok := files[base+"scripts/manifest.yaml"]; ok {
			registry, registryDiagnostics := ParseScriptRegistry(base+"scripts/manifest.yaml", data)
			diagnostics = append(diagnostics, registryDiagnostics...)
			skill.Scripts = registry
		}
	}
	sortDiagnostics(diagnostics)
	return pkg, diagnostics
}

var contractKeys = map[string]bool{
	"when": true, "precondition": true, "requestSchema": true,
	"contexts": true, "dependencies": true, "capabilities": true, "limits": true,
}

// ParseContract parses and structurally validates one assurance/contract.yaml.
func ParseContract(path string, data []byte) (*Contract, []Diagnostic) {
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
	contract := &Contract{Path: path, Raw: root}

	for _, entry := range mappingEntries(root) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Contract keys must be strings"))
			continue
		}
		if !contractKeys[key.Value] {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported CA-SL 1.6.0 Contract field: "+key.Value))
		}
		if value == nil || value.Tag == "!!null" {
			diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, key, "Contract field must not be null: "+key.Value))
			continue
		}
		switch key.Value {
		case "when":
			if value.Kind != yaml.ScalarNode || value.Tag != "!!str" || value.Value == "" {
				diagnostics = append(diagnostics, diag("CEL_INVALID", path, value, "Contract.when must be a non-empty CEL string"))
				continue
			}
			contract.When = &When{Expr: value.Value, Ref: Ref{Node: value, Path: path, Line: value.Line, Column: value.Column}}
		case "precondition":
			if value.Kind != yaml.ScalarNode || value.Tag != "!!str" || !strings.HasSuffix(value.Value, ".precondition") || value.Value == ".precondition" {
				diagnostics = append(diagnostics, diag("UNKNOWN_FIELD", path, value, "Contract.precondition must be a NodeId.precondition reference"))
				continue
			}
			contract.Precondition = &Ref{Node: value, Path: path, Line: value.Line, Column: value.Column}
		case "requestSchema":
			if value.Kind != yaml.ScalarNode || value.Tag != "!!str" || !isRequestSchemaPath(value.Value) {
				diagnostics = append(diagnostics, diag("SCHEMA_INVALID", path, value, "Contract.requestSchema must be schemas/<name>.schema.yaml"))
				continue
			}
			contract.RequestSchema = &RequestSchema{Path: value.Value, Ref: Ref{Node: value, Path: path, Line: value.Line, Column: value.Column}}
		case "contexts":
			contract.Contexts = append(contract.Contexts, parseContexts(path, value, &diagnostics)...)
		case "dependencies":
			contract.Dependencies = append(contract.Dependencies, parseDependencies(path, value, &diagnostics)...)
		case "capabilities":
			contract.Capabilities = append(contract.Capabilities, parseCapabilities(path, value, &diagnostics)...)
		case "limits":
			contract.Limits = parseLimits(path, value, &diagnostics)
		}
	}
	sortDiagnostics(diagnostics)
	return contract, diagnostics
}

func isRequestSchemaPath(value string) bool {
	if !strings.HasPrefix(value, "schemas/") || !strings.HasSuffix(value, ".schema.yaml") {
		return false
	}
	return len(value) > len("schemas/.schema.yaml")
}

func parseContexts(path string, node *yaml.Node, diagnostics *[]Diagnostic) []Context {
	contexts := []Context{}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" || key.Value == "" {
			*diagnostics = append(*diagnostics, diag("CONTEXT_SCHEMA_UNDECLARED", path, key, "Context name must be a non-empty string"))
			continue
		}
		if value == nil || value.Kind != yaml.ScalarNode || value.Tag != "!!str" || !strings.Contains(value.Value, "::") {
			*diagnostics = append(*diagnostics, diag("CONTEXT_SCHEMA_UNDECLARED", path, value, "Context must reference <alias>::<schemaId>"))
			continue
		}
		alias, schemaID, _ := strings.Cut(value.Value, "::")
		if alias == "" || schemaID == "" {
			*diagnostics = append(*diagnostics, diag("CONTEXT_SCHEMA_UNDECLARED", path, value, "Context alias and schema id must both be non-empty"))
			continue
		}
		contexts = append(contexts, Context{
			Name: key.Value, Alias: alias, SchemaID: schemaID,
			Ref: Ref{Node: value, Path: path, Line: value.Line, Column: value.Column},
		})
	}
	return contexts
}

func parseDependencies(path string, node *yaml.Node, diagnostics *[]Diagnostic) []Dependency {
	dependencies := []Dependency{}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Tag != "!!str" || key.Value == "" {
			*diagnostics = append(*diagnostics, diag("DEPENDENCY_REQUIREMENT_INVALID", path, key, "Dependency alias must be a non-empty string"))
			continue
		}
		if value == nil || value.Kind != yaml.ScalarNode || value.Tag != "!!str" || value.Value == "" {
			*diagnostics = append(*diagnostics, diag("DEPENDENCY_REQUIREMENT_INVALID", path, value, "Dependency value must be a stable package id"))
			continue
		}
		dependencies = append(dependencies, Dependency{
			Alias: key.Value, PackageID: value.Value,
			Ref: Ref{Node: value, Path: path, Line: value.Line, Column: value.Column},
		})
	}
	return dependencies
}

func parseCapabilities(path string, node *yaml.Node, diagnostics *[]Diagnostic) []Capability {
	capabilities := []Capability{}
	if node == nil || node.Kind != yaml.SequenceNode {
		*diagnostics = append(*diagnostics, diag("CAPABILITY_DEFINITION_CONFLICT", path, node, "Contract.capabilities must be a list of Capability ids"))
		return capabilities
	}
	seen := map[string]bool{}
	for _, item := range node.Content {
		item = unalias(item)
		if item == nil || item.Kind != yaml.ScalarNode || item.Tag != "!!str" || item.Value == "" {
			*diagnostics = append(*diagnostics, diag("CAPABILITY_DEFINITION_CONFLICT", path, item, "Capability id must be a non-empty string"))
			continue
		}
		if seen[item.Value] {
			*diagnostics = append(*diagnostics, diag("CAPABILITY_DEFINITION_CONFLICT", path, item, "Duplicate Capability grant: "+item.Value))
			continue
		}
		seen[item.Value] = true
		capabilities = append(capabilities, Capability{
			ID: item.Value, Ref: Ref{Node: item, Path: path, Line: item.Line, Column: item.Column},
		})
	}
	return capabilities
}

func parseLimits(path string, node *yaml.Node, diagnostics *[]Diagnostic) *Limits {
	if node == nil || node.Kind != yaml.MappingNode {
		*diagnostics = append(*diagnostics, diag("ACTION_LIMIT_INVALID", path, node, "Contract.limits must be a mapping"))
		return nil
	}
	limits := &Limits{Ref: Ref{Node: node, Path: path, Line: node.Line, Column: node.Column}}
	for _, entry := range mappingEntries(node) {
		key, value := entry[0], entry[1]
		if key == nil || key.Value != "maxActions" {
			*diagnostics = append(*diagnostics, diag("UNKNOWN_FIELD", path, key, "Unsupported Contract limits field"))
			continue
		}
		limits.Present = true
		parsed, err := yaml.ParseIntegerLexeme(value.Value)
		if err != nil || value.Tag != "!!int" || parsed < 1 {
			*diagnostics = append(*diagnostics, diag("ACTION_LIMIT_INVALID", path, value, "limits.maxActions must be a positive integer"))
			continue
		}
		limits.MaxActions = int(parsed)
	}
	return limits
}

const (
	frontMatterBegin = "---"
	frontMatterEnd   = "---"
)

// parseFrontMatter parses SKILL.md Front Matter and rejects a when declaration:
// when is the unique assurance/contract.yaml top-level field.
func parseFrontMatter(path string, data []byte) (*yaml.Node, []Diagnostic) {
	diagnostics := []Diagnostic{}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != frontMatterBegin {
		return nil, diagnostics
	}
	end := -1
	for index := 1; index < len(lines); index++ {
		if strings.TrimSpace(lines[index]) == frontMatterEnd {
			end = index
			break
		}
	}
	if end < 0 {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "YAML_PARSE_ERROR", Path: path, Line: 1, Message: "SKILL.md Front Matter is not terminated"})
		return nil, diagnostics
	}
	frontMatter := strings.Join(lines[1:end], "\n")
	node, err := yaml.Parse([]byte(frontMatter))
	if err != nil {
		line, column := yaml.ParseErrorLocation(err)
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "YAML_PARSE_ERROR", Path: path, Line: line + 1, Column: column, Message: err.Error()})
		return nil, diagnostics
	}
	if whenNode := child(node, "when"); whenNode != nil {
		whenLine := whenNode.Line + 1
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "UNKNOWN_FIELD",
			Path: path, Line: whenLine, Column: whenNode.Column,
			Message: "SKILL.md Front Matter must not declare when; the only location is assurance/contract.yaml",
		})
	}
	return node, diagnostics
}

func sortDiagnostics(diagnostics []Diagnostic) {
	sort.SliceStable(diagnostics, func(i, j int) bool {
		left, right := diagnostics[i], diagnostics[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Line != right.Line {
			return left.Line < right.Line
		}
		if left.Column != right.Column {
			return left.Column < right.Column
		}
		return left.Code < right.Code
	})
}

// FormatDiagnostic renders one diagnostic for the CLI surface.
func FormatDiagnostic(d Diagnostic) string {
	if d.Line > 0 {
		return fmt.Sprintf("%s:%d:%d: %s: %s", d.Path, d.Line, d.Column, d.Code, d.Message)
	}
	return fmt.Sprintf("%s: %s: %s", d.Path, d.Code, d.Message)
}
