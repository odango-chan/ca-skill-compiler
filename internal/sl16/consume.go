package sl16

// Runtime-side Context recovery for the /2 Artifact.
//
// The artifact only carries the Context name, dependency identity, Schema ID
// and dialect/path/pointer. A Runtime necessarily holds the pinned Interface
// Package snapshot, so it must re-check those five values against the Publisher
// export instead of trusting the Compiler manifest. This function is that
// consumer-side check and is exercised from tests/runtime with only artifact
// bytes plus pinned snapshots.
//
// Context names are scoped to one Skill (`skills[].contextBindings[]`); two
// Skills may legitimately use the same name for different dependencies.

import (
	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	yaml "github.com/odango-chan/ca-skill-compiler/internal/compiler/yamlast"
)

// RecoveredContext is one Context name resolved back to its exact exported
// Schema root.
type RecoveredContext struct {
	Name            string
	DependencyID    string
	StablePackageID string
	Version         string
	Publisher       api2.Publisher
	SchemaID        string
	Dialect         string
	SchemaPath      string
	Pointer         string
	Root            *yaml.Node
}

// RecoverContextBindings validates every skills[].contextBindings[] entry of an
// Artifact manifest against the pinned Interface Package snapshots and returns
// the exact exported Schema root for each Skill's Context names:
// map[skillName]map[contextName]RecoveredContext.
func RecoverContextBindings(manifest api2.ArtifactManifest, snapshots []Snapshot) (map[string]map[string]RecoveredContext, []api2.Diagnostic) {
	// Validate the manifest before projecting it into lookup maps: duplicate
	// dependencyClosure entries and duplicate Context names must fail closed
	// rather than be silently overwritten or ignored.
	if manifestDiagnostics := api2.ValidateArtifactManifest(manifest); len(manifestDiagnostics) > 0 {
		return nil, manifestDiagnostics
	}
	diagnostics := []api2.Diagnostic{}
	byAlias := map[string]Snapshot{}
	for _, snapshot := range snapshots {
		if _, exists := byAlias[snapshot.Alias]; exists {
			diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_ID_MISMATCH", snapshot.Alias, "duplicate pinned snapshot alias"))
			return nil, diagnostics
		}
		byAlias[snapshot.Alias] = snapshot
	}
	closure := map[string]api2.Dependency{}
	for _, dependency := range manifest.DependencyClosure {
		if _, exists := closure[dependency.DependencyID]; exists {
			diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_DUPLICATE", dependency.DependencyID, "duplicate dependencyClosure entry"))
			return nil, diagnostics
		}
		closure[dependency.DependencyID] = dependency
	}
	recovered := map[string]map[string]RecoveredContext{}
	for _, skill := range manifest.Skills {
		if recovered[skill.Name] == nil {
			recovered[skill.Name] = map[string]RecoveredContext{}
		}
		contexts := recovered[skill.Name]
		for _, binding := range skill.ContextBindings {
			if _, exists := contexts[binding.Name]; exists {
				diagnostics = append(diagnostics, consumerDiagnostic("CONTEXT_SCHEMA_MISMATCH", binding.Name,
					"Skill "+skill.Name+" declares the same Context name more than once"))
				continue
			}
			dependency, ok := closure[binding.DependencyID]
			if !ok {
				diagnostics = append(diagnostics, consumerDiagnostic("CONTEXT_SCHEMA_MISMATCH", binding.Name, "Context dependency is absent from dependencyClosure"))
				continue
			}
			if dependency.StablePackageID != binding.StablePackageID {
				diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_ID_MISMATCH", binding.Name, "Context dependency identity disagrees with dependencyClosure"))
				continue
			}
			snapshot, ok := byAlias[binding.DependencyID]
			if !ok {
				diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_SNAPSHOT_MISSING", binding.Name, "pinned Interface Package snapshot is missing: "+binding.DependencyID))
				continue
			}
			// The pinned snapshot must satisfy the full identity tuple the
			// Artifact promises: alias + stablePackageId + version + publisher.
			if snapshot.StablePackageID != binding.StablePackageID {
				diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_ID_MISMATCH", binding.Name, "pinned snapshot identity disagrees with the Artifact"))
				continue
			}
			if snapshot.Version != dependency.Version {
				diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_ID_MISMATCH", binding.Name, "pinned snapshot version disagrees with dependencyClosure"))
				continue
			}
			if snapshot.Publisher != dependency.Publisher {
				diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_PUBLISHER_MISMATCH", binding.Name, "pinned snapshot publisher disagrees with dependencyClosure"))
				continue
			}
			resolved, snapshotDiagnostics := decodeSnapshot(snapshot)
			if hasError(snapshotDiagnostics) || resolved.manifest == nil {
				diagnostics = append(diagnostics, convertDiagnostics(snapshotDiagnostics)...)
				continue
			}
			export, ok := schemaExport(*resolved.manifest, binding.SchemaID)
			if !ok {
				diagnostics = append(diagnostics, consumerDiagnostic("CONTEXT_SCHEMA_MISMATCH", binding.Name, "Context Schema id is not exported by the pinned Interface Package: "+binding.SchemaID))
				continue
			}
			if export.Dialect != binding.Dialect {
				diagnostics = append(diagnostics, consumerDiagnostic("CONTEXT_SCHEMA_MISMATCH", binding.Name, "Context dialect disagrees with the pinned Interface Package export"))
				continue
			}
			if export.Path != binding.SchemaPath {
				diagnostics = append(diagnostics, consumerDiagnostic("CONTEXT_SCHEMA_MISMATCH", binding.Name, "Context schemaPath disagrees with the pinned Interface Package export"))
				continue
			}
			if export.Pointer != binding.Pointer {
				diagnostics = append(diagnostics, consumerDiagnostic("CONTEXT_SCHEMA_MISMATCH", binding.Name, "Context pointer disagrees with the pinned Interface Package export"))
				continue
			}
			index := newSnapshotSchemaIndex(snapshot, resolved.manifest.Exports, allowedSnapshotFiles(*resolved.manifest, snapshot.InterfacePackagePath))
			root, problem := index.exportedRoot(binding.SchemaPath, binding.Pointer)
			if problem != "" {
				diagnostics = append(diagnostics, consumerDiagnostic("CONTEXT_SCHEMA_MISMATCH", binding.Name, problem))
				continue
			}
			contexts[binding.Name] = RecoveredContext{
				Name: binding.Name, DependencyID: binding.DependencyID, StablePackageID: binding.StablePackageID,
				Version: snapshot.Version, Publisher: snapshot.Publisher,
				SchemaID: binding.SchemaID, Dialect: binding.Dialect,
				SchemaPath: binding.SchemaPath, Pointer: binding.Pointer, Root: root,
			}
		}
	}
	return recovered, diagnostics
}

