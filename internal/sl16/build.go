package sl16

// Build / Verify for the /2 Runtime Artifact.
//
// Build is Check plus linking plus deterministic assembly: every emitted file
// is produced in memory, JSON is canonicalized with RFC 8785 JCS, protobuf is
// deterministic, and any failure returns a BuildResult with no output files.
// No digest, checksum, signature or timestamp is emitted.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/gowebpki/jcs"
	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// CheckRequest is the snapshot-aware static entry point: the package passes plus
// the link passes that need the resolved dependency snapshots (external OpenAPI
// 3.0 requestSchema links and their input-typed when programs). It produces no
// artifact and is what the `check` CLI runs, so a snapshot-aware static check and
// Build cannot disagree about diagnostics.
func CheckRequest(request api2.BuildRequest) (*CheckResult, []api2.Diagnostic) {
	if diagnostics := api2.ValidateBuildRequest(request); apiHasError(diagnostics) {
		return nil, diagnostics
	}
	files := map[string][]byte{}
	for _, file := range request.Files {
		files[file.Path] = file.Bytes
	}
	checkResult, checkDiagnostics := check(files, true)
	diagnostics := convertDiagnostics(checkDiagnostics)
	if hasError(checkDiagnostics) {
		return checkResult, sortedAPIDiagnostics(diagnostics)
	}
	snapshots := snapshotsFromRequest(request)
	selected := 0
	for _, checked := range checkResult.Skills {
		if len(request.Targets) > 0 && !containsString(request.Targets, checked.Name) {
			continue
		}
		selected++
		_, _, _, linkDiagnostics := LinkCapabilities(checked, snapshots)
		diagnostics = append(diagnostics, convertDiagnostics(linkDiagnostics)...)
	}
	if len(request.Targets) > 0 && selected == 0 {
		// Mirror Build so a static check never reports success for a request that
		// cannot select a target.
		diagnostics = append(diagnostics, api2.Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "TARGET_MISSING",
			Message: "BuildRequest selected no Assurance Skill",
		})
	}
	return checkResult, sortedAPIDiagnostics(diagnostics)
}

func sortedAPIDiagnostics(diagnostics []api2.Diagnostic) []api2.Diagnostic {
	sort.SliceStable(diagnostics, func(i, j int) bool {
		if diagnostics[i].Code != diagnostics[j].Code {
			return diagnostics[i].Code < diagnostics[j].Code
		}
		if diagnostics[i].Path != diagnostics[j].Path {
			return diagnostics[i].Path < diagnostics[j].Path
		}
		return diagnostics[i].Message < diagnostics[j].Message
	})
	return diagnostics
}

// Build compiles one /2 BuildRequest into a BuildResult.
func Build(request api2.BuildRequest) api2.BuildResult {
	_, result := buildOnce(request)
	return result
}

// BuildFiles returns the deterministic in-memory artifact on success.
func BuildFiles(request api2.BuildRequest) (map[string][]byte, api2.BuildResult) {
	return buildOnce(request)
}

