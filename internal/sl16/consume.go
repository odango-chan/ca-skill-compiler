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