func consumerDiagnostic(code, path, message string) api2.Diagnostic {
	return api2.Diagnostic{Severity: "error", Phase: "C_STATIC", Code: code, Path: path, Message: message}
}

// RecoveredRequestSchema is one Skill requestSchema root recovered from the
// Artifact. A local G.4 root is a Compiler-emitted artifact file; an external
// OAS3 root is resolved back inside the pinned dependency snapshot so the Host
// reads the original bytes instead of a copy.
type RecoveredRequestSchema struct {
	SourceRef       string
	Dialect         string
	DependencyID    string
	StablePackageID string
	Version         string
	Publisher       api2.Publisher
	ArtifactPath    string
	SourceFile      string
	Pointer         string
	Root            *yaml.Node
}

// RecoverRequestSchemaRoots re-checks every skills[].requestSchema entry of an
// Artifact manifest against the pinned Interface Package snapshots. It is the
// Runtime/Verify consumer of AC-013-06/07: an external OAS3 root is only
// accepted when the pinned snapshot still exposes exactly the recorded
// dependency identity, source file, JSON Pointer and OAS 3.0 dialect, and the
// decoded root node comes from the snapshot itself.
func RecoverRequestSchemaRoots(manifest api2.ArtifactManifest, snapshots []Snapshot) (map[string]RecoveredRequestSchema, []api2.Diagnostic) {
	if manifestDiagnostics := api2.ValidateArtifactManifest(manifest); len(manifestDiagnostics) > 0 {
		return nil, manifestDiagnostics
	}
	diagnostics := []api2.Diagnostic{}
	byAlias := map[string]Snapshot{}
	for _, snapshot := range snapshots {
		if _, exists := byAlias[snapshot.Alias]; exists {
			diagnostics = append(diagnostics, consumerDiagnostic("DEPENDENCY_ID_MISMATCH", snapshot.Alias, "duplicate pinned snapshot alias"))
			return nil, diagnostics
		}
		byAlias[snapshot.Alias] = snapshot
	}
	closure := map[string]api2.Dependency{}
	for _, dependency := range manifest.DependencyClosure {
		closure[dependency.DependencyID] = dependency
	}
	recovered := map[string]RecoveredRequestSchema{}
	for _, skill := range manifest.Skills {
		descriptor := skill.RequestSchema
		if descriptor == nil {
			continue
		}
		entry := RecoveredRequestSchema{SourceRef: descriptor.SourceRef, Dialect: descriptor.RootDialect}
		if descriptor.RootDialect == "g4" {
			entry.ArtifactPath = descriptor.RootLocation.ArtifactPath
			recovered[skill.Name] = entry
			continue
		}
		root, problem := recoverOAS3Location(descriptor.RootLocation, closure, byAlias)
		if problem != "" {
			diagnostics = append(diagnostics, consumerDiagnostic("SCHEMA_INVALID", skill.Name, "requestSchema root cannot be recovered: "+problem))
			continue
		}
		entry.DependencyID = descriptor.RootLocation.DependencyID
		entry.SourceFile = descriptor.RootLocation.SourceFile
		entry.Pointer = descriptor.RootLocation.Pointer
		if dependency, ok := closure[entry.DependencyID]; ok {
			entry.StablePackageID = dependency.StablePackageID
			entry.Version = dependency.Version
			entry.Publisher = dependency.Publisher
		}
		entry.Root = root
		recovered[skill.Name] = entry
		for _, resource := range descriptor.Resources {
			if _, problem := recoverOAS3Location(api2.Location{
				DependencyID: resource.DependencyID, SourceFile: resource.SourceFile, Pointer: resource.Pointer,
			}, closure, byAlias); problem != "" {
				diagnostics = append(diagnostics, consumerDiagnostic("SCHEMA_INVALID", skill.Name,
					"requestSchema resource cannot be recovered: "+problem))
			}
		}
	}
	return recovered, diagnostics
}

