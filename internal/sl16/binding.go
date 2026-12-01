package sl16

// Capability -> Callable static linking against Publisher Interface Packages.
//
// The author source only names Capability ids. The Compiler resolves each use
// point inside the Skill's explicit dependency closure, requires exactly one
// Capability export and exactly one Callable membership, and emits the internal
// binding. Callable ids and Provider backend ids never reach the author source.

import (
	"sort"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

// Snapshot is one caller-resolved immutable Interface Package snapshot.
type Snapshot struct {
	Alias                string
	StablePackageID      string
	Version              string
	Publisher            api2.Publisher
	InterfacePackagePath string
	Files                map[string][]byte
}

// CapabilityBinding is the unique internal Capability to Callable mapping.
type CapabilityBinding struct {
	CapabilityID    string
	DependencyID    string
	StablePackageID string
	Owner           string
	CallableID      string
	Kind            string
	Effect          string
	InputSchemaRef  string
	OutputSchemaRef string
}

// PackageClosure is one resolved dependency in the closure projection.
type PackageClosure struct {
	Alias                    string
	StablePackageID          string
	Version                  string
	Publisher                api2.Publisher
	CallableExports          []api2.CallableExportRef
	SchemaExports            []api2.SchemaExportRef
	EvidenceGuaranteeExports []api2.EvidenceGuaranteeExportRef
	SchemaOnly               bool
}

type resolvedSnapshot struct {
	snapshot Snapshot
	manifest *api2.InterfacePackage
}

type capabilityUse struct {
	id   string
	kind string
}

// LinkResult is the complete static Link output for one Skill.
type LinkResult struct {
	Capabilities []CapabilityBinding
	Contexts     []ContextBinding
	Evidence     []EvidenceGuaranteeBinding
	Closure      []PackageClosure
}

// Link resolves every Procedure Capability use, every Contract.contexts entry,
// every Predicate Evidence guarantee, every referenced Script and an external
// OpenAPI 3.0 requestSchema root to its exact dependency / package / local
// registry target. Capability binding emission is unique per Capability id, but
// every Procedure use is still stage checked: an operation and an observation
// that name the same Capability may never hide a phase conflict behind the first
// successful use.
func Link(skill *CheckedSkill, snapshots []Snapshot) (LinkResult, []Diagnostic) {
	diagnostics := []Diagnostic{}
	result := LinkResult{}
	if skill == nil || skill.Contract == nil {
		return result, diagnostics
	}
	resolved, resolveDiagnostics := resolveSnapshots(skill, snapshots)
	diagnostics = append(diagnostics, resolveDiagnostics...)
	externalBinding, externalClosures, externalDiagnostics := linkExternalRequestSchema(skill, resolved)
	diagnostics = append(diagnostics, externalDiagnostics...)
	if externalBinding != nil {
		skill.ExternalRequestSchema = externalBinding
	}

	uses := []capabilityUse{}
	if skill.Procedure != nil {
		for _, node := range skill.Procedure.Nodes {
			if node.Operation != nil && node.Operation.Capability != "" {
				uses = append(uses, capabilityUse{id: node.Operation.Capability, kind: "operation"})
			}
			if node.Observation != nil && node.Observation.Capability != "" {
				uses = append(uses, capabilityUse{id: node.Observation.Capability, kind: "observation"})
			}
		}
	}
	sort.SliceStable(uses, func(i, j int) bool { return uses[i].id < uses[j].id })

	bindings := []CapabilityBinding{}
	emitted := map[string]bool{}
	usedCallables := map[string]map[string]bool{}
	usedSchemas := map[string]map[string]bool{}
	usedGuarantees := map[string]map[string]bool{}
	for _, use := range uses {
		binding, problem, ok := resolveCapability(use, resolved, skill.Contract.Path)
		if problem != nil {
			diagnostics = append(diagnostics, *problem)
			continue
		}
		if !ok {
			continue
		}
		markUsed(usedCallables, binding.DependencyID, binding.CallableID)
		markUsed(usedSchemas, binding.DependencyID, binding.InputSchemaRef)
		markUsed(usedSchemas, binding.DependencyID, binding.OutputSchemaRef)
		if !emitted[use.id] {
			emitted[use.id] = true
			bindings = append(bindings, binding)
		}
	}
	contexts, contextSchemaRefs, contextDiagnostics := linkContexts(skill, resolved)
	diagnostics = append(diagnostics, contextDiagnostics...)
	for dependencyID, schemaIDs := range contextSchemaRefs {
		for schemaID := range schemaIDs {
			markUsed(usedSchemas, dependencyID, schemaID)
		}
	}
	evidence, evidenceDiagnostics := linkPredicateEvidence(skill, resolved)
	diagnostics = append(diagnostics, evidenceDiagnostics...)
	for _, binding := range evidence {
		markUsed(usedGuarantees, binding.DependencyID, binding.ExportID)
	}
	// Argument and Predicate-signature semantics need the linked Callable
	// Input/Output Schemas, the resolved Context bindings and the local Script
	// registry, so they run here rather than in the package-independent Check pass.
	if !hasError(diagnostics) {
		diagnostics = append(diagnostics, validateProcedureArguments(skill, resolved, bindings, contexts)...)
	}
	closure := closureProjection(resolved, usedCallables, usedSchemas, usedGuarantees)
	closure = append(closure, externalClosures...)
	result = LinkResult{
		Capabilities: bindings,
		Contexts:     contexts,
		Evidence:     evidence,
		Closure:      closure,
	}
	return result, sortedDiagnostics(diagnostics)
}

// LinkCapabilities keeps the narrower historical projection used by focused
// tests; Build uses Link so Evidence, Script and external requestSchema facts
// never diverge.
func LinkCapabilities(skill *CheckedSkill, snapshots []Snapshot) ([]CapabilityBinding, []ContextBinding, []PackageClosure, []Diagnostic) {
	result, diagnostics := Link(skill, snapshots)
	return result.Capabilities, result.Contexts, result.Closure, diagnostics
}

func markUsed(set map[string]map[string]bool, dependencyID, id string) {
	if id == "" {
		return
	}
	if set[dependencyID] == nil {
		set[dependencyID] = map[string]bool{}
	}
	set[dependencyID][id] = true
}

func resolveSnapshots(skill *CheckedSkill, snapshots []Snapshot) ([]resolvedSnapshot, []Diagnostic) {
	diagnostics := []Diagnostic{}
	byAlias := map[string]Snapshot{}
	for _, snapshot := range snapshots {
		if existing, ok := byAlias[snapshot.Alias]; ok {
			// Last-one-wins would let a caller swap the pinned bytes behind the
			// same alias, so a duplicate alias fails the Build closed. The
			// Runtime recovery entry already applies the same rule.
			if existing.StablePackageID != snapshot.StablePackageID ||
				existing.Version != snapshot.Version ||
				existing.Publisher != snapshot.Publisher {
				diagnostics = append(diagnostics, Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_ID_MISMATCH",
					Path:    skill.Contract.Path,
					Message: "the same dependency alias resolved to two different immutable snapshots: " + snapshot.Alias,
				})
				continue
			}
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_ID_MISMATCH",
				Path:    skill.Contract.Path,
				Message: "the same dependency alias was resolved more than once: " + snapshot.Alias,
			})
			continue
		}
		byAlias[snapshot.Alias] = snapshot
	}
	resolved := []resolvedSnapshot{}
	declared := map[string]bool{}
	for _, dependency := range skill.Contract.Dependencies {
		declared[dependency.Alias] = true
		snapshot, ok := byAlias[dependency.Alias]
		if !ok {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_SNAPSHOT_MISSING",
				Path: skill.Contract.Path, Line: dependency.Ref.Line, Column: dependency.Ref.Column,
				Message: "Contract declares a dependency alias with no resolved snapshot: " + dependency.Alias,
			})
			continue
		}
		if snapshot.StablePackageID != dependency.PackageID {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_ID_MISMATCH",
				Path: skill.Contract.Path, Line: dependency.Ref.Line, Column: dependency.Ref.Column,
				Message: "resolved snapshot package id does not match the Contract alias: " + dependency.Alias,
			})
			continue
		}
		candidate, snapshotDiagnostics := decodeSnapshot(snapshot)
		diagnostics = append(diagnostics, snapshotDiagnostics...)
		if candidate.manifest == nil {
			continue
		}
		resolved = append(resolved, candidate)
	}
	for _, snapshot := range snapshots {
		if !declared[snapshot.Alias] {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "warning", Phase: "C_WARNING", Code: "UNUSED_DEPENDENCY",
				Path:    skill.Contract.Path,
				Message: "resolved dependency snapshot is not declared by the Skill Contract: " + snapshot.Alias,
			})
		}
	}
	return resolved, diagnostics
}

