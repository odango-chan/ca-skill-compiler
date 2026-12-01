// Package api2 owns the Compiler /2 wire contracts for CA-SL 1.6.0.
//
// It is a separate package on purpose: the frozen v1alpha5 DTOs in
// internal/compiler must never be reachable from the /2 surface, and the /2
// surface must never grow a dispatch or fallback into them. The types here are
// transport DTOs only; no parser, linker or artifact logic lives here.
package api2

const (
	// BuildRequestAPIVersion is the only accepted /2 BuildRequest.apiVersion.
	BuildRequestAPIVersion = "connectionagent.io/compiler-build-request/2"
	// BuildResultAPIVersion is stamped on every /2 BuildResult, including
	// fail-closed results.
	BuildResultAPIVersion = "connectionagent.io/compiler-build-result/2"
	// DependencyInspectionAPIVersion is the only accepted /2 inspection version.
	DependencyInspectionAPIVersion = "connectionagent.io/compiler-dependency-inspection/2"
	// ArtifactManifestAPIVersion is the only accepted /2 Runtime Artifact version.
	ArtifactManifestAPIVersion = "connectionagent.io/compiler-artifact/2"
	// InterfacePackageAPIVersion is the Publisher-produced dependency manifest.
	InterfacePackageAPIVersion = "connectionagent.io/interface-package/2"
	// LanguageTarget is the only CA-SL language accepted by the /2 surface.
	LanguageTarget = "connectionagent.io/v1.6.0"
	// CompilerVersion is the product release of the /2 contract family.
	CompilerVersion = "3.0.0"

	// MaxSourceFileBytes and MaxSnapshotFileBytes bound one transport file.
	MaxSourceFileBytes   = 4 << 20
	MaxSnapshotFileBytes = 4 << 20
)

// Publisher identifies the contract authority of one dependency.
type Publisher struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// Dependency kinds accepted by the frozen /2 surface. OAS3 Source Bundle
// dependencies are deliberately absent until SR-031 publishes the Source
// Bundle and its wire fields are frozen.
const DependencyKindInterfacePackage = "interface-package"

var publisherKinds = map[string]bool{
	"owner": true, "provider": true, "host-context": true, "3gpp-common": true,
}

// SourceFile is one Skill package source file carried as raw bytes.
type SourceFile struct {
	Path  string `json:"path"`
	Bytes []byte `json:"bytes"`
}

// SnapshotFile is one file inside an immutable dependency snapshot.
type SnapshotFile struct {
	Path  string `json:"path"`
	Bytes []byte `json:"bytes"`
}

// ResolvedDependency pins one exact Interface Package snapshot. It carries no
// digest: identity is the logical tuple plus the caller-provided bytes.
type ResolvedDependency struct {
	DependencyID         string         `json:"dependencyId"`
	Kind                 string         `json:"kind"`
	StablePackageID      string         `json:"stablePackageId"`
	Version              string         `json:"version"`
	Publisher            Publisher      `json:"publisher"`
	LanguageTarget       string         `json:"languageTarget"`
	InterfacePackagePath string         `json:"interfacePackagePath"`
	Files                []SnapshotFile `json:"files"`
}

// BuildRequest is the only accepted /2 Compiler input.
type BuildRequest struct {
	APIVersion           string               `json:"apiVersion"`
	LanguageTarget       string               `json:"languageTarget"`
	Files                []SourceFile         `json:"files"`
	ResolvedDependencies []ResolvedDependency `json:"resolvedDependencies"`
	Targets              []string             `json:"targets,omitempty"`
}

