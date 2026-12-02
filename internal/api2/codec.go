package api2

// Strict transport decoding and fail-closed /2 admission.
//
// The decoder owns JSON shape (unknown fields, null misuse, non-object array
// elements, truncated/trailing input). The validators own cross-field identity:
// exact apiVersion/languageTarget, normalized unique paths, exact dependency
// identity, Interface Package one-to-one membership and the manifest/file
// closure. Nothing here parses CA-SL source; that belongs to the 1.6.0 core.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

var (
	uriPattern      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	aliasPattern    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	diagnosticCode  = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	generatorVerPat = regexp.MustCompile(`^3\.0\.[0-9]+$`)
	skillNamePat    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)
	schemaRefPat    = regexp.MustCompile(`^schemas/.+\.schema\.yaml$`)
	scriptIDPat     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)
	entrypointPat   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	scriptPathPat   = regexp.MustCompile(`^scripts/.+\.py$`)
)

func decodeStrict(data []byte, out any) error {
	var probe any
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	if _, ok := probe.(map[string]any); !ok {
		return fmt.Errorf("document must be a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("unexpected trailing JSON value")
		}
		return err
	}
	return nil
}

func rejectNull(object map[string]json.RawMessage, names ...string) error {
	for _, name := range names {
		if raw, ok := object[name]; ok && bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return fmt.Errorf("%s must not be null when present", name)
		}
	}
	return nil
}

func requireObjectArray(raw json.RawMessage, name string) error {
	var elements []json.RawMessage
	if err := json.Unmarshal(raw, &elements); err != nil {
		return fmt.Errorf("%s must be an array: %w", name, err)
	}
	for index, element := range elements {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(element, &object); err != nil || object == nil {
			return fmt.Errorf("%s[%d] must be an object", name, index)
		}
	}
	return nil
}

func requirePresentArray(object map[string]json.RawMessage, name string, objectElements bool) error {
	raw, ok := object[name]
	if !ok {
		return fmt.Errorf("%s is required", name)
	}
	if objectElements {
		return requireObjectArray(raw, name)
	}
	var elements []any
	if err := json.Unmarshal(raw, &elements); err != nil {
		return fmt.Errorf("%s must be an array: %w", name, err)
	}
	if elements == nil {
		return fmt.Errorf("%s must be an array, not null", name)
	}
	return nil
}

func requirePresent(object map[string]json.RawMessage, names ...string) error {
	for _, name := range names {
		if _, ok := object[name]; !ok {
			return fmt.Errorf("%s is required", name)
		}
	}
	return nil
}

// DecodeBuildRequestJSON decodes the /2 BuildRequest transport shape.
func DecodeBuildRequestJSON(data []byte) (BuildRequest, error) {
	var req BuildRequest
	if err := decodeStrict(data, &req); err != nil {
		return BuildRequest{}, err
	}
	var object map[string]json.RawMessage
	_ = json.Unmarshal(data, &object)
	if err := requirePresent(object, "apiVersion", "languageTarget", "files", "resolvedDependencies"); err != nil {
		return BuildRequest{}, err
	}
	if err := rejectNull(object, "files", "resolvedDependencies", "targets"); err != nil {
		return BuildRequest{}, err
	}
	for _, name := range []string{"files", "resolvedDependencies"} {
		if err := requirePresentArray(object, name, true); err != nil {
			return BuildRequest{}, err
		}
	}
	if _, ok := object["targets"]; ok {
		if err := requirePresentArray(object, "targets", false); err != nil {
			return BuildRequest{}, err
		}
	}
	return req, nil
}

// DecodeBuildResultJSON decodes the /2 BuildResult transport shape.
func DecodeBuildResultJSON(data []byte) (BuildResult, error) {
	var result BuildResult
	if err := decodeStrict(data, &result); err != nil {
		return BuildResult{}, err
	}
	var object map[string]json.RawMessage
	_ = json.Unmarshal(data, &object)
	if err := requirePresent(object, "apiVersion", "success", "diagnostics", "dependencyClosure", "outputFiles"); err != nil {
		return BuildResult{}, err
	}
	if err := rejectNull(object, "diagnostics", "dependencyClosure", "outputFiles"); err != nil {
		return BuildResult{}, err
	}
	for _, name := range []string{"diagnostics", "dependencyClosure", "outputFiles"} {
		if err := requirePresentArray(object, name, true); err != nil {
			return BuildResult{}, err
		}
	}
	return result, nil
}

// DecodeDependencyInspectionJSON decodes the /2 inspection transport shape.
func DecodeDependencyInspectionJSON(data []byte) (DependencyInspection, error) {
	var inspection DependencyInspection
	if err := decodeStrict(data, &inspection); err != nil {
		return DependencyInspection{}, err
	}
	var object map[string]json.RawMessage
	_ = json.Unmarshal(data, &object)
	if err := requirePresent(object, "apiVersion", "diagnostics", "dependencies", "capabilities", "callables", "schemas"); err != nil {
		return DependencyInspection{}, err
	}
	if err := rejectNull(object, "diagnostics", "dependencies", "capabilities", "callables", "schemas"); err != nil {
		return DependencyInspection{}, err
	}
	for _, name := range []string{"diagnostics", "dependencies", "capabilities", "callables", "schemas"} {
		if err := requirePresentArray(object, name, true); err != nil {
			return DependencyInspection{}, err
		}
	}
	return inspection, nil
}

// DecodeArtifactManifestJSON decodes the /2 Runtime Artifact manifest.
func DecodeArtifactManifestJSON(data []byte) (ArtifactManifest, error) {
	var manifest ArtifactManifest
	if err := decodeStrict(data, &manifest); err != nil {
		return ArtifactManifest{}, err
	}
	if err := rejectOAS3SchemaIDPresence(data); err != nil {
		return ArtifactManifest{}, err
	}
	var object map[string]json.RawMessage
	_ = json.Unmarshal(data, &object)
	if err := requirePresent(object, "apiVersion", "languageTarget", "validationScope", "generator", "dependencyClosure", "skills", "outputFiles"); err != nil {
		return ArtifactManifest{}, err
	}
	if err := rejectNull(object, "validationScope", "generator", "dependencyClosure", "skills", "outputFiles"); err != nil {
		return ArtifactManifest{}, err
	}
	for _, name := range []string{"dependencyClosure", "skills", "outputFiles"} {
		if err := requirePresentArray(object, name, true); err != nil {
			return ArtifactManifest{}, err
		}
	}
	return manifest, nil
}