func buildOnce(request api2.BuildRequest) (map[string][]byte, api2.BuildResult) {
	if diagnostics := api2.ValidateBuildRequest(request); apiHasError(diagnostics) {
		return nil, failedResult(diagnostics)
	}
	files := map[string][]byte{}
	for _, file := range request.Files {
		files[file.Path] = file.Bytes
	}
	checkResult, checkDiagnostics := check(files, true)
	if hasError(checkDiagnostics) {
		return nil, failedResult(convertDiagnostics(checkDiagnostics))
	}
	warnings := warningDiagnostics(convertDiagnostics(checkDiagnostics))
	snapshots := snapshotsFromRequest(request)
	artifactFiles := map[string][]byte{}
	manifest := api2.ArtifactManifest{
		APIVersion:        api2.ArtifactManifestAPIVersion,
		LanguageTarget:    api2.LanguageTarget,
		ValidationScope:   api2.ValidationScope{},
		Generator:         api2.Generator{Name: "ca-skill-compiler", Version: api2.CompilerVersion},
		DependencyClosure: []api2.Dependency{},
		Skills:            []api2.SkillArtifact{},
		OutputFiles:       []api2.OutputFile{},
	}
	externalOAS3RequestSchema := false
	externalOAS3WhenInput := false
	for _, checked := range checkResult.Skills {
		if len(request.Targets) > 0 && !containsString(request.Targets, checked.Name) {
			continue
		}
		link, linkDiagnostics := Link(checked, snapshots)
		if checked.RequestSchema != nil && checked.RequestSchema.Dialect == "openapi-3.0" {
			externalOAS3RequestSchema = true
			if checked.When != nil && checked.When.InputReferenced {
				externalOAS3WhenInput = true
			}
		}
		if hasError(linkDiagnostics) {
			failure := append(append([]api2.Diagnostic{}, warnings...), convertDiagnostics(linkDiagnostics)...)
			return nil, failedResult(failure)
		}
		warnings = append(warnings, warningDiagnostics(convertDiagnostics(linkDiagnostics))...)
		manifest.DependencyClosure = append(manifest.DependencyClosure, closureToDependencies(link.Closure)...)
		skillArtifact, skillFiles, skillDiagnostics := assembleSkill(checked, link.Capabilities, link.Contexts, link.Evidence)
		if hasError(skillDiagnostics) {
			failure := append(append([]api2.Diagnostic{}, warnings...), convertDiagnostics(skillDiagnostics)...)
			return nil, failedResult(failure)
		}
		manifest.Skills = append(manifest.Skills, skillArtifact)
		for path, data := range skillFiles {
			artifactFiles[path] = data
		}
	}
	manifest.ValidationScope = validationScope(externalOAS3RequestSchema, externalOAS3WhenInput)
	if len(manifest.Skills) == 0 {
		return nil, failedResult([]api2.Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "TARGET_MISSING",
			Message: "BuildRequest selected no Assurance Skill",
		}})
	}
	mergedClosure, mergeDiagnostics := mergeDependencies(manifest.DependencyClosure)
	if apiHasError(mergeDiagnostics) {
		return nil, failedResult(mergeDiagnostics)
	}
	manifest.DependencyClosure = mergedClosure
	sort.SliceStable(manifest.DependencyClosure, func(i, j int) bool {
		return manifest.DependencyClosure[i].DependencyID < manifest.DependencyClosure[j].DependencyID
	})
	for path := range artifactFiles {
		manifest.OutputFiles = append(manifest.OutputFiles, api2.OutputFile{Path: path, Role: roleForPath(path)})
	}
	sort.SliceStable(manifest.OutputFiles, func(i, j int) bool {
		return manifest.OutputFiles[i].Path < manifest.OutputFiles[j].Path
	})
	manifestBytes, err := canonicalJSON(manifest)
	if err != nil {
		return nil, failedResult([]api2.Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_ASSEMBLY_INVALID", Path: "manifest.json", Message: err.Error()}})
	}
	artifactFiles["manifest.json"] = manifestBytes
	return artifactFiles, api2.BuildResult{
		APIVersion: api2.BuildResultAPIVersion, Success: true,
		Diagnostics: dedupeWarnings(warnings), DependencyClosure: manifest.DependencyClosure,
		OutputFiles: manifest.OutputFiles,
	}
}

func warningDiagnostics(diagnostics []api2.Diagnostic) []api2.Diagnostic {
	result := []api2.Diagnostic{}
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == "warning" {
			result = append(result, diagnostic)
		}
	}
	return result
}

func dedupeWarnings(diagnostics []api2.Diagnostic) []api2.Diagnostic {
	seen := map[string]bool{}
	result := []api2.Diagnostic{}
	for _, diagnostic := range diagnostics {
		key := diagnostic.Code + "\x00" + diagnostic.Path + "\x00" + diagnostic.Message
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, diagnostic)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Code != result[j].Code {
			return result[i].Code < result[j].Code
		}
		if result[i].Path != result[j].Path {
			return result[i].Path < result[j].Path
		}
		return result[i].Message < result[j].Message
	})
	return result
}