// decodeSnapshot is the single snapshot identity gate shared by Build and
// DependencyInspection: manifest bytes, Interface Package validation, the exact
// identity tuple, and the manifest files[] snapshot closure.
func decodeSnapshot(snapshot Snapshot) (resolvedSnapshot, []Diagnostic) {
	diagnostics := []Diagnostic{}
	data, ok := snapshot.Files[snapshot.InterfacePackagePath]
	if !ok {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_SNAPSHOT_MISSING",
			Path:    snapshot.InterfacePackagePath,
			Message: "interface package manifest is missing from the dependency snapshot",
		})
		return resolvedSnapshot{}, diagnostics
	}
	manifest, err := api2.DecodeInterfacePackageJSON(data)
	if err != nil {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID",
			Path: snapshot.InterfacePackagePath, Message: "interface package manifest is not valid: " + err.Error(),
		})
		return resolvedSnapshot{}, diagnostics
	}
	for _, manifestDiagnostic := range api2.ValidateInterfacePackage(manifest) {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: manifestDiagnostic.Severity, Phase: manifestDiagnostic.Phase,
			Code: manifestDiagnostic.Code, Path: snapshot.InterfacePackagePath,
			Line: manifestDiagnostic.Line, Column: manifestDiagnostic.Column, Message: manifestDiagnostic.Message,
		})
	}
	if manifest.PackageID != snapshot.StablePackageID || manifest.Version != snapshot.Version {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_ID_MISMATCH",
			Path:    snapshot.InterfacePackagePath,
			Message: "interface package stable id or version does not match the resolved snapshot",
		})
	}
	if manifest.Publisher != snapshot.Publisher {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_PUBLISHER_MISMATCH",
			Path:    snapshot.InterfacePackagePath,
			Message: "interface package publisher does not match the resolved snapshot publisher",
		})
	}
	if manifest.LanguageTarget != api2.LanguageTarget {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_LANGUAGE_TARGET_MISMATCH",
			Path:    snapshot.InterfacePackagePath,
			Message: "interface package languageTarget does not match the only supported language target",
		})
	}
	diagnostics = append(diagnostics, manifestFilesPresent(manifest, snapshot)...)
	diagnostics = append(diagnostics, unexpectedSnapshotFiles(manifest, snapshot)...)
	return resolvedSnapshot{snapshot: snapshot, manifest: &manifest}, diagnostics
}