// DecodeInterfacePackageJSON decodes a Publisher Interface Package manifest.
func DecodeInterfacePackageJSON(data []byte) (InterfacePackage, error) {
	var pkg InterfacePackage
	if err := decodeStrict(data, &pkg); err != nil {
		return InterfacePackage{}, err
	}
	var object map[string]json.RawMessage
	_ = json.Unmarshal(data, &object)
	if err := requirePresent(object, "apiVersion", "packageId", "version", "languageTarget", "publisher", "dependencies", "exports", "files"); err != nil {
		return InterfacePackage{}, err
	}
	if err := rejectNull(object, "publisher", "dependencies", "exports", "files"); err != nil {
		return InterfacePackage{}, err
	}
	for _, name := range []string{"dependencies", "exports", "files"} {
		if err := requirePresentArray(object, name, true); err != nil {
			return InterfacePackage{}, err
		}
	}
	return pkg, nil
}

func invalid(code, path, message string) Diagnostic {
	return Diagnostic{Severity: "error", Phase: "C_STATIC", Code: code, Path: path, Message: message}
}

// ValidatePath enforces the normalized POSIX relative path used by every /2
// snapshot and output file.
func ValidatePath(path string) error {
	if path == "" {
		return fmt.Errorf("path must not be empty")
	}
	if len(path) > 240 {
		return fmt.Errorf("path exceeds 240 bytes")
	}
	if strings.HasPrefix(path, "/") {
		return fmt.Errorf("absolute path is not allowed")
	}
	if strings.ContainsAny(path, "\\:\x00") {
		return fmt.Errorf("path contains a forbidden character (backslash, colon or NUL)")
	}
	if strings.HasSuffix(path, "/") {
		return fmt.Errorf("path has an empty trailing segment")
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("path contains an empty or dot segment")
		}
	}
	return nil
}

func isSourcePath(path string) bool {
	if err := ValidatePath(path); err != nil {
		return false
	}
	segments := strings.Split(path, "/")
	return len(segments) >= 3 && segments[0] == "skills" && strings.TrimSpace(segments[1]) != ""
}

func isArtifactPath(path string) bool {
	if err := ValidatePath(path); err != nil {
		return false
	}
	segments := strings.Split(path, "/")
	return len(segments) >= 4 && segments[0] == "skills" && segments[2] == "compiled"
}

func isURI(value string) bool { return uriPattern.MatchString(value) }

func validPublisher(p Publisher) bool {
	return p.ID != "" && publisherKinds[p.Kind]
}

// ValidateBuildRequest returns every admission error; an empty slice admits.
func ValidateBuildRequest(req BuildRequest) []Diagnostic {
	diagnostics := []Diagnostic{}
	if req.APIVersion != BuildRequestAPIVersion {
		diagnostics = append(diagnostics, invalid("API_VERSION_MISMATCH", "", "apiVersion must be "+BuildRequestAPIVersion))
	}
	if req.LanguageTarget != LanguageTarget {
		diagnostics = append(diagnostics, invalid("LANGUAGE_TARGET_MISMATCH", "", "languageTarget must be "+LanguageTarget))
	}
	if len(req.Files) == 0 {
		diagnostics = append(diagnostics, invalid("REQUIRED_FIELD_MISSING", "", "files must contain at least one source file"))
	}
	seen := map[string]bool{}
	for _, file := range req.Files {
		if !isSourcePath(file.Path) {
			diagnostics = append(diagnostics, invalid("PATH_INVALID", file.Path, "source path must be a normalized skills/<skill>/... path"))
			continue
		}
		if seen[file.Path] {
			diagnostics = append(diagnostics, invalid("DUPLICATE_PATH", file.Path, "duplicate source path"))
		}
		seen[file.Path] = true
		if len(file.Bytes) > MaxSourceFileBytes {
			diagnostics = append(diagnostics, invalid("FILE_TOO_LARGE", file.Path, "source file exceeds the transport bound"))
		}
	}
	dependencies := map[string]bool{}
	for _, dependency := range req.ResolvedDependencies {
		if !aliasPattern.MatchString(dependency.DependencyID) {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_IDENTITY_INVALID", dependency.DependencyID, "dependencyId must be an alias"))
		}
		if dependencies[dependency.DependencyID] {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_DUPLICATE", dependency.DependencyID, "duplicate dependency alias"))
		}
		dependencies[dependency.DependencyID] = true
		if dependency.Kind != DependencyKindInterfacePackage {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_KIND_UNSUPPORTED", dependency.DependencyID, "only interface-package dependencies are accepted by the frozen /2 surface"))
		}
		if !isURI(dependency.StablePackageID) {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_IDENTITY_INVALID", dependency.DependencyID, "stablePackageId must be a stable URI"))
		}
		if dependency.Version == "" {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_IDENTITY_INVALID", dependency.DependencyID, "version must not be empty"))
		}
		if !validPublisher(dependency.Publisher) {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_IDENTITY_INVALID", dependency.DependencyID, "publisher id/kind is invalid"))
		}
		if dependency.LanguageTarget != LanguageTarget {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_LANGUAGE_TARGET_MISMATCH", dependency.DependencyID, "dependency languageTarget must match "+LanguageTarget))
		}
		if len(dependency.Files) == 0 {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_SNAPSHOT_MISSING", dependency.DependencyID, "dependency snapshot must contain files"))
		}
		snapshot := map[string]bool{}
		for _, file := range dependency.Files {
			if err := ValidatePath(file.Path); err != nil {
				diagnostics = append(diagnostics, invalid("PATH_INVALID", file.Path, err.Error()))
				continue
			}
			if snapshot[file.Path] {
				diagnostics = append(diagnostics, invalid("DUPLICATE_PATH", file.Path, "duplicate dependency snapshot path"))
			}
			snapshot[file.Path] = true
			if len(file.Bytes) > MaxSnapshotFileBytes {
				diagnostics = append(diagnostics, invalid("FILE_TOO_LARGE", file.Path, "dependency file exceeds the transport bound"))
			}
		}
		if dependency.InterfacePackagePath == "" {
			diagnostics = append(diagnostics, invalid("INTERFACE_PACKAGE_PATH_MISSING", dependency.DependencyID, "interfacePackagePath is required"))
		} else if !snapshot[dependency.InterfacePackagePath] {
			diagnostics = append(diagnostics, invalid("INTERFACE_PACKAGE_PATH_MISSING", dependency.DependencyID, "interfacePackagePath is not present in the dependency snapshot"))
		}
	}
	targets := map[string]bool{}
	for _, target := range req.Targets {
		if !skillNamePat.MatchString(target) {
			diagnostics = append(diagnostics, invalid("TARGET_INVALID", target, "target must be a Skill name"))
		}
		if targets[target] {
			diagnostics = append(diagnostics, invalid("DUPLICATE_TARGET", target, "duplicate build target"))
		}
		targets[target] = true
	}
	return diagnostics
}