// VerifyArtifact rebuilds the same request and byte-compares every emitted file
// against the supplied artifact. It rejects old artifact API versions and any
// missing, extra or changed file.
func VerifyArtifact(request api2.BuildRequest, artifact map[string][]byte) []api2.Diagnostic {
	expected, result := buildOnce(request)
	if !result.Success {
		return result.Diagnostics
	}
	manifestData, ok := artifact["manifest.json"]
	if !ok {
		return []api2.Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_VERIFY_INVALID", Path: "manifest.json", Message: "manifest.json is missing"}}
	}
	manifest, err := api2.DecodeArtifactManifestJSON(manifestData)
	if err != nil {
		return []api2.Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_VERIFY_INVALID", Path: "manifest.json", Message: err.Error()}}
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) > 0 {
		return diagnostics
	}
	diagnostics := []api2.Diagnostic{}
	paths := map[string]bool{}
	for path := range expected {
		paths[path] = true
	}
	for path := range artifact {
		paths[path] = true
	}
	ordered := make([]string, 0, len(paths))
	for path := range paths {
		ordered = append(ordered, path)
	}
	sort.Strings(ordered)
	for _, path := range ordered {
		expectedBytes, expectedOK := expected[path]
		actualBytes, actualOK := artifact[path]
		switch {
		case !expectedOK:
			diagnostics = append(diagnostics, api2.Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_VERIFY_INVALID", Path: path, Message: "artifact contains an unexpected file"})
		case !actualOK:
			diagnostics = append(diagnostics, api2.Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_VERIFY_INVALID", Path: path, Message: "artifact is missing a required file"})
		case !bytes.Equal(expectedBytes, actualBytes):
			diagnostics = append(diagnostics, api2.Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_VERIFY_INVALID", Path: path, Message: "artifact bytes differ from a deterministic rebuild"})
		}
	}
	return diagnostics
}

func validationScope(externalOAS3RequestSchema, externalOAS3WhenInput bool) api2.ValidationScope {
	validatedPasses := []string{
		"ca-sl-1.6.0.author-structure",
		"ca-sl-1.6.0.g4-request-schema",
		"ca-sl-1.6.0.cel-when",
		"ca-sl-1.6.0.capability-binding",
		"ca-sl-1.6.0.context-binding",
		"ca-sl-1.6.0.procedure-arguments",
		"ca-sl-1.6.0.source-path-presence",
		"ca-sl-1.6.0.producer-stage-availability",
		"ca-sl-1.6.0.predicate-signature",
		"ca-sl-1.6.0.predicate-local-schema",
		"ca-sl-1.6.0.predicate-evidence",
		"ca-sl-1.6.0.predicate-evidence-guarantee-link",
		"ca-sl-1.6.0.script-registry",
		"ca-sl-1.6.0.script-contract",
	}
	notValidated := []string{
		"runtime-selection",
		"provider-package-consumption",
		"production-qualification",
		"dependency-schema-keyword-validation",
		"script-execution",
	}
	if externalOAS3RequestSchema {
		// The external OAS3 link pass really executed for this artifact.
		validatedPasses = append(validatedPasses, "ca-sl-1.6.0.oas3-request-schema-link")
	}
	if externalOAS3WhenInput {
		// An input-typed when was compiled against the pinned OAS 3.0 closure:
		// the 07d typing (composition intersection, optional/nullable presence)
		// actually ran instead of failing closed.
		validatedPasses = append(validatedPasses, "ca-sl-1.6.0.oas3-when-input-typing")
	}
	return api2.ValidationScope{
		Status:          "STATIC_LANGUAGE_VALIDATION",
		ValidatedPasses: validatedPasses,
		NotValidated:    notValidated,
	}
}

func assembleSkill(checked *CheckedSkill, bindings []CapabilityBinding, contexts []ContextBinding, evidence []EvidenceGuaranteeBinding) (api2.SkillArtifact, map[string][]byte, []Diagnostic) {
	diagnostics := []Diagnostic{}
	base := "skills/" + checked.Name + "/compiled/"
	files := map[string][]byte{}
	artifact := api2.SkillArtifact{
		Name: checked.Name, SourceFiles: sortedKeys(checkedSourceFiles(checked)),
		CompiledFiles: []string{}, CapabilityBindings: []api2.CapabilityBinding{},
	}
	for _, binding := range bindings {
		artifact.CapabilityBindings = append(artifact.CapabilityBindings, api2.CapabilityBinding{
			CapabilityID: binding.CapabilityID, DependencyID: binding.DependencyID,
			StablePackageID: binding.StablePackageID, Owner: binding.Owner,
			CallableID: binding.CallableID, Kind: binding.Kind, Effect: binding.Effect,
			InputSchemaRef: binding.InputSchemaRef, OutputSchemaRef: binding.OutputSchemaRef,
		})
	}
	for _, context := range contexts {
		artifact.ContextBindings = append(artifact.ContextBindings, api2.ContextBinding{
			Name: context.Name, DependencyID: context.DependencyID,
			StablePackageID: context.StablePackageID, SchemaID: context.SchemaID,
			Dialect: context.Dialect, SchemaPath: context.SchemaPath, Pointer: context.Pointer,
		})
	}
	sort.SliceStable(artifact.ContextBindings, func(i, j int) bool {
		return artifact.ContextBindings[i].Name < artifact.ContextBindings[j].Name
	})
	for _, binding := range evidence {
		artifact.EvidenceGuarantees = append(artifact.EvidenceGuarantees, api2.EvidenceGuaranteeBinding{
			PredicateID: binding.PredicateID, Parameter: binding.Parameter,
			Guarantee: binding.Guarantee, DependencyID: binding.DependencyID,
			StablePackageID: binding.StablePackageID, ExportID: binding.ExportID,
			Owner: binding.Owner, SourcePath: binding.SourcePath,
		})
	}
	scripts, scriptFiles, scriptDiagnostics := assembleScripts(checked)
	if hasError(scriptDiagnostics) {
		return artifact, nil, scriptDiagnostics
	}
	artifact.Scripts = scripts
	for path, data := range scriptFiles {
		files[path] = data
		artifact.CompiledFiles = append(artifact.CompiledFiles, path)
	}
	if checked.Procedure != nil {
		procedureBytes, err := procedureJSON(checked.Procedure)
		if err != nil {
			return artifact, nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_ASSEMBLY_INVALID", Path: checked.Procedure.Path, Message: err.Error()}}
		}
		files[base+"procedure.json"] = procedureBytes
		artifact.CompiledFiles = append(artifact.CompiledFiles, base+"procedure.json")
	}
	ingress, err := canonicalJSON(map[string]any{"operations": []any{}})
	if err != nil {
		return artifact, nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_ASSEMBLY_INVALID", Path: base + "ingress-links.json", Message: err.Error()}}
	}
	files[base+"ingress-links.json"] = ingress
	artifact.CompiledFiles = append(artifact.CompiledFiles, base+"ingress-links.json")
	if checked.RequestSchema != nil {
		descriptor, resources, schemaDiagnostics := assembleRequestSchema(checked)
		if len(schemaDiagnostics) > 0 {
			return artifact, nil, schemaDiagnostics
		}
		artifact.RequestSchema = descriptor
		descriptorBytes, err := canonicalJSON(descriptor)
		if err != nil {
			return artifact, nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_ASSEMBLY_INVALID", Path: base + "request-schema/descriptor.json", Message: err.Error()}}
		}
		files[base+"request-schema/descriptor.json"] = descriptorBytes
		artifact.CompiledFiles = append(artifact.CompiledFiles, base+"request-schema/descriptor.json")
		for path, data := range resources {
			files[path] = data
			artifact.CompiledFiles = append(artifact.CompiledFiles, path)
		}
	}
	if checked.When != nil {
		checkedPath := base + "when.checked.pb"
		typesPath := base + "when.types.pb"
		files[checkedPath] = checked.When.CheckedExprWire
		files[typesPath] = checked.When.DescriptorWire
		artifact.CompiledFiles = append(artifact.CompiledFiles, checkedPath, typesPath)
		when := &api2.WhenMetadata{
			CheckedExprPath: checkedPath, DescriptorSetPath: typesPath,
			SourcePath:  "skills/" + checked.Name + "/assurance/contract.yaml",
			SourceRange: whenSourceRange(checked),
		}
		// The request-Schema location is evidence for an input-typed when only.
		// An event-only when never reads input, including on an external OAS3
		// root, so it must not claim a resolved input location.
		if checked.RequestSchema != nil && checked.When.InputReferenced {
			when.RequestSchemaRef = checked.RequestSchema.SourceRef
			location := artifact.RequestSchema.RootLocation
			when.ResolvedRequestSchemaLocation = &location
		}
		artifact.When = when
	}
	sort.Strings(artifact.CompiledFiles)
	return artifact, files, diagnostics
}

// assembleScripts emits the exact source bytes of every referenced Script and
// the canonical local G.4 files of its input/output Schema closure. Only
// referenced Scripts enter the Runtime Artifact; the Registry may declare more
// for the Host Script Execution surface. The Bundle keeps the original shared
// resources, while the Artifact carries the executable file list and closure.
func assembleScripts(checked *CheckedSkill) ([]api2.ScriptBinding, map[string][]byte, []Diagnostic) {
	if checked == nil || len(checked.ReferencedScripts) == 0 {
		return nil, nil, nil
	}
	base := "skills/" + checked.Name + "/compiled/"
	files := map[string][]byte{}
	schemaNodes := map[string]*yaml.Node{}
	schemaPaths := map[string]bool{}
	for _, script := range checked.ReferencedScripts {
		for _, closure := range []*RequestSchemaClosure{script.InputClosure, script.OutputClosure} {
			if closure == nil || closure.Root == nil {
				continue
			}
			schemaNodes[closure.Root.Path] = closure.Root.Raw
			schemaPaths[closure.Root.Path] = true
			for _, resource := range closure.Resources {
				schemaNodes[resource.Path] = resource.Raw
				schemaPaths[resource.Path] = true
			}
		}
	}
	orderedSchemas := make([]string, 0, len(schemaPaths))
	for path := range schemaPaths {
		orderedSchemas = append(orderedSchemas, path)
	}
	sort.Strings(orderedSchemas)
	schemaArtifact := map[string]string{}
	for index, path := range orderedSchemas {
		artifactPath := fmt.Sprintf("%sscripts/schemas/%d.json", base, index+1)
		data, err := schemaNodeJSON(schemaNodes[path])
		if err != nil {
			return nil, nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_ASSEMBLY_INVALID", Path: path, Message: err.Error()}}
		}
		files[artifactPath] = data
		schemaArtifact[path] = artifactPath
	}
	scripts := make([]api2.ScriptBinding, 0, len(checked.ReferencedScripts))
	for _, script := range checked.ReferencedScripts {
		sourcePath := "skills/" + checked.Name + "/" + script.File
		source, ok := checked.Files[sourcePath]
		if !ok {
			return nil, nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "SCRIPT_CONTRACT_INVALID", Path: sourcePath, Message: "Script source is absent from the Skill Package"}}
		}
		artifactPath := base + "scripts/" + script.ID + ".py"
		files[artifactPath] = source
		binding := api2.ScriptBinding{
			ScriptID: script.ID, Purpose: script.Purpose, Entrypoint: script.Entrypoint,
			SourcePath: script.File, ArtifactPath: artifactPath,
			InputSchema: scriptSchemaRef(script.InputSchema, script.InputClosure, schemaArtifact),
		}
		if script.OutputSchema != "" {
			output := scriptSchemaRef(script.OutputSchema, script.OutputClosure, schemaArtifact)
			binding.OutputSchema = &output
		}
		scripts = append(scripts, binding)
	}
	sort.SliceStable(scripts, func(i, j int) bool { return scripts[i].ScriptID < scripts[j].ScriptID })
	return scripts, files, nil
}

func scriptSchemaRef(sourcePath string, closure *RequestSchemaClosure, artifactPaths map[string]string) api2.ScriptSchemaRef {
	rootPath := sourcePath
	ref := api2.ScriptSchemaRef{SourcePath: sourcePath, Resources: []api2.ScriptSchemaResource{}}
	if closure != nil && closure.Root != nil {
		rootPath = closure.Root.Path
		ref.SchemaID = closure.Root.ID
		resources := append([]*LocalSchema{}, closure.Resources...)
		sort.SliceStable(resources, func(i, j int) bool { return resources[i].Path < resources[j].Path })
		for _, resource := range resources {
			ref.Resources = append(ref.Resources, api2.ScriptSchemaResource{
				SourcePath: packageRelativePath(resource.Path), ArtifactPath: artifactPaths[resource.Path], SchemaID: resource.ID,
			})
		}
	}
	ref.ArtifactPath = artifactPaths[rootPath]
	return ref
}

// packageRelativePath strips the `skills/<name>/` prefix from a normalized
// source path so Script Schema source references stay Package-relative.
func packageRelativePath(path string) string {
	segments := strings.SplitN(path, "/", 3)
	if len(segments) == 3 && segments[0] == "skills" {
		return segments[2]
	}
	return path
}

func assembleRequestSchema(checked *CheckedSkill) (*api2.RequestSchemaMetadata, map[string][]byte, []Diagnostic) {
	base := "skills/" + checked.Name + "/compiled/request-schema/"
	schema := checked.RequestSchema
	if schema.Dialect == "openapi-3.0" {
		// An external OAS3 root is represented by dependency identity, source file
		// and JSON Pointer only. The original OAS3 bytes stay in the pinned
		// dependency snapshot: they are never copied, projected or listed as a
		// Compiler output file (SR-013 AC-013-07 07j).
		binding := checked.ExternalRequestSchema
		if schema.External == nil || binding == nil {
			return nil, nil, []Diagnostic{{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID",
				Path: schema.SourceRef, Message: "external OAS3 requestSchema root has no linked dependency binding",
			}}
		}
		descriptor := &api2.RequestSchemaMetadata{
			SourceRef: schema.SourceRef, RootDialect: "openapi-3.0",
			RootLocation: api2.Location{
				DependencyID: binding.DependencyID,
				SourceFile:   binding.SourceFile,
				Pointer:      binding.Pointer,
			},
			Resources: append([]api2.SchemaResource{}, binding.Resources...),
		}
		return descriptor, nil, nil
	}
	if schema.Root == nil {
		return nil, nil, []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID",
			Path: schema.SourceRef, Message: "local G.4 requestSchema root is missing",
		}}
	}
	resources := map[string][]byte{}
	descriptor := &api2.RequestSchemaMetadata{
		SourceRef: schema.SourceRef, RootDialect: "g4",
		RootLocation: api2.Location{ArtifactPath: base + "g4/root.json"},
		Resources:    []api2.SchemaResource{},
	}
	if schema.Root.ID != "" {
		descriptor.RootLocation.SchemaID = schema.Root.ID
	}
	rootJSON, err := schemaNodeJSON(schema.Root.Raw)
	if err != nil {
		return nil, nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_ASSEMBLY_INVALID", Path: schema.Root.Path, Message: err.Error()}}
	}
	resources[base+"g4/root.json"] = rootJSON
	for index, resource := range schema.Resources {
		path := fmt.Sprintf("%sg4/resources/%d.json", base, index+1)
		data, err := schemaNodeJSON(resource.Raw)
		if err != nil {
			return nil, nil, []Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_ASSEMBLY_INVALID", Path: resource.Path, Message: err.Error()}}
		}
		resources[path] = data
		descriptor.Resources = append(descriptor.Resources, api2.SchemaResource{Dialect: "g4", ArtifactPath: path, SchemaID: resource.ID})
	}
	return descriptor, resources, nil
}