func allowedSnapshotFiles(manifest api2.InterfacePackage, interfacePackagePath string) map[string]bool {
	allowed := map[string]bool{interfacePackagePath: true}
	for _, file := range manifest.Files {
		allowed[file.Path] = true
	}
	return allowed
}

// unexpectedSnapshotFiles enforces the Publisher file closure: the immutable
// snapshot may carry the manifest and files declared by manifest.files[], but
// no other file. An undeclared file could otherwise be reached by $ref while
// remaining unreproducible from the formal Package.
func unexpectedSnapshotFiles(manifest api2.InterfacePackage, snapshot Snapshot) []Diagnostic {
	diagnostics := []Diagnostic{}
	allowed := allowedSnapshotFiles(manifest, snapshot.InterfacePackagePath)
	for path := range snapshot.Files {
		if !allowed[path] {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_FILE_UNEXPECTED",
				Path:    snapshot.InterfacePackagePath,
				Message: "dependency snapshot carries a file that the Interface Package does not declare: " + path,
			})
		}
	}
	return diagnostics
}

func manifestFilesPresent(manifest api2.InterfacePackage, snapshot Snapshot) []Diagnostic {
	diagnostics := []Diagnostic{}
	for _, file := range manifest.Files {
		if _, ok := snapshot.Files[file.Path]; !ok {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_FILE_MISSING",
				Path:    snapshot.InterfacePackagePath,
				Message: "interface package declares a file that is absent from the immutable snapshot: " + file.Path,
			})
		}
	}
	return diagnostics
}