// Diagnostic is the /2 diagnostic wire shape. It deliberately reuses the
// Compiler-owned codes and SourcePath fields; it is not a second registry.
type Diagnostic struct {
	Severity string `json:"severity"`
	Phase    string `json:"phase"`
	Code     string `json:"code"`
	Path     string `json:"path"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Message  string `json:"message"`
}

// OutputFile lists one emitted artifact file with no digest.
type OutputFile struct {
	Path string `json:"path"`
	Role string `json:"role"`
}

// CallableExportRef is the exact Callable allowlist entry.
type CallableExportRef struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Owner string `json:"owner"`
}

// SchemaExportRef identifies one exported Schema without a digest.
type SchemaExportRef struct {
	ID      string `json:"id"`
	Dialect string `json:"dialect"`
}

// EvidenceGuaranteeExportRef identifies one exported Evidence guarantee the
// artifact actually consumed. The descriptor file stays in the pinned Package;
// the Compiler only records its identity and exact source path.
type EvidenceGuaranteeExportRef struct {
	ID         string `json:"id"`
	Owner      string `json:"owner"`
	SourcePath string `json:"sourcePath"`
}

// Dependency is one entry of the resolved dependency closure.
type Dependency struct {
	DependencyID             string                       `json:"dependencyId"`
	StablePackageID          string                       `json:"stablePackageId"`
	Version                  string                       `json:"version"`
	Publisher                Publisher                    `json:"publisher"`
	CallableExports          []CallableExportRef          `json:"callableExports"`
	SchemaExports            []SchemaExportRef            `json:"schemaExports"`
	EvidenceGuaranteeExports []EvidenceGuaranteeExportRef `json:"evidenceGuaranteeExports,omitempty"`
}

// BuildResult is the /2 Build / Verify result envelope.
type BuildResult struct {
	APIVersion        string       `json:"apiVersion"`
	Success           bool         `json:"success"`
	Diagnostics       []Diagnostic `json:"diagnostics"`
	DependencyClosure []Dependency `json:"dependencyClosure"`
	OutputFiles       []OutputFile `json:"outputFiles"`
}

// InspectedCapability exposes the one-to-one Capability membership.
type InspectedCapability struct {
	DependencyID string `json:"dependencyId"`
	Owner        string `json:"owner"`
	ID           string `json:"id"`
	CallableID   string `json:"callableId"`
}

// InspectedCallable exposes the Callable contract without digests.
type InspectedCallable struct {
	DependencyID   string `json:"dependencyId"`
	Owner          string `json:"owner"`
	Kind           string `json:"kind"`
	ID             string `json:"id"`
	Effect         string `json:"effect"`
	InputSchemaID  string `json:"inputSchemaId"`
	OutputSchemaID string `json:"outputSchemaId"`
	SourcePath     string `json:"sourcePath"`
}

// InspectedSchema exposes one exported Schema.
type InspectedSchema struct {
	DependencyID string `json:"dependencyId"`
	Owner        string `json:"owner"`
	ID           string `json:"id"`
	Dialect      string `json:"dialect"`
	SourcePath   string `json:"sourcePath"`
	Pointer      string `json:"pointer,omitempty"`
}

// InspectedDependency separates capability roots from the Schema-only closure.
type InspectedDependency struct {
	DependencyID      string    `json:"dependencyId"`
	StablePackageID   string    `json:"stablePackageId"`
	Version           string    `json:"version"`
	Publisher         Publisher `json:"publisher"`
	Role              string    `json:"role"`
	CapabilityExports []string  `json:"capabilityExports"`
	CallableExports   []string  `json:"callableExports"`
	SchemaExports     []string  `json:"schemaExports"`
}

// DependencyInspection is the read-only /2 dependency projection.
type DependencyInspection struct {
	APIVersion   string                `json:"apiVersion"`
	Diagnostics  []Diagnostic          `json:"diagnostics"`
	Dependencies []InspectedDependency `json:"dependencies"`
	Capabilities []InspectedCapability `json:"capabilities"`
	Callables    []InspectedCallable   `json:"callables"`
	Schemas      []InspectedSchema     `json:"schemas"`
}

// ValidationScope records what the Compiler actually proved.
type ValidationScope struct {
	Status          string   `json:"status"`
	ValidatedPasses []string `json:"validatedPasses"`
	NotValidated    []string `json:"notValidated"`
}

// Generator is the Compiler product identity.
type Generator struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// SourceRange is the exact when expression range.
type SourceRange struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn"`
	EndLine     int `json:"endLine"`
	EndColumn   int `json:"endColumn"`
}