// recoverOAS3Location re-checks one external OAS3 reference against the pinned
// snapshot and returns the exact node it selects. Location identity is
// dependency alias + stablePackageId + version + publisher + source file +
// JSON Pointer + openapi-3.0 dialect.
func recoverOAS3Location(location api2.Location, closure map[string]api2.Dependency, byAlias map[string]Snapshot) (*yaml.Node, string) {
	if location.DependencyID == "" || location.SourceFile == "" || location.Pointer == "" {
		return nil, "external location is incomplete"
	}
	dependency, ok := closure[location.DependencyID]
	if !ok {
		return nil, "dependency is absent from dependencyClosure: " + location.DependencyID
	}
	if !hasAPI2SchemaDialect(dependency.SchemaExports, "openapi-3.0") {
		return nil, "dependencyClosure declares no openapi-3.0 Schema export for " + location.DependencyID
	}
	snapshot, ok := byAlias[location.DependencyID]
	if !ok {
		return nil, "pinned snapshot is missing: " + location.DependencyID
	}
	if snapshot.StablePackageID != dependency.StablePackageID {
		return nil, "pinned snapshot package id disagrees with dependencyClosure"
	}
	if snapshot.Version != dependency.Version {
		return nil, "pinned snapshot version disagrees with dependencyClosure"
	}
	if snapshot.Publisher != dependency.Publisher {
		return nil, "pinned snapshot publisher disagrees with dependencyClosure"
	}
	resolved, snapshotDiagnostics := decodeSnapshot(snapshot)
	if hasError(snapshotDiagnostics) || resolved.manifest == nil {
		return nil, "pinned snapshot is invalid"
	}
	export, ok := oas3ExportAt(*resolved.manifest, location.SourceFile, location.Pointer)
	if !ok {
		return nil, "pinned Interface Package does not export this OAS3 source file and pointer"
	}
	if export.ID == "" {
		return nil, "pinned Interface Package export has no id"
	}
	index := newSnapshotSchemaIndex(snapshot, resolved.manifest.Exports, allowedSnapshotFiles(*resolved.manifest, snapshot.InterfacePackagePath))
	node, problem := index.exportedRoot(location.SourceFile, location.Pointer)
	if problem != "" {
		return nil, problem
	}
	return node, ""
}

func oas3ExportAt(pkg api2.InterfacePackage, path, pointer string) (api2.Export, bool) {
	for _, export := range pkg.Exports {
		if export.Kind != "schema" || export.Dialect != "openapi-3.0" {
			continue
		}
		if export.Path == path && export.Pointer == pointer {
			return export, true
		}
	}
	return api2.Export{}, false
}

func hasAPI2SchemaDialect(exports []api2.SchemaExportRef, dialect string) bool {
	for _, export := range exports {
		if export.Dialect == dialect {
			return true
		}
	}
	return false
}