// ValidateBuildResult enforces the fail-closed result envelope.
func ValidateBuildResult(result BuildResult) []Diagnostic {
	diagnostics := []Diagnostic{}
	if result.APIVersion != BuildResultAPIVersion {
		diagnostics = append(diagnostics, invalid("API_VERSION_MISMATCH", "", "apiVersion must be "+BuildResultAPIVersion))
	}
	for _, diagnostic := range result.Diagnostics {
		if !diagnosticCode.MatchString(diagnostic.Code) {
			diagnostics = append(diagnostics, invalid("DIAGNOSTIC_INVALID", diagnostic.Path, "diagnostic code is not a stable code"))
		}
		if diagnostic.Severity != "error" && diagnostic.Severity != "warning" {
			diagnostics = append(diagnostics, invalid("DIAGNOSTIC_INVALID", diagnostic.Path, "diagnostic severity is invalid"))
		}
	}
	if !result.Success {
		if len(result.OutputFiles) != 0 {
			diagnostics = append(diagnostics, invalid("PARTIAL_OUTPUT_ON_FAILURE", "", "a failed BuildResult must carry no output file"))
		}
		if len(result.DependencyClosure) != 0 {
			diagnostics = append(diagnostics, invalid("PARTIAL_OUTPUT_ON_FAILURE", "", "a failed BuildResult must carry no dependency closure"))
		}
	}
	seen := map[string]bool{}
	for _, file := range result.OutputFiles {
		if !isArtifactPath(file.Path) {
			diagnostics = append(diagnostics, invalid("PATH_INVALID", file.Path, "output path must be an artifact path"))
		}
		if seen[file.Path] {
			diagnostics = append(diagnostics, invalid("DUPLICATE_PATH", file.Path, "duplicate output path"))
		}
		seen[file.Path] = true
	}
	return diagnostics
}

// ValidateInterfacePackage enforces the Publisher dependency contract and the
// one-to-one Capability/Callable surface.
func ValidateInterfacePackage(pkg InterfacePackage) []Diagnostic {
	diagnostics := []Diagnostic{}
	if pkg.APIVersion != InterfacePackageAPIVersion {
		diagnostics = append(diagnostics, invalid("API_VERSION_MISMATCH", "", "apiVersion must be "+InterfacePackageAPIVersion))
	}
	if len(pkg.Files) == 0 {
		diagnostics = append(diagnostics, invalid("REQUIRED_FIELD_MISSING", "", "files must contain at least one file"))
	}
	if len(pkg.Exports) == 0 {
		diagnostics = append(diagnostics, invalid("EXPORT_INVALID", "", "exports must contain at least one export"))
	}
	if !isURI(pkg.PackageID) {
		diagnostics = append(diagnostics, invalid("PACKAGE_IDENTITY_INVALID", "", "packageId must be a stable URI"))
	}
	if pkg.Version == "" {
		diagnostics = append(diagnostics, invalid("PACKAGE_IDENTITY_INVALID", "", "version must not be empty"))
	}
	if pkg.LanguageTarget != LanguageTarget {
		diagnostics = append(diagnostics, invalid("LANGUAGE_TARGET_MISMATCH", "", "languageTarget must be "+LanguageTarget))
	}
	if !validPublisher(pkg.Publisher) {
		diagnostics = append(diagnostics, invalid("PACKAGE_IDENTITY_INVALID", "", "publisher id/kind is invalid"))
	}
	aliases := map[string]bool{}
	for _, edge := range pkg.Dependencies {
		if edge.Alias == "" || !isURI(edge.PackageID) || edge.Version == "" {
			diagnostics = append(diagnostics, invalid("PACKAGE_IDENTITY_INVALID", edge.Alias, "dependency edge identity is incomplete"))
		}
		if aliases[edge.Alias] {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_DUPLICATE", edge.Alias, "duplicate dependency alias"))
		}
		aliases[edge.Alias] = true
	}
	files := map[string]bool{}
	for _, file := range pkg.Files {
		if err := ValidatePath(file.Path); err != nil {
			diagnostics = append(diagnostics, invalid("PATH_INVALID", file.Path, err.Error()))
			continue
		}
		if files[file.Path] {
			diagnostics = append(diagnostics, invalid("DUPLICATE_PATH", file.Path, "duplicate package file path"))
		}
		files[file.Path] = true
	}

	callables := map[string]Export{}
	schemas := map[string]Export{}
	exportIDs := map[string]bool{}
	schemaCount, evidenceCount, capabilityCount, callableCount := 0, 0, 0, 0
	for _, export := range pkg.Exports {
		if export.ID == "" || export.Owner == "" {
			diagnostics = append(diagnostics, invalid("EXPORT_INVALID", "", "export id and owner are required"))
			continue
		}
		key := export.Kind + "\x00" + export.ID
		if exportIDs[key] {
			diagnostics = append(diagnostics, invalid("EXPORT_DUPLICATE", export.ID, "duplicate export"))
		}
		exportIDs[key] = true
		switch export.Kind {
		case "capability":
			capabilityCount++
			if len(export.Callables) != 1 {
				diagnostics = append(diagnostics, invalid("CAPABILITY_CALLABLE_CARDINALITY_INVALID", export.ID, "a Capability export must have exactly one Callable membership"))
			}
			if export.CallableKind != "" || export.Effect != "" || export.InputSchemaRef != "" || export.OutputSchemaRef != "" || export.Dialect != "" || export.Path != "" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "capability export carries fields of another kind"))
			}
		case "callable":
			callableCount++
			callables[export.ID] = export
			if export.CallableKind != "operation" && export.CallableKind != "observation" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "callable kind is invalid"))
			}
			if export.Effect != "READ" && export.Effect != "MUTATION" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "callable effect is invalid"))
			}
			if export.CallableKind == "observation" && export.Effect != "READ" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "observation must have Effect=READ"))
			}
			if export.InputSchemaRef == "" || export.OutputSchemaRef == "" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "callable input/output Schema references are required"))
			}
			if len(export.Callables) != 0 || export.Dialect != "" || export.Path != "" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "callable export carries fields of another kind"))
			}
		case "schema":
			schemaCount++
			schemas[export.ID] = export
			if export.Dialect != "g4" && export.Dialect != "openapi-3.0" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "schema dialect is invalid"))
			}
			if export.Path == "" || !files[export.Path] {
				diagnostics = append(diagnostics, invalid("EXPORT_SCHEMA_FILE_MISSING", export.ID, "schema export path is not declared in files"))
			}
			if !validJSONPointerFragment(export.Pointer) {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "schema pointer must be a well-formed RFC 6901 JSON Pointer fragment"))
			}
			if len(export.Callables) != 0 || export.CallableKind != "" || export.Effect != "" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "schema export carries fields of another kind"))
			}
		case "evidenceGuarantee":
			evidenceCount++
			if export.Path == "" || !files[export.Path] {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "evidence guarantee path is not declared in files"))
			}
			if len(export.Callables) != 0 || export.CallableKind != "" || export.Effect != "" || export.Dialect != "" {
				diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "evidence guarantee export carries fields of another kind"))
			}
		default:
			diagnostics = append(diagnostics, invalid("EXPORT_INVALID", export.ID, "unknown export kind"))
		}
	}

	membership := map[string]string{}
	for _, export := range pkg.Exports {
		if export.Kind != "capability" || len(export.Callables) != 1 {
			continue
		}
		callableID := export.Callables[0]
		if _, ok := callables[callableID]; !ok {
			diagnostics = append(diagnostics, invalid("CAPABILITY_UNRESOLVED", export.ID, "Capability membership does not resolve to a Callable export"))
		}
		if previous, ok := membership[callableID]; ok && previous != export.ID {
			diagnostics = append(diagnostics, invalid("CALLABLE_CAPABILITY_CARDINALITY_INVALID", callableID, "Callable belongs to more than one Skill-facing Capability"))
		}
		membership[callableID] = export.ID
	}
	for id, callable := range callables {
		if _, ok := membership[id]; !ok {
			diagnostics = append(diagnostics, invalid("CALLABLE_CAPABILITY_CARDINALITY_INVALID", id, "Callable has no Skill-facing Capability membership"))
		}
		if callable.InputSchemaRef != "" {
			if _, ok := schemas[callable.InputSchemaRef]; !ok {
				diagnostics = append(diagnostics, invalid("CAPABILITY_SCHEMA_MISMATCH", id, "input Schema reference does not resolve to a Schema export"))
			}
		}
		if callable.OutputSchemaRef != "" {
			if _, ok := schemas[callable.OutputSchemaRef]; !ok {
				diagnostics = append(diagnostics, invalid("CAPABILITY_SCHEMA_MISMATCH", id, "output Schema reference does not resolve to a Schema export"))
			}
		}
	}
	// A package without Capability and Callable exports is Schema-only only when
	// it exports at least one Schema and nothing else. An empty package or an
	// evidence-only/mixed package must not be misreported as schema-only.
	if capabilityCount == 0 && callableCount == 0 {
		if schemaCount == 0 {
			diagnostics = append(diagnostics, invalid("EXPORT_INVALID", "", "Schema-only Interface Package must export at least one Schema"))
		}
		if evidenceCount > 0 {
			diagnostics = append(diagnostics, invalid("EXPORT_INVALID", "", "Schema-only Interface Package must not export evidenceGuarantee"))
		}
	}
	return diagnostics
}