// Location is the dialect-aware root/location union. Exactly one variant is
// populated: a local G.4 artifact location (artifactPath[, schemaId]) or an
// exact external OAS3 reference (dependencyId + sourceFile + pointer). The
// zero-value/all-empty shape is invalid.
type Location struct {
	ArtifactPath string `json:"artifactPath,omitempty"`
	SchemaID     string `json:"schemaId,omitempty"`
	DependencyID string `json:"dependencyId,omitempty"`
	SourceFile   string `json:"sourceFile,omitempty"`
	Pointer      string `json:"pointer,omitempty"`
}

// IsG4 reports whether the location is the local G.4 variant.
func (l Location) IsG4() bool { return l.ArtifactPath != "" }

// IsOAS3 reports whether the location is the external OAS3 variant.
func (l Location) IsOAS3() bool {
	return l.DependencyID != "" && l.SourceFile != "" && l.Pointer != ""
}

// SchemaResource oneOf local G.4 or external OAS3.
type SchemaResource struct {
	Dialect      string `json:"dialect"`
	ArtifactPath string `json:"artifactPath,omitempty"`
	SchemaID     string `json:"schemaId,omitempty"`
	DependencyID string `json:"dependencyId,omitempty"`
	SourceFile   string `json:"sourceFile,omitempty"`
	Pointer      string `json:"pointer,omitempty"`
}

// RequestSchemaMetadata is the dialect-aware Request Schema closure descriptor.
type RequestSchemaMetadata struct {
	SourceRef    string           `json:"sourceRef"`
	RootDialect  string           `json:"rootDialect"`
	RootLocation Location         `json:"rootLocation"`
	Resources    []SchemaResource `json:"resources"`
}

// WhenMetadata is the checked when program metadata.
type WhenMetadata struct {
	CheckedExprPath               string      `json:"checkedExprPath"`
	DescriptorSetPath             string      `json:"descriptorSetPath"`
	SourcePath                    string      `json:"sourcePath"`
	SourceRange                   SourceRange `json:"sourceRange"`
	RequestSchemaRef              string      `json:"requestSchemaRef,omitempty"`
	ResolvedRequestSchemaLocation *Location   `json:"resolvedRequestSchemaLocation,omitempty"`
}

// CapabilityBinding is the unique internal Capability to Callable mapping.
type CapabilityBinding struct {
	CapabilityID    string `json:"capabilityId"`
	DependencyID    string `json:"dependencyId"`
	StablePackageID string `json:"stablePackageId"`
	Owner           string `json:"owner"`
	CallableID      string `json:"callableId"`
	Kind            string `json:"kind"`
	Effect          string `json:"effect"`
	InputSchemaRef  string `json:"inputSchemaRef"`
	OutputSchemaRef string `json:"outputSchemaRef"`
}

// ContextBinding is the checked Context name to exact Schema export mapping. It
// is artifact evidence, not an author-facing or runtime-selection surface: the
// Runtime uses it to recover which Schema export backs context.<name>.
type ContextBinding struct {
	Name            string `json:"name"`
	DependencyID    string `json:"dependencyId"`
	StablePackageID string `json:"stablePackageId"`
	SchemaID        string `json:"schemaId"`
	Dialect         string `json:"dialect"`
	SchemaPath      string `json:"schemaPath"`
	Pointer         string `json:"pointer,omitempty"`
}

// ScriptSchemaResource is one local G.4 Schema file reached from a referenced
// Script input/output Schema.
type ScriptSchemaResource struct {
	SourcePath   string `json:"sourcePath"`
	ArtifactPath string `json:"artifactPath"`
	SchemaID     string `json:"schemaId,omitempty"`
}

// ScriptSchemaRef is the emitted local G.4 closure of one Script Schema.
type ScriptSchemaRef struct {
	SourcePath   string                 `json:"sourcePath"`
	ArtifactPath string                 `json:"artifactPath"`
	SchemaID     string                 `json:"schemaId,omitempty"`
	Resources    []ScriptSchemaResource `json:"resources"`
}