func resolveCapability(use capabilityUse, resolved []resolvedSnapshot, contractPath string) (CapabilityBinding, *Diagnostic, bool) {
	type match struct {
		packageIndex int
		capability   api2.Export
	}
	matches := []match{}
	for index, candidate := range resolved {
		for _, export := range candidate.manifest.Exports {
			if export.Kind == "capability" && export.ID == use.id {
				matches = append(matches, match{packageIndex: index, capability: export})
			}
		}
	}
	if len(matches) == 0 {
		return CapabilityBinding{}, &Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_UNRESOLVED",
			Path:    contractPath,
			Message: "Capability is not exported by any dependency in the Skill closure: " + use.id,
		}, false
	}
	if len(matches) > 1 {
		return CapabilityBinding{}, &Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_AMBIGUOUS",
			Path:    contractPath,
			Message: "Capability is exported by more than one dependency: " + use.id,
		}, false
	}
	selected := matches[0]
	candidate := resolved[selected.packageIndex]
	capability := selected.capability
	if len(capability.Callables) != 1 {
		return CapabilityBinding{}, &Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_CALLABLE_CARDINALITY_INVALID",
			Path:    candidate.snapshot.InterfacePackagePath,
			Message: "Capability must have exactly one Callable membership: " + use.id,
		}, false
	}
	callableID := capability.Callables[0]
	callableMembership := map[string]int{}
	for _, export := range candidate.manifest.Exports {
		if export.Kind != "capability" {
			continue
		}
		for _, member := range export.Callables {
			callableMembership[member]++
		}
	}
	var callable *api2.Export
	for index := range candidate.manifest.Exports {
		export := candidate.manifest.Exports[index]
		if export.Kind == "callable" && export.ID == callableID {
			callable = &export
			break
		}
	}
	if callable == nil {
		return CapabilityBinding{}, &Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_UNRESOLVED",
			Path:    candidate.snapshot.InterfacePackagePath,
			Message: "Capability membership resolves to a missing Callable: " + callableID,
		}, false
	}
	if callableMembership[callableID] != 1 {
		return CapabilityBinding{}, &Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "CALLABLE_CAPABILITY_CARDINALITY_INVALID",
			Path:    candidate.snapshot.InterfacePackagePath,
			Message: "Callable belongs to more than one Skill-facing Capability: " + callableID,
		}, false
	}
	if capability.Owner != callable.Owner {
		return CapabilityBinding{}, &Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_OWNER_MISMATCH",
			Path:    candidate.snapshot.InterfacePackagePath,
			Message: "Capability and Callable owners disagree: " + use.id,
		}, false
	}
	switch use.kind {
	case "operation":
		if callable.CallableKind != "operation" {
			return CapabilityBinding{}, &Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_PHASE_KIND_MISMATCH",
				Path:    candidate.snapshot.InterfacePackagePath,
				Message: "operation stage is bound to a non-operation Callable: " + callableID,
			}, false
		}
	case "observation":
		if callable.CallableKind != "observation" || callable.Effect != "READ" {
			return CapabilityBinding{}, &Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_PHASE_KIND_MISMATCH",
				Path:    candidate.snapshot.InterfacePackagePath,
				Message: "observation stage requires an observation Callable with Effect=READ: " + callableID,
			}, false
		}
	}
	schemaExports := map[string]bool{}
	for _, export := range candidate.manifest.Exports {
		if export.Kind == "schema" {
			schemaExports[export.ID] = true
		}
	}
	if !schemaExports[callable.InputSchemaRef] || !schemaExports[callable.OutputSchemaRef] {
		return CapabilityBinding{}, &Diagnostic{
			Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_SCHEMA_MISMATCH",
			Path:    candidate.snapshot.InterfacePackagePath,
			Message: "Callable Schema references do not resolve inside its package: " + callableID,
		}, false
	}
	return CapabilityBinding{
		CapabilityID: use.id, DependencyID: candidate.snapshot.Alias,
		StablePackageID: candidate.snapshot.StablePackageID, Owner: callable.Owner,
		CallableID: callableID, Kind: callable.CallableKind, Effect: callable.Effect,
		InputSchemaRef: callable.InputSchemaRef, OutputSchemaRef: callable.OutputSchemaRef,
	}, nil, true
}

// closureProjection keeps only the dependency packages and exports actually
// referenced by a checked Capability binding or Context. Runtime builds its
// Callable allowlist and Schema closure from this projection, so an unused
// declared package or an unbound Callable export must not leak into it.
func closureProjection(resolved []resolvedSnapshot, usedCallables, usedSchemas, usedGuarantees map[string]map[string]bool) []PackageClosure {
	closure := make([]PackageClosure, 0, len(resolved))
	for _, candidate := range resolved {
		alias := candidate.snapshot.Alias
		callables := usedCallables[alias]
		schemas := usedSchemas[alias]
		guarantees := usedGuarantees[alias]
		if len(callables) == 0 && len(schemas) == 0 && len(guarantees) == 0 {
			continue
		}
		entry := PackageClosure{
			Alias: alias, StablePackageID: candidate.snapshot.StablePackageID,
			Version: candidate.snapshot.Version, Publisher: candidate.snapshot.Publisher,
			CallableExports: []api2.CallableExportRef{}, SchemaExports: []api2.SchemaExportRef{},
			EvidenceGuaranteeExports: []api2.EvidenceGuaranteeExportRef{},
		}
		for _, export := range candidate.manifest.Exports {
			switch export.Kind {
			case "callable":
				if !callables[export.ID] {
					continue
				}
				entry.CallableExports = append(entry.CallableExports, api2.CallableExportRef{Kind: export.CallableKind, ID: export.ID, Owner: export.Owner})
			case "schema":
				if !schemas[export.ID] {
					continue
				}
				entry.SchemaExports = append(entry.SchemaExports, api2.SchemaExportRef{ID: export.ID, Dialect: export.Dialect})
			case "evidenceGuarantee":
				if !guarantees[export.ID] {
					continue
				}
				entry.EvidenceGuaranteeExports = append(entry.EvidenceGuaranteeExports, api2.EvidenceGuaranteeExportRef{
					ID: export.ID, Owner: export.Owner, SourcePath: export.Path,
				})
			}
		}
		entry.SchemaOnly = len(entry.CallableExports) == 0
		closure = append(closure, entry)
	}
	sort.SliceStable(closure, func(i, j int) bool { return closure[i].Alias < closure[j].Alias })
	return closure
}