func whenSourceRange(checked *CheckedSkill) api2.SourceRange {
	if checked.Contract != nil && checked.Contract.When != nil {
		node := checked.Contract.When.Ref
		return api2.SourceRange{StartLine: node.Line, StartColumn: node.Column, EndLine: node.Line, EndColumn: node.Column}
	}
	return api2.SourceRange{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 1}
}

func checkedSourceFiles(checked *CheckedSkill) map[string]bool {
	files := map[string]bool{}
	if checked.Contract != nil {
		files[checked.Contract.Path] = true
	}
	if checked.Procedure != nil {
		files[checked.Procedure.Path] = true
	}
	if checked.Predicates != nil {
		files[checked.Predicates.Path] = true
	}
	if checked.Scripts != nil {
		files[checked.Scripts.Path] = true
	}
	for _, script := range checked.ReferencedScripts {
		files["skills/"+checked.Name+"/"+script.File] = true
		for _, closure := range []*RequestSchemaClosure{script.InputClosure, script.OutputClosure} {
			if closure == nil || closure.Root == nil {
				continue
			}
			files[closure.Root.Path] = true
			for _, resource := range closure.Resources {
				files[resource.Path] = true
			}
		}
	}
	if checked.RequestSchema != nil {
		if checked.RequestSchema.Dialect == "openapi-3.0" {
			// The Skill-owned entry file is the single-$ref alias; it is a real
			// author source even though no local Schema node was normalized.
			files["skills/"+checked.Name+"/"+checked.RequestSchema.SourceRef] = true
		} else if checked.RequestSchema.Root != nil {
			files[checked.RequestSchema.Root.Path] = true
			for _, resource := range checked.RequestSchema.Resources {
				files[resource.Path] = true
			}
		}
	}
	return files
}