func findCallableExport(exports []CallableExportRef, id string) (CallableExportRef, bool) {
	for _, export := range exports {
		if export.ID == id {
			return export, true
		}
	}
	return CallableExportRef{}, false
}

func hasSchemaExport(exports []SchemaExportRef, id string) bool {
	_, ok := findSchemaExport(exports, id)
	return ok
}

func findSchemaExport(exports []SchemaExportRef, id string) (SchemaExportRef, bool) {
	for _, export := range exports {
		if export.ID == id {
			return export, true
		}
	}
	return SchemaExportRef{}, false
}

func findEvidenceGuaranteeExport(exports []EvidenceGuaranteeExportRef, id string) (EvidenceGuaranteeExportRef, bool) {
	for _, export := range exports {
		if export.ID == id {
			return export, true
		}
	}
	return EvidenceGuaranteeExportRef{}, false
}

func validateScriptSchemaRef(skillName string, sources map[string]bool, field, scriptID string, ref ScriptSchemaRef, requireArtifact bool, compiled map[string]bool, diagnostics *[]Diagnostic) {
	if !schemaRefPat.MatchString(ref.SourcePath) {
		*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCRIPT_CONTRACT_INVALID", Path: ref.SourcePath, Message: "Script " + field + " source path must be schemas/*.schema.yaml"})
	} else if !sources["skills/"+skillName+"/"+ref.SourcePath] {
		*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCRIPT_CONTRACT_INVALID", Path: ref.SourcePath, Message: "Script " + field + " is not listed in sourceFiles"})
	}
	if requireArtifact {
		if !isArtifactPath(ref.ArtifactPath) || !compiled[ref.ArtifactPath] {
			*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "OUTPUT_FILE_MISSING", Path: ref.ArtifactPath, Message: "Script " + field + " is not a compiled file"})
		}
	}
	if ref.SchemaID != "" && strings.TrimSpace(ref.SchemaID) == "" {
		*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID", Path: scriptID, Message: "Script Schema id must be non-empty when present"})
	}
	for _, resource := range ref.Resources {
		if !schemaRefPat.MatchString(resource.SourcePath) {
			*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCRIPT_CONTRACT_INVALID", Path: resource.SourcePath, Message: "Script Schema resource source path must be schemas/*.schema.yaml"})
		} else if !sources["skills/"+skillName+"/"+resource.SourcePath] {
			*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "SCRIPT_CONTRACT_INVALID", Path: resource.SourcePath, Message: "Script Schema resource is not listed in sourceFiles"})
		}
		if !isArtifactPath(resource.ArtifactPath) || !compiled[resource.ArtifactPath] {
			*diagnostics = append(*diagnostics, Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "OUTPUT_FILE_MISSING", Path: resource.ArtifactPath, Message: "Script Schema resource is not a compiled file"})
		}
	}
}

func hasSchemaDialect(exports []SchemaExportRef, dialect string) bool {
	for _, export := range exports {
		if export.Dialect == dialect {
			return true
		}
	}
	return false
}

// validJSONPointerFragment accepts the empty fragment, "#", or a "#/" JSON
// Pointer whose "~" escapes are exactly "~0" and "~1". An invalid escape is
// rejected instead of being decoded approximately.
func validJSONPointerFragment(pointer string) bool {
	if pointer == "" || pointer == "#" {
		return true
	}
	if !strings.HasPrefix(pointer, "#/") {
		return false
	}
	for _, token := range strings.Split(strings.TrimPrefix(pointer, "#/"), "/") {
		for index := 0; index < len(token); index++ {
			if token[index] != '~' {
				continue
			}
			if index+1 >= len(token) || (token[index+1] != '0' && token[index+1] != '1') {
				return false
			}
			index++
		}
	}
	return true
}

// ValidateArtifactManifest enforces the /2 manifest closure.
func ValidateArtifactManifest(manifest ArtifactManifest) []Diagnostic {
	diagnostics := []Diagnostic{}
	if manifest.APIVersion != ArtifactManifestAPIVersion {
		diagnostics = append(diagnostics, invalid("API_VERSION_MISMATCH", "", "apiVersion must be "+ArtifactManifestAPIVersion))
	}
	if manifest.LanguageTarget != LanguageTarget {
		diagnostics = append(diagnostics, invalid("LANGUAGE_TARGET_MISMATCH", "", "languageTarget must be "+LanguageTarget))
	}
	if manifest.ValidationScope.Status != "STATIC_LANGUAGE_VALIDATION" {
		diagnostics = append(diagnostics, invalid("VALIDATION_SCOPE_INVALID", "", "validationScope.status must be STATIC_LANGUAGE_VALIDATION"))
	}
	if len(manifest.ValidationScope.ValidatedPasses) == 0 || len(manifest.ValidationScope.NotValidated) == 0 {
		diagnostics = append(diagnostics, invalid("VALIDATION_SCOPE_INVALID", "", "validatedPasses and notValidated must both be non-empty"))
	}
	if manifest.Generator.Name != "ca-skill-compiler" || !generatorVerPat.MatchString(manifest.Generator.Version) {
		diagnostics = append(diagnostics, invalid("GENERATOR_INVALID", "", "generator must be ca-skill-compiler 3.0.x"))
	}
	if len(manifest.Skills) == 0 {
		diagnostics = append(diagnostics, invalid("SKILL_MISSING", "", "manifest must describe at least one Skill"))
	}
	closureByID := map[string]Dependency{}
	for _, dependency := range manifest.DependencyClosure {
		if dependency.DependencyID == "" || !isURI(dependency.StablePackageID) || dependency.Version == "" {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_IDENTITY_INVALID", dependency.DependencyID, "dependency closure identity is incomplete"))
		}
		if _, exists := closureByID[dependency.DependencyID]; exists {
			diagnostics = append(diagnostics, invalid("DEPENDENCY_DUPLICATE", dependency.DependencyID, "duplicate dependency closure entry"))
		}
		guaranteeIDs := map[string]bool{}
		for _, export := range dependency.EvidenceGuaranteeExports {
			if export.ID == "" || export.Owner == "" || export.SourcePath == "" {
				diagnostics = append(diagnostics, invalid("DEPENDENCY_IDENTITY_INVALID", dependency.DependencyID, "Evidence guarantee export identity is incomplete"))
			}
			if guaranteeIDs[export.ID] {
				diagnostics = append(diagnostics, invalid("DEPENDENCY_DUPLICATE", export.ID, "duplicate Evidence guarantee export"))
			}
			guaranteeIDs[export.ID] = true
			if err := ValidatePath(export.SourcePath); err != nil {
				diagnostics = append(diagnostics, invalid("PATH_INVALID", export.SourcePath, "Evidence guarantee source path is invalid"))
			}
		}
		closureByID[dependency.DependencyID] = dependency
	}
	outputs := map[string]bool{}
	for _, file := range manifest.OutputFiles {
		if !isArtifactPath(file.Path) {
			diagnostics = append(diagnostics, invalid("PATH_INVALID", file.Path, "output path must be an artifact path"))
		}
		if outputs[file.Path] {
			diagnostics = append(diagnostics, invalid("DUPLICATE_PATH", file.Path, "duplicate output path"))
		}
		outputs[file.Path] = true
	}
	names := map[string]bool{}
	compiledTotal := map[string]bool{}
	for _, skill := range manifest.Skills {
		if !skillNamePat.MatchString(skill.Name) {
			diagnostics = append(diagnostics, invalid("SKILL_NAME_INVALID", skill.Name, "Skill name is invalid"))
		}
		if names[skill.Name] {
			diagnostics = append(diagnostics, invalid("SKILL_DUPLICATE", skill.Name, "duplicate Skill"))
		}
		names[skill.Name] = true
		sources := map[string]bool{}
		for _, path := range skill.SourceFiles {
			if !isSourcePath(path) {
				diagnostics = append(diagnostics, invalid("PATH_INVALID", path, "source path must be a normalized skills/<skill>/... path"))
			}
			if sources[path] {
				diagnostics = append(diagnostics, invalid("DUPLICATE_PATH", path, "duplicate source path"))
			}
			sources[path] = true
		}
		if len(skill.SourceFiles) == 0 {
			diagnostics = append(diagnostics, invalid("REQUIRED_FIELD_MISSING", skill.Name, "sourceFiles must not be empty"))
		}
		compiled := map[string]bool{}
		for _, path := range skill.CompiledFiles {
			if !isArtifactPath(path) {
				diagnostics = append(diagnostics, invalid("PATH_INVALID", path, "compiled path must be an artifact path"))
			}
			if compiled[path] {
				diagnostics = append(diagnostics, invalid("DUPLICATE_PATH", path, "duplicate compiled path"))
			}
			compiled[path] = true
			compiledTotal[path] = true
			if !outputs[path] {
				diagnostics = append(diagnostics, invalid("OUTPUT_FILE_MISSING", path, "compiled file is not listed in outputFiles"))
			}
		}
		if len(skill.CompiledFiles) == 0 {
			diagnostics = append(diagnostics, invalid("REQUIRED_FIELD_MISSING", skill.Name, "compiledFiles must not be empty"))
		}
		bindings := map[string]bool{}
		for _, binding := range skill.CapabilityBindings {
			if binding.CapabilityID == "" || binding.CallableID == "" || binding.Owner == "" || binding.DependencyID == "" || !isURI(binding.StablePackageID) {
				diagnostics = append(diagnostics, invalid("CAPABILITY_BINDING_MISSING", skill.Name, "capability binding identity is incomplete"))
			}
			if bindings[binding.CapabilityID] {
				diagnostics = append(diagnostics, invalid("CAPABILITY_BINDING_DUPLICATE", binding.CapabilityID, "duplicate Capability binding"))
			}
			bindings[binding.CapabilityID] = true
			if binding.Kind != "operation" && binding.Kind != "observation" {
				diagnostics = append(diagnostics, invalid("CAPABILITY_PHASE_KIND_MISMATCH", binding.CapabilityID, "binding kind is invalid"))
			}
			if binding.Effect != "READ" && binding.Effect != "MUTATION" {
				diagnostics = append(diagnostics, invalid("CAPABILITY_SCHEMA_MISMATCH", binding.CapabilityID, "binding effect is invalid"))
			}
			if binding.InputSchemaRef == "" || binding.OutputSchemaRef == "" {
				diagnostics = append(diagnostics, invalid("CAPABILITY_SCHEMA_MISMATCH", binding.CapabilityID, "binding Schema references are required"))
			}
			dependency, ok := closureByID[binding.DependencyID]
			if !ok {
				diagnostics = append(diagnostics, invalid("CAPABILITY_BINDING_MISSING", binding.CapabilityID, "binding dependency is absent from dependencyClosure"))
				continue
			}
			if dependency.StablePackageID != binding.StablePackageID {
				diagnostics = append(diagnostics, invalid("DEPENDENCY_ID_MISMATCH", binding.CapabilityID, "binding stable package id disagrees with dependencyClosure"))
			}
			callable, ok := findCallableExport(dependency.CallableExports, binding.CallableID)
			if !ok {
				diagnostics = append(diagnostics, invalid("CAPABILITY_BINDING_MISSING", binding.CallableID, "bound Callable is absent from dependencyClosure"))
			} else {
				if callable.Kind != binding.Kind {
					diagnostics = append(diagnostics, invalid("CAPABILITY_PHASE_KIND_MISMATCH", binding.CallableID, "bound Callable kind disagrees with the binding"))
				}
				if callable.Owner != binding.Owner {
					diagnostics = append(diagnostics, invalid("DEPENDENCY_OWNER_MISMATCH", binding.CallableID, "bound Callable owner disagrees with the binding"))
				}
			}
			if !hasSchemaExport(dependency.SchemaExports, binding.InputSchemaRef) {
				diagnostics = append(diagnostics, invalid("CAPABILITY_SCHEMA_MISMATCH", binding.InputSchemaRef, "binding input Schema is absent from dependencyClosure"))
			}
			if !hasSchemaExport(dependency.SchemaExports, binding.OutputSchemaRef) {
				diagnostics = append(diagnostics, invalid("CAPABILITY_SCHEMA_MISMATCH", binding.OutputSchemaRef, "binding output Schema is absent from dependencyClosure"))
			}
		}
		contextNames := map[string]bool{}
		for _, binding := range skill.ContextBindings {
			if binding.Name == "" || binding.DependencyID == "" || binding.SchemaID == "" || !isURI(binding.StablePackageID) {
				diagnostics = append(diagnostics, invalid("CONTEXT_SCHEMA_MISMATCH", skill.Name, "context binding identity is incomplete"))
			}
			if contextNames[binding.Name] {
				diagnostics = append(diagnostics, invalid("CONTEXT_SCHEMA_MISMATCH", binding.Name, "duplicate Context binding"))
			}
			contextNames[binding.Name] = true
			if binding.Dialect != "g4" && binding.Dialect != "openapi-3.0" {
				diagnostics = append(diagnostics, invalid("CONTEXT_SCHEMA_MISMATCH", binding.Name, "context binding dialect is invalid"))
			}
			if err := ValidatePath(binding.SchemaPath); err != nil {
				diagnostics = append(diagnostics, invalid("PATH_INVALID", binding.SchemaPath, "context binding Schema path is invalid"))
			}
			if !validJSONPointerFragment(binding.Pointer) {
				diagnostics = append(diagnostics, invalid("CONTEXT_SCHEMA_MISMATCH", binding.Name, "context binding pointer must be a well-formed RFC 6901 JSON Pointer fragment"))
			}
			dependency, ok := closureByID[binding.DependencyID]
			if !ok {
				diagnostics = append(diagnostics, invalid("CONTEXT_SCHEMA_MISMATCH", binding.Name, "context binding dependency is absent from dependencyClosure"))
				continue
			}
			if dependency.StablePackageID != binding.StablePackageID {
				diagnostics = append(diagnostics, invalid("DEPENDENCY_ID_MISMATCH", binding.Name, "context binding stable package id disagrees with dependencyClosure"))
			}
			export, ok := findSchemaExport(dependency.SchemaExports, binding.SchemaID)
			if !ok {
				diagnostics = append(diagnostics, invalid("CONTEXT_SCHEMA_MISMATCH", binding.SchemaID, "context binding Schema id is absent from dependencyClosure"))
			} else if export.Dialect != binding.Dialect {
				diagnostics = append(diagnostics, invalid("CONTEXT_SCHEMA_MISMATCH", binding.Name, "context binding dialect disagrees with dependencyClosure"))
			}
		}
		scriptIDs := map[string]bool{}
		for _, script := range skill.Scripts {
			if !scriptIDPat.MatchString(script.ScriptID) {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.ScriptID, "Script ID is invalid"))
			}
			if scriptIDs[script.ScriptID] {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.ScriptID, "duplicate Script binding"))
			}
			scriptIDs[script.ScriptID] = true
			if script.Purpose != "transform" && script.Purpose != "predicate" {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.ScriptID, "Script purpose must be transform or predicate"))
			}
			if !entrypointPat.MatchString(script.Entrypoint) {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.ScriptID, "Script entrypoint must be one Python function name"))
			}
			if !scriptPathPat.MatchString(script.SourcePath) {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.SourcePath, "Script source path must be scripts/*.py"))
			} else if !sources["skills/"+skill.Name+"/"+script.SourcePath] {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.SourcePath, "Script source is not listed in sourceFiles"))
			}
			if !isArtifactPath(script.ArtifactPath) || !compiled[script.ArtifactPath] {
				diagnostics = append(diagnostics, invalid("OUTPUT_FILE_MISSING", script.ArtifactPath, "Script source is not a compiled file"))
			}
			validateScriptSchemaRef(skill.Name, sources, "inputSchema", script.ScriptID, script.InputSchema, true, compiled, &diagnostics)
			if script.OutputSchema != nil {
				validateScriptSchemaRef(skill.Name, sources, "outputSchema", script.ScriptID, *script.OutputSchema, true, compiled, &diagnostics)
			}
			if script.Purpose == "transform" && script.OutputSchema == nil {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.ScriptID, "transform Script requires an outputSchema"))
			}
			if script.Purpose == "predicate" && script.OutputSchema != nil {
				diagnostics = append(diagnostics, invalid("SCRIPT_CONTRACT_INVALID", script.ScriptID, "predicate Script must not declare an outputSchema"))
			}
		}
		evidenceKeys := map[string]bool{}
		for _, binding := range skill.EvidenceGuarantees {
			if binding.PredicateID == "" || binding.Parameter == "" || binding.Guarantee == "" ||
				binding.DependencyID == "" || !isURI(binding.StablePackageID) ||
				binding.ExportID == "" || binding.Owner == "" || binding.SourcePath == "" {
				diagnostics = append(diagnostics, invalid("EVIDENCE_GUARANTEE_LINK_INVALID", skill.Name, "Evidence guarantee binding identity is incomplete"))
			}
			key := binding.PredicateID + "\x00" + binding.Parameter + "\x00" + binding.Guarantee
			if evidenceKeys[key] {
				diagnostics = append(diagnostics, invalid("EVIDENCE_GUARANTEE_LINK_INVALID", binding.Guarantee, "duplicate Evidence guarantee binding"))
			}
			evidenceKeys[key] = true
			dependency, ok := closureByID[binding.DependencyID]
			if !ok {
				diagnostics = append(diagnostics, invalid("EVIDENCE_GUARANTEE_LINK_INVALID", binding.Guarantee, "Evidence guarantee dependency is absent from dependencyClosure"))
				continue
			}
			if dependency.StablePackageID != binding.StablePackageID {
				diagnostics = append(diagnostics, invalid("DEPENDENCY_ID_MISMATCH", binding.Guarantee, "Evidence guarantee stable package id disagrees with dependencyClosure"))
			}
			export, ok := findEvidenceGuaranteeExport(dependency.EvidenceGuaranteeExports, binding.ExportID)
			if !ok {
				diagnostics = append(diagnostics, invalid("EVIDENCE_GUARANTEE_LINK_INVALID", binding.ExportID, "Evidence guarantee export is absent from dependencyClosure"))
				continue
			}
			if export.Owner != binding.Owner {
				diagnostics = append(diagnostics, invalid("DEPENDENCY_OWNER_MISMATCH", binding.ExportID, "Evidence guarantee owner disagrees with dependencyClosure"))
			}
			if export.SourcePath != binding.SourcePath {
				diagnostics = append(diagnostics, invalid("EVIDENCE_GUARANTEE_LINK_INVALID", binding.ExportID, "Evidence guarantee source path disagrees with dependencyClosure"))
			}
		}
		if skill.RequestSchema != nil {
			requestSchema := skill.RequestSchema
			if !schemaRefPat.MatchString(requestSchema.SourceRef) {
				diagnostics = append(diagnostics, invalid("SCHEMA_MISSING", requestSchema.SourceRef, "requestSchema sourceRef must be schemas/*.schema.yaml"))
			}
			switch requestSchema.RootDialect {
			case "g4":
				if !isArtifactPath(requestSchema.RootLocation.ArtifactPath) || requestSchema.RootLocation.IsOAS3() {
					diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", skill.Name, "G.4 root location must be a local artifact path"))
				}
				if requestSchema.RootLocation.ArtifactPath != "" && !compiled[requestSchema.RootLocation.ArtifactPath] {
					diagnostics = append(diagnostics, invalid("OUTPUT_FILE_MISSING", requestSchema.RootLocation.ArtifactPath, "G.4 root is not a compiled file"))
				}
				for _, resource := range requestSchema.Resources {
					if resource.Dialect != "g4" || !isArtifactPath(resource.ArtifactPath) || resource.DependencyID != "" || resource.SourceFile != "" || resource.Pointer != "" {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", skill.Name, "G.4 resource must be a local artifact path"))
						continue
					}
					if !compiled[resource.ArtifactPath] {
						diagnostics = append(diagnostics, invalid("OUTPUT_FILE_MISSING", resource.ArtifactPath, "G.4 resource is not a compiled file"))
					}
				}
			case "openapi-3.0":
				if requestSchema.RootLocation.IsG4() || !requestSchema.RootLocation.IsOAS3() ||
					!ValidOAS3SchemaPointer(requestSchema.RootLocation.Pointer) ||
					ValidatePath(requestSchema.RootLocation.SourceFile) != nil {
					diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", skill.Name, "OAS3 root location must be dependencyId + package-relative sourceFile + #/components/schemas/... JSON Pointer"))
				}
				if requestSchema.RootLocation.SchemaID != "" {
					diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", skill.Name, "OAS3 root location must not carry schemaId"))
				}
				dependency, ok := closureByID[requestSchema.RootLocation.DependencyID]
				if !ok {
					diagnostics = append(diagnostics, invalid("SCHEMA_MISSING", requestSchema.RootLocation.DependencyID, "OAS3 root dependency is absent from dependencyClosure"))
				} else if !hasSchemaDialect(dependency.SchemaExports, "openapi-3.0") {
					diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", requestSchema.RootLocation.DependencyID, "OAS3 root dependency declares no openapi-3.0 Schema export"))
				}
				seenResources := map[string]bool{}
				rootIncluded := false
				for _, resource := range requestSchema.Resources {
					if resource.Dialect != "openapi-3.0" || resource.DependencyID == "" || resource.SourceFile == "" || resource.Pointer == "" || resource.ArtifactPath != "" {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", skill.Name, "OAS3 resource must be an external pinned reference"))
						continue
					}
					if !ValidOAS3SchemaPointer(resource.Pointer) || ValidatePath(resource.SourceFile) != nil {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", resource.SourceFile, "OAS3 resource requires a package-relative sourceFile and a #/components/schemas/... JSON Pointer"))
					}
					if resource.SchemaID != "" {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", resource.SourceFile, "OAS3 resource must not carry schemaId"))
					}
					if resource.DependencyID == requestSchema.RootLocation.DependencyID &&
						resource.SourceFile == requestSchema.RootLocation.SourceFile &&
						resource.Pointer == requestSchema.RootLocation.Pointer {
						rootIncluded = true
					}
					key := resource.DependencyID + "\x00" + resource.SourceFile + "\x00" + resource.Pointer
					if seenResources[key] {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", resource.SourceFile, "OAS3 resource is duplicated"))
					}
					seenResources[key] = true
					resourceDependency, ok := closureByID[resource.DependencyID]
					if !ok {
						diagnostics = append(diagnostics, invalid("SCHEMA_MISSING", resource.DependencyID, "OAS3 resource dependency is absent from dependencyClosure"))
					} else if !hasSchemaDialect(resourceDependency.SchemaExports, "openapi-3.0") {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", resource.DependencyID, "OAS3 resource dependency declares no openapi-3.0 Schema export"))
					}
				}
				if len(requestSchema.Resources) == 0 {
					diagnostics = append(diagnostics, invalid("SCHEMA_MISSING", skill.Name, "OAS3 requestSchema resources must contain the complete pinned closure including the root"))
				} else if !rootIncluded {
					diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", skill.Name, "OAS3 requestSchema resources must include the root location"))
				}
			default:
				diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", skill.Name, "requestSchema rootDialect is invalid"))
			}
		}
		if skill.When != nil {
			when := skill.When
			if !isArtifactPath(when.CheckedExprPath) || !isArtifactPath(when.DescriptorSetPath) {
				diagnostics = append(diagnostics, invalid("PATH_INVALID", skill.Name, "when program paths must be artifact paths"))
			}
			if !compiled[when.CheckedExprPath] || !compiled[when.DescriptorSetPath] {
				diagnostics = append(diagnostics, invalid("OUTPUT_FILE_MISSING", skill.Name, "when program files must be compiled files"))
			}
			expected := "skills/" + skill.Name + "/assurance/contract.yaml"
			if when.SourcePath != expected {
				diagnostics = append(diagnostics, invalid("SOURCE_PATH_INVALID", when.SourcePath, "when sourcePath must be "+expected))
			}
			if when.SourceRange.StartLine < 1 || when.SourceRange.StartColumn < 1 || when.SourceRange.EndLine < 1 || when.SourceRange.EndColumn < 1 {
				diagnostics = append(diagnostics, invalid("SOURCE_RANGE_INVALID", when.SourcePath, "when sourceRange must be positive"))
			}
			if when.RequestSchemaRef != "" {
				if skill.RequestSchema == nil {
					diagnostics = append(diagnostics, invalid("SCHEMA_MISSING", when.SourcePath, "when references input but the Skill declares no requestSchema"))
				} else {
					if when.RequestSchemaRef != skill.RequestSchema.SourceRef {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", when.SourcePath, "when requestSchemaRef does not match the Skill requestSchema"))
					}
					if when.ResolvedRequestSchemaLocation == nil {
						diagnostics = append(diagnostics, invalid("SCHEMA_MISSING", when.SourcePath, "when input reference requires resolvedRequestSchemaLocation"))
					} else if !SameLocation(*when.ResolvedRequestSchemaLocation, skill.RequestSchema.RootLocation) {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", when.SourcePath, "when resolvedRequestSchemaLocation must equal requestSchema.rootLocation"))
					}
				}
			} else if when.ResolvedRequestSchemaLocation != nil {
				diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", when.SourcePath, "when resolvedRequestSchemaLocation must be absent without a requestSchemaRef"))
			}
			if location := when.ResolvedRequestSchemaLocation; location != nil {
				if requestSchema := skill.RequestSchema; requestSchema != nil && requestSchema.RootDialect == "openapi-3.0" {
					if location.SchemaID != "" {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", when.SourcePath, "when resolvedRequestSchemaLocation must not carry schemaId for an OAS3 root"))
					}
					if !ValidOAS3SchemaPointer(location.Pointer) {
						diagnostics = append(diagnostics, invalid("SCHEMA_INVALID", when.SourcePath, "when resolvedRequestSchemaLocation must select #/components/schemas/... for an OAS3 root"))
					}
				}
			}
		}
	}
	for path := range outputs {
		if !compiledTotal[path] {
			diagnostics = append(diagnostics, invalid("OUTPUT_FILE_UNOWNED", path, "output file is not owned by any Skill compiledFiles"))
		}
	}
	return diagnostics
}

// SameLocation reports whether two dialect-aware locations are the exact same
// wire location. Both Location values are closed by construction: a G.4
// location carries artifactPath (+ optional schemaId) only, an OAS3 location
// carries dependencyId + sourceFile + pointer only.
func SameLocation(a, b Location) bool {
	return a.ArtifactPath == b.ArtifactPath &&
		a.SchemaID == b.SchemaID &&
		a.DependencyID == b.DependencyID &&
		a.SourceFile == b.SourceFile &&
		a.Pointer == b.Pointer
}

// rejectOAS3SchemaIDPresence fails closed when an OAS3 location/resource JSON
// object carries the `schemaId` key, even when its value is the empty string.
// `decodeStrict` cannot detect this: `SchemaID` is a known DTO field, so a
// presence-aware raw scan is required on top of the JSON Schema (Gate A P1-01).
// G.4 locations keep their optional schemaId unchanged.
func rejectOAS3SchemaIDPresence(data []byte) error {
	var document struct {
		Skills []json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		// The strict struct decode already succeeded; a shape surprise here must
		// not turn into a silently admissible document.
		return fmt.Errorf("decode artifact manifest skills: %w", err)
	}
	for skillIndex, rawSkill := range document.Skills {
		var skill map[string]json.RawMessage
		if err := json.Unmarshal(rawSkill, &skill); err != nil {
			return fmt.Errorf("decode artifact manifest skills[%d]: %w", skillIndex, err)
		}
		rawRequestSchema, hasRequestSchema := skill["requestSchema"]
		if !hasRequestSchema {
			continue
		}
		var requestSchema map[string]json.RawMessage
		if err := json.Unmarshal(rawRequestSchema, &requestSchema); err != nil {
			return fmt.Errorf("decode artifact manifest skills[%d].requestSchema: %w", skillIndex, err)
		}
		var dialect string
		if rawDialect, ok := requestSchema["rootDialect"]; ok {
			if err := json.Unmarshal(rawDialect, &dialect); err != nil {
				return fmt.Errorf("decode artifact manifest skills[%d].requestSchema.rootDialect: %w", skillIndex, err)
			}
		}
		if dialect != "openapi-3.0" {
			continue
		}
		if rawRoot, ok := requestSchema["rootLocation"]; ok && rawObjectHasSchemaID(rawRoot) {
			return fmt.Errorf("skills[%d].requestSchema.rootLocation: schemaId is forbidden for an OAS3 location", skillIndex)
		}
		if rawResources, ok := requestSchema["resources"]; ok {
			var resources []json.RawMessage
			if err := json.Unmarshal(rawResources, &resources); err != nil {
				return fmt.Errorf("decode artifact manifest skills[%d].requestSchema.resources: %w", skillIndex, err)
			}
			for resourceIndex, rawResource := range resources {
				if rawObjectHasSchemaID(rawResource) {
					return fmt.Errorf("skills[%d].requestSchema.resources[%d]: schemaId is forbidden for an OAS3 resource", skillIndex, resourceIndex)
				}
			}
		}
		if rawWhen, ok := skill["when"]; ok {
			var when map[string]json.RawMessage
			if err := json.Unmarshal(rawWhen, &when); err != nil {
				return fmt.Errorf("decode artifact manifest skills[%d].when: %w", skillIndex, err)
			}
			if rawResolved, ok := when["resolvedRequestSchemaLocation"]; ok && rawObjectHasSchemaID(rawResolved) {
				return fmt.Errorf("skills[%d].when.resolvedRequestSchemaLocation: schemaId is forbidden for an OAS3 location", skillIndex)
			}
		}
	}
	return nil
}

func rawObjectHasSchemaID(raw json.RawMessage) bool {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return false
	}
	_, present := object["schemaId"]
	return present
}