// ScriptBinding is one referenced Script Registry entry plus its executable and
// Schema artifact paths. Only referenced entries are emitted; the Registry may
// declare additional Scripts for the Host Script Execution surface.
type ScriptBinding struct {
	ScriptID     string           `json:"scriptId"`
	Purpose      string           `json:"purpose"`
	Entrypoint   string           `json:"entrypoint"`
	SourcePath   string           `json:"sourcePath"`
	ArtifactPath string           `json:"artifactPath"`
	InputSchema  ScriptSchemaRef  `json:"inputSchema"`
	OutputSchema *ScriptSchemaRef `json:"outputSchema,omitempty"`
}

// EvidenceGuaranteeBinding records one checked Predicate Evidence guarantee
// reference and the exact dependency export that owns it.
type EvidenceGuaranteeBinding struct {
	PredicateID     string `json:"predicateId"`
	Parameter       string `json:"parameter"`
	Guarantee       string `json:"guarantee"`
	DependencyID    string `json:"dependencyId"`
	StablePackageID string `json:"stablePackageId"`
	ExportID        string `json:"exportId"`
	Owner           string `json:"owner"`
	SourcePath      string `json:"sourcePath"`
}

// SkillArtifact is one Skill's compiled artifact description.
type SkillArtifact struct {
	Name               string                     `json:"name"`
	SourceFiles        []string                   `json:"sourceFiles"`
	CompiledFiles      []string                   `json:"compiledFiles"`
	CapabilityBindings []CapabilityBinding        `json:"capabilityBindings"`
	ContextBindings    []ContextBinding           `json:"contextBindings,omitempty"`
	Scripts            []ScriptBinding            `json:"scripts,omitempty"`
	EvidenceGuarantees []EvidenceGuaranteeBinding `json:"evidenceGuarantees,omitempty"`
	RequestSchema      *RequestSchemaMetadata     `json:"requestSchema,omitempty"`
	When               *WhenMetadata              `json:"when,omitempty"`
}

// ArtifactManifest is the /2 Runtime Artifact manifest.
type ArtifactManifest struct {
	APIVersion        string          `json:"apiVersion"`
	LanguageTarget    string          `json:"languageTarget"`
	ValidationScope   ValidationScope `json:"validationScope"`
	Generator         Generator       `json:"generator"`
	DependencyClosure []Dependency    `json:"dependencyClosure"`
	Skills            []SkillArtifact `json:"skills"`
	OutputFiles       []OutputFile    `json:"outputFiles"`
}

// PackageEdge is one transitive Interface Package dependency.
type PackageEdge struct {
	Alias     string `json:"alias"`
	PackageID string `json:"packageId"`
	Version   string `json:"version"`
}

// Export is one Interface Package export. Exactly one kind's fields are set.
type Export struct {
	Kind            string   `json:"kind"`
	ID              string   `json:"id"`
	Owner           string   `json:"owner"`
	Callables       []string `json:"callables,omitempty"`
	CallableKind    string   `json:"callableKind,omitempty"`
	Effect          string   `json:"effect,omitempty"`
	InputSchemaRef  string   `json:"inputSchemaRef,omitempty"`
	OutputSchemaRef string   `json:"outputSchemaRef,omitempty"`
	ScopePolicyRef  string   `json:"scopePolicyRef,omitempty"`
	SourcePath      string   `json:"sourcePath,omitempty"`
	Dialect         string   `json:"dialect,omitempty"`
	Path            string   `json:"path,omitempty"`
	Pointer         string   `json:"pointer,omitempty"`
}

// FileEntry is one file path declared by an Interface Package manifest.
type FileEntry struct {
	Path string `json:"path"`
}

// InterfacePackage is the Publisher-produced dependency manifest.
type InterfacePackage struct {
	APIVersion     string        `json:"apiVersion"`
	PackageID      string        `json:"packageId"`
	Version        string        `json:"version"`
	LanguageTarget string        `json:"languageTarget"`
	Publisher      Publisher     `json:"publisher"`
	Dependencies   []PackageEdge `json:"dependencies"`
	Exports        []Export      `json:"exports"`
	Files          []FileEntry   `json:"files"`
}