func procedureJSON(procedure *Procedure) ([]byte, error) {
	document := map[string]any{"start": procedure.Start, "nodes": map[string]any{}}
	inputs := map[string]any{}
	for _, input := range procedure.Inputs {
		inputs[input.Name] = input.Source
	}
	if len(inputs) > 0 {
		document["inputs"] = inputs
	}
	nodes := document["nodes"].(map[string]any)
	for _, node := range procedure.Nodes {
		entry := map[string]any{}
		if node.Precondition != nil {
			stage, err := predicateStageJSON(node.Precondition)
			if err != nil {
				return nil, err
			}
			entry["precondition"] = stage
		}
		if node.Operation != nil {
			stage, err := operationStageJSON(node.Operation)
			if err != nil {
				return nil, err
			}
			entry["operation"] = stage
		}
		if node.Observation != nil {
			stage, err := observationStageJSON(node.Observation)
			if err != nil {
				return nil, err
			}
			entry["observation"] = stage
		}
		if node.Postcondition != nil {
			stage, err := predicateStageJSON(node.Postcondition)
			if err != nil {
				return nil, err
			}
			entry["postcondition"] = stage
		}
		nodes[node.ID] = entry
	}
	return canonicalJSON(document)
}

func predicateStageJSON(stage *PredicateStage) (map[string]any, error) {
	predicates := []any{}
	for _, call := range stage.Predicates {
		arguments := []any{}
		for _, argument := range call.Arguments {
			value, err := yaml.ToValue(argument)
			if err != nil {
				return nil, err
			}
			arguments = append(arguments, value)
		}
		predicates = append(predicates, map[string]any{"predicate": call.Predicate, "arguments": arguments})
	}
	entry := map[string]any{"predicates": predicates}
	if len(stage.Routes) > 0 {
		entry["routes"] = routesJSON(stage.Routes)
	}
	return entry, nil
}

func operationStageJSON(stage *OperationStage) (map[string]any, error) {
	arguments, err := yaml.ToValue(stage.Arguments)
	if err != nil {
		return nil, err
	}
	entry := map[string]any{"arguments": arguments}
	if stage.Capability != "" {
		entry["capability"] = stage.Capability
	}
	if stage.Script != "" {
		entry["script"] = stage.Script
	}
	if len(stage.Routes) > 0 {
		entry["routes"] = routesJSON(stage.Routes)
	}
	return entry, nil
}

func observationStageJSON(stage *ObservationStage) (map[string]any, error) {
	arguments, err := yaml.ToValue(stage.Arguments)
	if err != nil {
		return nil, err
	}
	entry := map[string]any{"capability": stage.Capability, "arguments": arguments}
	if len(stage.Routes) > 0 {
		entry["routes"] = routesJSON(stage.Routes)
	}
	return entry, nil
}

func routesJSON(routes []Route) map[string]any {
	result := map[string]any{}
	for _, route := range routes {
		result[route.Outcome] = route.Target
	}
	return result
}

func schemaNodeJSON(node *yaml.Node) ([]byte, error) {
	value, err := yaml.ToValue(node)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(value)
}

func canonicalJSON(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return jcs.Transform(raw)
}

func snapshotsFromRequest(request api2.BuildRequest) []Snapshot {
	snapshots := make([]Snapshot, 0, len(request.ResolvedDependencies))
	for _, dependency := range request.ResolvedDependencies {
		snapshots = append(snapshots, snapshotFromDependency(dependency))
	}
	return snapshots
}

func snapshotFromDependency(dependency api2.ResolvedDependency) Snapshot {
	files := map[string][]byte{}
	for _, file := range dependency.Files {
		files[file.Path] = file.Bytes
	}
	return Snapshot{
		Alias: dependency.DependencyID, StablePackageID: dependency.StablePackageID,
		Version: dependency.Version, Publisher: dependency.Publisher,
		InterfacePackagePath: dependency.InterfacePackagePath, Files: files,
	}
}

func closureToDependencies(closure []PackageClosure) []api2.Dependency {
	result := make([]api2.Dependency, 0, len(closure))
	for _, entry := range closure {
		result = append(result, api2.Dependency{
			DependencyID: entry.Alias, StablePackageID: entry.StablePackageID,
			Version: entry.Version, Publisher: entry.Publisher,
			CallableExports: entry.CallableExports, SchemaExports: entry.SchemaExports,
			EvidenceGuaranteeExports: entry.EvidenceGuaranteeExports,
		})
	}
	return result
}

// mergeDependencies merges the per-Skill closure projections for the same
// resolved dependency identity. Exports are unioned and sorted; an identity
// conflict for the same alias, or an export identity conflict, fails the Build.
func mergeDependencies(dependencies []api2.Dependency) ([]api2.Dependency, []api2.Diagnostic) {
	diagnostics := []api2.Diagnostic{}
	merged := []api2.Dependency{}
	index := map[string]int{}
	for _, dependency := range dependencies {
		if position, ok := index[dependency.DependencyID]; ok {
			existing := &merged[position]
			if existing.StablePackageID != dependency.StablePackageID ||
				existing.Version != dependency.Version ||
				existing.Publisher != dependency.Publisher {
				diagnostics = append(diagnostics, api2.Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_ID_MISMATCH",
					Path:    dependency.DependencyID,
					Message: "the same dependency alias resolved to conflicting identity tuples across Skills",
				})
				continue
			}
			existing.CallableExports, diagnostics = mergeCallableExports(existing.CallableExports, dependency.CallableExports, diagnostics)
			existing.SchemaExports, diagnostics = mergeSchemaExports(existing.SchemaExports, dependency.SchemaExports, diagnostics)
			existing.EvidenceGuaranteeExports, diagnostics = mergeEvidenceGuaranteeExports(existing.EvidenceGuaranteeExports, dependency.EvidenceGuaranteeExports, diagnostics)
			continue
		}
		index[dependency.DependencyID] = len(merged)
		merged = append(merged, api2.Dependency{
			DependencyID: dependency.DependencyID, StablePackageID: dependency.StablePackageID,
			Version: dependency.Version, Publisher: dependency.Publisher,
			CallableExports:          append([]api2.CallableExportRef{}, dependency.CallableExports...),
			SchemaExports:            append([]api2.SchemaExportRef{}, dependency.SchemaExports...),
			EvidenceGuaranteeExports: append([]api2.EvidenceGuaranteeExportRef{}, dependency.EvidenceGuaranteeExports...),
		})
	}
	for position := range merged {
		sort.SliceStable(merged[position].CallableExports, func(i, j int) bool {
			left, right := merged[position].CallableExports[i], merged[position].CallableExports[j]
			if left.Kind != right.Kind {
				return left.Kind < right.Kind
			}
			return left.ID < right.ID
		})
		sort.SliceStable(merged[position].SchemaExports, func(i, j int) bool {
			return merged[position].SchemaExports[i].ID < merged[position].SchemaExports[j].ID
		})
		sort.SliceStable(merged[position].EvidenceGuaranteeExports, func(i, j int) bool {
			return merged[position].EvidenceGuaranteeExports[i].ID < merged[position].EvidenceGuaranteeExports[j].ID
		})
	}
	return merged, diagnostics
}

func mergeCallableExports(existing, incoming []api2.CallableExportRef, diagnostics []api2.Diagnostic) ([]api2.CallableExportRef, []api2.Diagnostic) {
	byKey := map[string]api2.CallableExportRef{}
	for _, export := range existing {
		byKey[export.Kind+"\x00"+export.ID] = export
	}
	for _, export := range incoming {
		key := export.Kind + "\x00" + export.ID
		if previous, ok := byKey[key]; ok {
			if previous.Owner != export.Owner {
				diagnostics = append(diagnostics, api2.Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_OWNER_MISMATCH",
					Path: export.ID, Message: "the same Callable export has conflicting owners across Skills",
				})
			}
			continue
		}
		byKey[key] = export
	}
	result := make([]api2.CallableExportRef, 0, len(byKey))
	for _, export := range byKey {
		result = append(result, export)
	}
	return result, diagnostics
}

func mergeSchemaExports(existing, incoming []api2.SchemaExportRef, diagnostics []api2.Diagnostic) ([]api2.SchemaExportRef, []api2.Diagnostic) {
	byID := map[string]api2.SchemaExportRef{}
	for _, export := range existing {
		byID[export.ID] = export
	}
	for _, export := range incoming {
		if previous, ok := byID[export.ID]; ok {
			if previous.Dialect != export.Dialect {
				diagnostics = append(diagnostics, api2.Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID",
					Path: export.ID, Message: "the same Schema export has conflicting dialects across Skills",
				})
			}
			continue
		}
		byID[export.ID] = export
	}
	result := make([]api2.SchemaExportRef, 0, len(byID))
	for _, export := range byID {
		result = append(result, export)
	}
	return result, diagnostics
}

func mergeEvidenceGuaranteeExports(existing, incoming []api2.EvidenceGuaranteeExportRef, diagnostics []api2.Diagnostic) ([]api2.EvidenceGuaranteeExportRef, []api2.Diagnostic) {
	byID := map[string]api2.EvidenceGuaranteeExportRef{}
	for _, export := range existing {
		byID[export.ID] = export
	}
	for _, export := range incoming {
		if previous, ok := byID[export.ID]; ok {
			if previous.Owner != export.Owner {
				diagnostics = append(diagnostics, api2.Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_OWNER_MISMATCH",
					Path: export.ID, Message: "the same Evidence guarantee export has conflicting owners across Skills",
				})
			}
			if previous.SourcePath != export.SourcePath {
				diagnostics = append(diagnostics, api2.Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_FILE_UNEXPECTED",
					Path: export.ID, Message: "the same Evidence guarantee export has conflicting source paths across Skills",
				})
			}
			continue
		}
		byID[export.ID] = export
	}
	result := make([]api2.EvidenceGuaranteeExportRef, 0, len(byID))
	for _, export := range byID {
		result = append(result, export)
	}
	return result, diagnostics
}

func roleForPath(path string) string {
	switch {
	case bytes.HasSuffix([]byte(path), []byte("/when.checked.pb")):
		return "when-checked-expr"
	case bytes.HasSuffix([]byte(path), []byte("/when.types.pb")):
		return "when-descriptor-set"
	case bytes.HasSuffix([]byte(path), []byte("/request-schema/descriptor.json")):
		return "request-schema-descriptor"
	case bytes.HasSuffix([]byte(path), []byte("/request-schema/g4/root.json")):
		return "request-schema-g4-root"
	case bytes.Contains([]byte(path), []byte("/request-schema/g4/resources/")):
		return "request-schema-g4-resource"
	case bytes.Contains([]byte(path), []byte("/scripts/schemas/")):
		return "script-schema"
	case bytes.Contains([]byte(path), []byte("/scripts/")):
		return "script-source"
	case bytes.HasSuffix([]byte(path), []byte("/procedure.json")):
		return "procedure"
	case bytes.HasSuffix([]byte(path), []byte("/ingress-links.json")):
		return "ingress-links"
	}
	return "procedure"
}

func failedResult(diagnostics []api2.Diagnostic) api2.BuildResult {
	return api2.BuildResult{
		APIVersion: api2.BuildResultAPIVersion, Success: false,
		Diagnostics: diagnostics, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{},
	}
}

func convertDiagnostics(diagnostics []Diagnostic) []api2.Diagnostic {
	converted := make([]api2.Diagnostic, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		converted = append(converted, api2.Diagnostic{
			Severity: diagnostic.Severity, Phase: diagnostic.Phase, Code: diagnostic.Code,
			Path: diagnostic.Path, Line: diagnostic.Line, Column: diagnostic.Column, Message: diagnostic.Message,
		})
	}
	return converted
}

func hasError(diagnostics []Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == "error" {
			return true
		}
	}
	return false
}

func apiHasError(diagnostics []api2.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == "error" {
			return true
		}
	}
	return false
}

func sortedKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
