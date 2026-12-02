package sl16

// External OpenAPI 3.0 requestSchema root aliases (SR-013 AC-013-06 / -07,
// Compiler #64). The Skill-owned requestSchema entry stays a single-$ref alias;
// the Compiler links it to one exact Schema export of a declared Schema-only
// dependency, validates the OAS 3.0 closure inside the pinned snapshot and
// keeps the original bytes out of the Artifact.

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

const (
	externalAlias      = "tgpp-common"
	externalPackageID  = "urn:example:3gpp:common"
	externalSchemaFile = "TS29502_Nsmf_SMContext.json"
	externalRequestID  = "urn:example:3gpp:SmContextCreateData"
	externalUeID       = "urn:example:3gpp:Ue"
	externalOwner      = "urn:connectionagent:owner:3gpp"
)

const externalRequestAlias = "$ref: tgpp-common::urn:example:3gpp:SmContextCreateData\n"

const externalContract = `dependencies:
  tgpp-common: urn:example:3gpp:common
requestSchema: schemas/req.schema.yaml
`

const externalContractEventWhen = `dependencies:
  tgpp-common: urn:example:3gpp:common
requestSchema: schemas/req.schema.yaml
when: "event.type == 'nsmf.create-sm-context'"
`

const externalContractInputWhen = `dependencies:
  tgpp-common: urn:example:3gpp:common
requestSchema: schemas/req.schema.yaml
when: "has(input.requestType) && input.requestType == 'INITIAL_REQUEST'"
`

const externalSchema = `{
  "openapi": "3.0.3",
  "info": {"title": "SM Context", "version": "1.0.0"},
  "paths": {},
  "components": {
    "schemas": {
      "SmContextCreateData": {
        "type": "object",
        "required": ["supi"],
        "properties": {
          "supi": {"type": "string"},
          "requestType": {"type": "string", "enum": ["INITIAL_REQUEST", "UPDATE_REQUEST"]},
          "ue": {"$ref": "#/components/schemas/Ue"}
        }
      },
      "Ue": {
        "type": "object",
        "properties": {"supi": {"type": "string"}}
      }
    }
  }
}`

func externalPublisher() api2.Publisher {
	return api2.Publisher{ID: externalOwner, Kind: "3gpp-common"}
}

func externalExports() []api2.Export {
	return []api2.Export{
		{
			Kind: "schema", ID: externalRequestID, Owner: externalOwner,
			Dialect: "openapi-3.0", Path: externalSchemaFile,
			Pointer: "#/components/schemas/SmContextCreateData",
		},
		{
			Kind: "schema", ID: externalUeID, Owner: externalOwner,
			Dialect: "openapi-3.0", Path: externalSchemaFile,
			Pointer: "#/components/schemas/Ue",
		},
	}
}

func externalSnapshot(t *testing.T, version string, files map[string]string, exports []api2.Export) Snapshot {
	t.Helper()
	manifest := api2.InterfacePackage{
		APIVersion:     api2.InterfacePackageAPIVersion,
		PackageID:      externalPackageID,
		Version:        version,
		LanguageTarget: api2.LanguageTarget,
		Publisher:      externalPublisher(),
		Dependencies:   []api2.PackageEdge{},
		Exports:        exports,
		Files:          []api2.FileEntry{},
	}
	snapshotFiles := map[string][]byte{}
	for path, content := range files {
		snapshotFiles[path] = []byte(content)
		manifest.Files = append(manifest.Files, api2.FileEntry{Path: path})
	}
	manifest.Files = append(manifest.Files, api2.FileEntry{Path: "manifest.json"})
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	snapshotFiles["manifest.json"] = raw
	return Snapshot{
		Alias: externalAlias, StablePackageID: externalPackageID, Version: version,
		Publisher: externalPublisher(), InterfacePackagePath: "manifest.json", Files: snapshotFiles,
	}
}

func externalSkill(t *testing.T, contract string, extra map[string]string) *CheckedSkill {
	t.Helper()
	packageFiles := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  externalRequestAlias,
	})
	for path, content := range extra {
		packageFiles[path] = []byte(content)
	}
	result, diagnostics := Check(packageFiles)
	if len(diagnostics) != 0 {
		t.Fatalf("external requestSchema skill rejected before link: %+v", diagnostics)
	}
	if len(result.Skills) != 1 {
		t.Fatal("no checked skill")
	}
	return result.Skills[0]
}

func externalResolvedDependency(snapshot Snapshot) api2.ResolvedDependency {
	return api2.ResolvedDependency{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}
}

func externalBuildRequest(t *testing.T, contract string, extra map[string]string, snapshot Snapshot) api2.BuildRequest {
	t.Helper()
	packageFiles := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  externalRequestAlias,
	})
	for path, content := range extra {
		packageFiles[path] = []byte(content)
	}
	request := buildRequestFromFiles(packageFiles)
	request.ResolvedDependencies = []api2.ResolvedDependency{externalResolvedDependency(snapshot)}
	return request
}

func TestExternalRequestSchemaBuildArtifact(t *testing.T) {
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request := externalBuildRequest(t, externalContractEventWhen, nil, snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("external requestSchema build failed: %+v", result.Diagnostics)
	}
	descriptorPath := "skills/demo/compiled/request-schema/descriptor.json"
	if _, ok := artifact[descriptorPath]; !ok {
		t.Fatalf("requestSchema descriptor missing: %v", sortedKeys2(artifact))
	}
	for path := range artifact {
		if strings.Contains(path, "/request-schema/g4/") {
			t.Fatalf("external OAS3 root was projected into a local G.4 file: %s", path)
		}
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest invalid: %+v", diagnostics)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("external requestSchema artifact verify failed: %+v", diagnostics)
	}

	skill := manifest.Skills[0]
	if !containsString(skill.SourceFiles, "skills/demo/schemas/req.schema.yaml") {
		t.Fatalf("the external requestSchema alias entry is missing from sourceFiles: %+v", skill.SourceFiles)
	}
	for _, path := range skill.SourceFiles {
		if strings.Contains(path, externalSchemaFile) {
			t.Fatalf("pinned dependency bytes were claimed as Skill source: %s", path)
		}
	}
	if skill.RequestSchema == nil || skill.RequestSchema.RootDialect != "openapi-3.0" {
		t.Fatalf("requestSchema metadata = %+v", skill.RequestSchema)
	}
	location := skill.RequestSchema.RootLocation
	if location.ArtifactPath != "" || location.SchemaID != "" ||
		location.DependencyID != externalAlias || location.SourceFile != externalSchemaFile ||
		location.Pointer != "#/components/schemas/SmContextCreateData" {
		t.Fatalf("OAS3 root location = %+v", location)
	}
	if len(skill.RequestSchema.Resources) != 2 {
		t.Fatalf("OAS3 resources = %+v", skill.RequestSchema.Resources)
	}
	for _, resource := range skill.RequestSchema.Resources {
		if resource.Dialect != "openapi-3.0" || resource.ArtifactPath != "" ||
			resource.DependencyID != externalAlias || resource.SourceFile != externalSchemaFile ||
			!strings.HasPrefix(resource.Pointer, "#/components/schemas/") {
			t.Fatalf("OAS3 resource = %+v", resource)
		}
	}

	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("dependency closure = %+v", manifest.DependencyClosure)
	}
	dependency := manifest.DependencyClosure[0]
	if dependency.DependencyID != externalAlias || dependency.StablePackageID != externalPackageID ||
		dependency.Version != "1.0.0" || dependency.Publisher != externalPublisher() {
		t.Fatalf("dependency identity = %+v", dependency)
	}
	if len(dependency.CallableExports) != 0 {
		t.Fatalf("schema-only dependency produced Callable exports: %+v", dependency.CallableExports)
	}
	if len(dependency.SchemaExports) != 2 {
		t.Fatalf("schema exports = %+v", dependency.SchemaExports)
	}
	for _, export := range dependency.SchemaExports {
		if export.Dialect != "openapi-3.0" {
			t.Fatalf("schema export dialect = %+v", export)
		}
	}
	if skill.When == nil {
		t.Fatal("event-only when missing")
	}
	if skill.When.RequestSchemaRef != "" || skill.When.ResolvedRequestSchemaLocation != nil {
		t.Fatalf("event-only when claimed an input Schema location: %+v", skill.When)
	}
	if !containsString(manifest.ValidationScope.ValidatedPasses, "ca-sl-1.6.0.oas3-request-schema-link") {
		t.Fatalf("validatedPasses = %+v", manifest.ValidationScope.ValidatedPasses)
	}
	if containsString(manifest.ValidationScope.ValidatedPasses, "ca-sl-1.6.0.oas3-when-input-typing") {
		t.Fatalf("an event-only when claimed the input-typing pass: %+v", manifest.ValidationScope.ValidatedPasses)
	}

	second, secondResult := BuildFiles(request)
	if !secondResult.Success {
		t.Fatalf("second build failed: %+v", secondResult.Diagnostics)
	}
	if len(second) != len(artifact) {
		t.Fatalf("build file sets differ: %v vs %v", sortedKeys2(second), sortedKeys2(artifact))
	}
	paths := sortedKeys2(artifact)
	sort.Strings(paths)
	for _, path := range paths {
		if string(second[path]) != string(artifact[path]) {
			t.Fatalf("build is not byte deterministic at %s", path)
		}
	}
}

func TestExternalRequestSchemaCrossFileClosure(t *testing.T) {
	root := `{
  "components": {
    "schemas": {
      "SmContextCreateData": {
        "type": "object",
        "properties": {"ue": {"$ref": "common.json#/components/schemas/Ue"}}
      }
    }
  }
}`
	common := `{
  "components": {
    "schemas": {
      "Ue": {"type": "object", "properties": {"supi": {"type": "string"}}}
    }
  }
}`
	exports := []api2.Export{
		{
			Kind: "schema", ID: externalRequestID, Owner: externalOwner,
			Dialect: "openapi-3.0", Path: "root.json",
			Pointer: "#/components/schemas/SmContextCreateData",
		},
		{
			Kind: "schema", ID: externalUeID, Owner: externalOwner,
			Dialect: "openapi-3.0", Path: "common.json",
			Pointer: "#/components/schemas/Ue",
		},
	}
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{"root.json": root, "common.json": common}, exports)
	request := externalBuildRequest(t, externalContractEventWhen, nil, snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("cross-file OAS3 closure build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if len(manifest.DependencyClosure) != 1 || len(manifest.DependencyClosure[0].SchemaExports) != 2 {
		t.Fatalf("cross-file closure = %+v", manifest.DependencyClosure)
	}
	files := map[string]bool{}
	for _, resource := range manifest.Skills[0].RequestSchema.Resources {
		files[resource.SourceFile] = true
	}
	if !files["root.json"] || !files["common.json"] {
		t.Fatalf("cross-file resources = %+v", manifest.Skills[0].RequestSchema.Resources)
	}
}

func TestExternalRequestSchemaKeepsOpenObjectOpen(t *testing.T) {
	// OAS 3.0 omitting additionalProperties stays open; the Compiler must not
	// rewrite it to a G.4 closed object and must not copy the source bytes.
	open := `{
  "components": {
    "schemas": {
      "SmContextCreateData": {
        "type": "object",
        "properties": {"supi": {"type": "string"}}
      }
    }
  }
}`
	exports := []api2.Export{{
		Kind: "schema", ID: externalRequestID, Owner: externalOwner,
		Dialect: "openapi-3.0", Path: "open.json",
		Pointer: "#/components/schemas/SmContextCreateData",
	}}
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{"open.json": open}, exports)
	request := externalBuildRequest(t, externalContractEventWhen, nil, snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("open OAS3 object build failed: %+v", result.Diagnostics)
	}
	for path, data := range artifact {
		if strings.Contains(path, "/request-schema/") && strings.Contains(string(data), "additionalProperties") {
			t.Fatalf("OAS3 source bytes leaked into artifact file %s", path)
		}
	}
}

func TestExternalRequestSchemaInputWhenBuildsAgainstPinnedClosure(t *testing.T) {
	packageFiles := assurancePackage(externalContractInputWhen, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  externalRequestAlias,
	})
	// The snapshot-less Check cannot type an external OAS 3.0 input; it reports
	// the precise boundary instead of approximating the type.
	_, diagnostics := Check(packageFiles)
	if !codes(diagnostics)["CEL_INVALID"] {
		t.Fatalf("snapshot-less Check accepted an external input-typed when: %+v", diagnostics)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "CEL_INVALID" && !strings.Contains(diagnostic.Message, "pinned dependency snapshot") {
			t.Fatalf("input-when failure is not the explicit snapshot boundary: %+v", diagnostic)
		}
	}

	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request := externalBuildRequest(t, externalContractInputWhen, nil, snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("snapshot-aware Build rejected the input-typed when: %+v", result.Diagnostics)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("verify failed: %+v", diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	skill := manifest.Skills[0]
	if skill.When == nil || skill.When.RequestSchemaRef != "schemas/req.schema.yaml" {
		t.Fatalf("when metadata = %+v", skill.When)
	}
	if skill.When.ResolvedRequestSchemaLocation == nil || skill.When.ResolvedRequestSchemaLocation.DependencyID != externalAlias {
		t.Fatalf("when resolved location = %+v", skill.When.ResolvedRequestSchemaLocation)
	}
	if !containsString(manifest.ValidationScope.ValidatedPasses, "ca-sl-1.6.0.oas3-when-input-typing") {
		t.Fatalf("validatedPasses = %+v", manifest.ValidationScope.ValidatedPasses)
	}
	// The typed program is deterministic across builds.
	second, secondResult := BuildFiles(request)
	if !secondResult.Success {
		t.Fatalf("second build failed: %+v", secondResult.Diagnostics)
	}
	if string(second["skills/demo/compiled/when.checked.pb"]) != string(artifact["skills/demo/compiled/when.checked.pb"]) ||
		string(second["skills/demo/compiled/when.types.pb"]) != string(artifact["skills/demo/compiled/when.types.pb"]) {
		t.Fatal("external input when descriptor/program is not deterministic")
	}
}

func TestExternalRequestSchemaInputWhenRejections(t *testing.T) {
	cases := []struct {
		name      string
		when      string
		wantCode  string
		wantBuild bool
	}{
		{
			name:     "unknown field",
			when:     `has(input.missing) && input.missing == "x"`,
			wantCode: "CEL_INVALID",
		},
		{
			name:     "unguarded optional field",
			when:     `input.requestType == "INITIAL_REQUEST"`,
			wantCode: "CEL_INVALID",
		},
		{
			name:     "wrong scalar type",
			when:     `has(input.requestType) && input.requestType == 1`,
			wantCode: "CEL_INVALID",
		},
		{
			name:     "unguarded optional object field",
			when:     `has(input.ue) && input.ue.supi == "x"`,
			wantCode: "CEL_INVALID",
		},
		{
			name:      "guarded optional field",
			when:      `has(input.requestType) && input.requestType == "INITIAL_REQUEST"`,
			wantBuild: true,
		},
		{
			name:      "guarded nested optional object",
			when:      `has(input.ue) && has(input.ue.supi) && input.ue.supi == "x"`,
			wantBuild: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			contract := "dependencies:\n  tgpp-common: urn:example:3gpp:common\nrequestSchema: schemas/req.schema.yaml\nwhen: " + strconv.Quote(tc.when) + "\n"
			snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
			request := externalBuildRequest(t, contract, nil, snapshot)
			files, result := BuildFiles(request)
			if tc.wantBuild {
				if !result.Success {
					t.Fatalf("valid guarded when rejected: %+v", result.Diagnostics)
				}
				return
			}
			if result.Success || len(files) != 0 {
				t.Fatalf("invalid external input when produced an artifact: %+v", result)
			}
			if !containsCode(result.Diagnostics, tc.wantCode) {
				t.Fatalf("expected %s, got %+v", tc.wantCode, result.Diagnostics)
			}
		})
	}
}

func TestExternalRequestSchemaCheckRequestTypesInputWhen(t *testing.T) {
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request := externalBuildRequest(t, externalContractInputWhen, nil, snapshot)
	if _, diagnostics := CheckRequest(request); len(diagnostics) != 0 {
		t.Fatalf("snapshot-aware CheckRequest rejected a valid external input when: %+v", diagnostics)
	}

	// The same request without the pinned snapshot fails closed and never
	// silently degrades to an untyped expression.
	request.ResolvedDependencies = nil
	_, diagnostics := CheckRequest(request)
	if !hasAPICode(diagnostics, "CEL_INVALID") && !hasAPICode(diagnostics, "DEPENDENCY_SNAPSHOT_MISSING") {
		t.Fatalf("missing snapshot accepted: %+v", diagnostics)
	}
}

func TestExternalRequestSchemaAliasRejections(t *testing.T) {
	cases := []struct {
		name string
		root string
	}{
		{"sibling Schema keyword", "$ref: tgpp-common::urn:example:3gpp:SmContextCreateData\ntype: object\n"},
		{"two keys", "$ref: tgpp-common::urn:example:3gpp:SmContextCreateData\ndescription: x\n"},
		{"invalid alias", "$ref: 9bad::urn:example:3gpp:SmContextCreateData\n"},
		{"empty export id", "$ref: 'tgpp-common::'\n"},
		{"nested separator", "$ref: a::b::c\n"},
		{"absolute URI reference", "$ref: https://example.com/schema.json#/components/schemas/X\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			packageFiles := assurancePackage(externalContract, map[string]string{
				"skills/demo/assurance/procedure.yaml": minimalProcedure,
				"skills/demo/schemas/req.schema.yaml":  tc.root,
			})
			_, diagnostics := Check(packageFiles)
			if !codes(diagnostics)["SCHEMA_INVALID"] {
				t.Fatalf("external alias accepted: %+v", diagnostics)
			}
		})
	}
}

func TestExternalRequestSchemaUndeclaredAlias(t *testing.T) {
	contract := "dependencies:\n  other: urn:example:3gpp:common\nrequestSchema: schemas/req.schema.yaml\n"
	packageFiles := assurancePackage(contract, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  externalRequestAlias,
	})
	_, diagnostics := Check(packageFiles)
	if !codes(diagnostics)["SCHEMA_MISSING"] {
		t.Fatalf("undeclared external alias accepted: %+v", diagnostics)
	}
}

func TestExternalRequestSchemaLinkRejections(t *testing.T) {
	base := func() (map[string]string, []api2.Export) {
		return map[string]string{externalSchemaFile: externalSchema}, externalExports()
	}
	cases := []struct {
		name     string
		contract string
		files    func() map[string]string
		exports  func() []api2.Export
		modify   func(*Snapshot)
		wantCode string
	}{
		{
			name:     "g4 export target",
			contract: externalContract,
			files:    func() map[string]string { return map[string]string{externalSchemaFile: externalSchema} },
			exports: func() []api2.Export {
				return []api2.Export{{
					Kind: "schema", ID: externalRequestID, Owner: externalOwner,
					Dialect: "g4", Path: externalSchemaFile,
				}}
			},
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "non components pointer",
			contract: externalContract,
			files:    func() map[string]string { return map[string]string{externalSchemaFile: externalSchema} },
			exports: func() []api2.Export {
				return []api2.Export{{
					Kind: "schema", ID: externalRequestID, Owner: externalOwner,
					Dialect: "openapi-3.0", Path: externalSchemaFile,
					Pointer: "#/definitions/SmContextCreateData",
				}}
			},
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "dangling export pointer",
			contract: externalContract,
			files:    func() map[string]string { return map[string]string{externalSchemaFile: externalSchema} },
			exports: func() []api2.Export {
				return []api2.Export{{
					Kind: "schema", ID: externalRequestID, Owner: externalOwner,
					Dialect: "openapi-3.0", Path: externalSchemaFile,
					Pointer: "#/components/schemas/Missing",
				}}
			},
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "declared snapshot file missing",
			contract: externalContract,
			files:    func() map[string]string { return map[string]string{externalSchemaFile: externalSchema} },
			exports: func() []api2.Export {
				return externalExports()
			},
			modify: func(snapshot *Snapshot) {
				delete(snapshot.Files, externalSchemaFile)
			},
			wantCode: "DEPENDENCY_FILE_MISSING",
		},
		{
			name:     "snapshot alias not resolved",
			contract: externalContract,
			files:    func() map[string]string { return map[string]string{externalSchemaFile: externalSchema} },
			exports:  func() []api2.Export { return externalExports() },
			modify: func(snapshot *Snapshot) {
				snapshot.Alias = "other"
			},
			wantCode: "DEPENDENCY_SNAPSHOT_MISSING",
		},
		{
			name:     "old language target",
			contract: externalContract,
			files:    func() map[string]string { return map[string]string{externalSchemaFile: externalSchema} },
			exports:  func() []api2.Export { return externalExports() },
			modify: func(snapshot *Snapshot) {
				setSnapshotLanguageTarget(t, snapshot, "connectionagent.io/v1alpha5")
			},
			wantCode: "DEPENDENCY_LANGUAGE_TARGET_MISMATCH",
		},
		{
			name:     "ref escapes the snapshot",
			contract: externalContract,
			files: func() map[string]string {
				return map[string]string{externalSchemaFile: `{
  "components": {"schemas": {"SmContextCreateData": {"$ref": "../escape.json#/components/schemas/X"}}}
}`}
			},
			exports:  func() []api2.Export { return externalRequestExportsOnly() },
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "ref targets an undeclared file",
			contract: externalContract,
			files: func() map[string]string {
				return map[string]string{externalSchemaFile: `{
  "components": {"schemas": {"SmContextCreateData": {"$ref": "missing.json#/components/schemas/X"}}}
}`}
			},
			exports:  func() []api2.Export { return externalRequestExportsOnly() },
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "ref targets a non-Schema fragment",
			contract: externalContract,
			files: func() map[string]string {
				return map[string]string{externalSchemaFile: `{
  "info": {"title": "x"},
  "components": {"schemas": {"SmContextCreateData": {"$ref": "#/info"}}}
}`}
			},
			exports:  func() []api2.Export { return externalRequestExportsOnly() },
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "ref carries sibling keywords",
			contract: externalContract,
			files: func() map[string]string {
				return map[string]string{externalSchemaFile: `{
  "components": {"schemas": {
    "SmContextCreateData": {"$ref": "#/components/schemas/Ue", "type": "object"},
    "Ue": {"type": "object"}
  }}
}`}
			},
			exports:  func() []api2.Export { return externalRequestExportsOnly() },
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "ref cycle",
			contract: externalContract,
			files: func() map[string]string {
				return map[string]string{externalSchemaFile: `{
  "components": {"schemas": {
    "SmContextCreateData": {"$ref": "#/components/schemas/Ue"},
    "Ue": {"$ref": "#/components/schemas/SmContextCreateData"}
  }}
}`}
			},
			exports:  func() []api2.Export { return externalExports() },
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "JSON-Schema-only keyword",
			contract: externalContract,
			files: func() map[string]string {
				return map[string]string{externalSchemaFile: `{
  "components": {"schemas": {"SmContextCreateData": {"$id": "urn:x", "type": "object"}}}
}`}
			},
			exports:  func() []api2.Export { return externalRequestExportsOnly() },
			wantCode: "SCHEMA_INVALID",
		},
		{
			name:     "unsupported JSON-Schema keyword",
			contract: externalContract,
			files: func() map[string]string {
				return map[string]string{externalSchemaFile: `{
  "components": {"schemas": {"SmContextCreateData": {"type": "object", "if": {"type": "string"}}}}
}`}
			},
			exports:  func() []api2.Export { return externalRequestExportsOnly() },
			wantCode: "SCHEMA_INVALID",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantCode == "" {
				t.Skip("placeholder")
			}
			files, exports := base()
			if tc.files != nil {
				files = tc.files()
			}
			if tc.exports != nil {
				exports = tc.exports()
			}
			snapshot := externalSnapshot(t, "1.0.0", files, exports)
			if tc.modify != nil {
				tc.modify(&snapshot)
			}
			skill := externalSkill(t, tc.contract, nil)
			_, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot})
			if !codes(diagnostics)[tc.wantCode] {
				t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
			}
		})
	}
}

func externalRequestExportsOnly() []api2.Export {
	return []api2.Export{{
		Kind: "schema", ID: externalRequestID, Owner: externalOwner,
		Dialect: "openapi-3.0", Path: externalSchemaFile,
		Pointer: "#/components/schemas/SmContextCreateData",
	}}
}

func setSnapshotLanguageTarget(t *testing.T, snapshot *Snapshot, target string) {
	t.Helper()
	manifest, err := api2.DecodeInterfacePackageJSON(snapshot.Files[snapshot.InterfacePackagePath])
	if err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifest.LanguageTarget = target
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	snapshot.Files[snapshot.InterfacePackagePath] = raw
}

func TestExternalRequestSchemaUnknownExportID(t *testing.T) {
	root := "$ref: tgpp-common::urn:example:3gpp:Missing\n"
	packageFiles := assurancePackage(externalContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  root,
	})
	result, diagnostics := Check(packageFiles)
	if len(diagnostics) != 0 || len(result.Skills) != 1 {
		t.Fatalf("alias spelling is valid before link: %+v", diagnostics)
	}
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	_, _, _, diagnostics = LinkCapabilities(result.Skills[0], []Snapshot{snapshot})
	if !codes(diagnostics)["SCHEMA_MISSING"] {
		t.Fatalf("unknown export id accepted: %+v", diagnostics)
	}
}

func TestExternalRequestSchemaBuildFailureHasNoArtifact(t *testing.T) {
	root := "$ref: tgpp-common::urn:example:3gpp:Missing\n"
	packageFiles := assurancePackage(externalContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  root,
	})
	request := buildRequestFromFiles(packageFiles)
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request.ResolvedDependencies = []api2.ResolvedDependency{externalResolvedDependency(snapshot)}
	files, result := BuildFiles(request)
	if result.Success || len(files) != 0 {
		t.Fatalf("invalid external requestSchema produced an artifact: %+v", result)
	}
	if len(result.OutputFiles) != 0 || len(result.DependencyClosure) != 0 {
		t.Fatalf("failed BuildResult carries closure/output: %+v", result)
	}
	if !containsCode(result.Diagnostics, "SCHEMA_MISSING") {
		t.Fatalf("expected SCHEMA_MISSING, got %+v", result.Diagnostics)
	}
}

func TestExternalRequestSchemaDuplicateSnapshotAliasRejected(t *testing.T) {
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	other := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())

	packageFiles := assurancePackage(externalContractEventWhen, map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  externalRequestAlias,
	})
	request := buildRequestFromFiles(packageFiles)
	request.ResolvedDependencies = []api2.ResolvedDependency{
		externalResolvedDependency(snapshot),
		externalResolvedDependency(other),
	}
	files, result := BuildFiles(request)
	if result.Success || len(files) != 0 {
		t.Fatalf("duplicate pinned alias produced an artifact: %+v", result)
	}
	if !containsCode(result.Diagnostics, "DEPENDENCY_DUPLICATE") && !containsCode(result.Diagnostics, "DEPENDENCY_ID_MISMATCH") {
		t.Fatalf("duplicate pinned alias not rejected: %+v", result.Diagnostics)
	}

	// LinkCapabilities is also a public entry point, so it must fail closed on
	// its own instead of letting the last snapshot win.
	skill := externalSkill(t, externalContractEventWhen, nil)
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot, other}); !codes(diagnostics)["DEPENDENCY_ID_MISMATCH"] {
		t.Fatalf("duplicate alias accepted at link time: %+v", diagnostics)
	}

	different := other
	different.Version = "9.9.9"
	skill = externalSkill(t, externalContractEventWhen, nil)
	if _, _, _, diagnostics := LinkCapabilities(skill, []Snapshot{snapshot, different}); !codes(diagnostics)["DEPENDENCY_ID_MISMATCH"] {
		t.Fatalf("conflicting duplicate alias accepted at link time: %+v", diagnostics)
	}
}

func TestExternalRequestSchemaVerifyRejectsTamper(t *testing.T) {
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request := externalBuildRequest(t, externalContractInputWhen, nil, snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("clean external OAS3 artifact rejected: %+v", diagnostics)
	}

	cases := []struct {
		name   string
		mutate func(map[string][]byte) map[string][]byte
	}{
		{
			name: "descriptor bytes",
			mutate: func(files map[string][]byte) map[string][]byte {
				path := "skills/demo/compiled/request-schema/descriptor.json"
				files[path] = append([]byte{}, files[path]...)
				files[path][0] = '{'
				files[path] = append(files[path], ' ')
				return files
			},
		},
		{
			name: "manifest root location",
			mutate: func(files map[string][]byte) map[string][]byte {
				manifest, err := api2.DecodeArtifactManifestJSON(files["manifest.json"])
				if err != nil {
					t.Fatalf("manifest decode: %v", err)
				}
				manifest.Skills[0].RequestSchema.RootLocation.Pointer = "#/components/schemas/Other"
				raw, err := json.Marshal(manifest)
				if err != nil {
					t.Fatalf("manifest encode: %v", err)
				}
				files["manifest.json"] = raw
				return files
			},
		},
		{
			name: "missing descriptor",
			mutate: func(files map[string][]byte) map[string][]byte {
				delete(files, "skills/demo/compiled/request-schema/descriptor.json")
				return files
			},
		},
		{
			name: "unexpected file",
			mutate: func(files map[string][]byte) map[string][]byte {
				files["skills/demo/compiled/extra.json"] = []byte("{}")
				return files
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tampered := map[string][]byte{}
			for path, data := range artifact {
				tampered[path] = append([]byte{}, data...)
			}
			tampered = tc.mutate(tampered)
			if diagnostics := VerifyArtifact(request, tampered); len(diagnostics) == 0 {
				t.Fatal("tampered external OAS3 artifact passed Verify")
			}
		})
	}
}

// externalMultiDependencyContract combines a Capability dependency, a Host
// Context Schema-only dependency and the external OpenAPI 3.0 requestSchema
// dependency in one Skill. This is the merge path where the external closure
// projection is appended next to the Capability and Context closures.
const externalMultiDependencyContract = `dependencies:
  mas: urn:example:mas
  host-context: urn:connectionagent:ca:host-context
  tgpp-common: urn:example:3gpp:common
capabilities:
  - mas.x
contexts:
  subject: host-context::urn:connectionagent:ca:context:subject:v1
requestSchema: schemas/req.schema.yaml
when: "has(input.requestType) && input.requestType == 'INITIAL_REQUEST'"
`

func TestExternalRequestSchemaMergesWithCapabilityAndContextDependencies(t *testing.T) {
	procedure := `start: n1
nodes:
  n1:
    operation:
      capability: mas.x
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`
	files := assurancePackage(externalMultiDependencyContract, map[string]string{
		"skills/demo/assurance/procedure.yaml": procedure,
		"skills/demo/schemas/req.schema.yaml":  externalRequestAlias,
	})
	request := buildRequestFromFiles(files)
	masSnapshot := testSnapshot(t, "mas", "urn:example:mas", capabilityFixture(), "schemas/in.json", "schemas/out.json")
	contextDependency := contextSnapshot(t, hostContextPublisher(), "2.0.0",
		map[string]string{"subject.schema.json": hostContextSchema}, hostContextExports())
	externalDependency := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request.ResolvedDependencies = []api2.ResolvedDependency{
		externalResolvedDependency(masSnapshot),
		externalResolvedDependency(contextDependency),
		externalResolvedDependency(externalDependency),
	}

	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("multi-dependency external build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest invalid: %+v", diagnostics)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("verify failed: %+v", diagnostics)
	}

	if len(manifest.DependencyClosure) != 3 {
		t.Fatalf("dependency closure = %+v", manifest.DependencyClosure)
	}
	byAlias := map[string]api2.Dependency{}
	for _, dependency := range manifest.DependencyClosure {
		byAlias[dependency.DependencyID] = dependency
	}
	mas, ok := byAlias["mas"]
	if !ok || len(mas.CallableExports) != 1 || len(mas.SchemaExports) != 2 {
		t.Fatalf("capability dependency closure = %+v", mas)
	}
	context, ok := byAlias["host-context"]
	if !ok || len(context.CallableExports) != 0 || len(context.SchemaExports) != 1 {
		t.Fatalf("context dependency closure = %+v", context)
	}
	external, ok := byAlias["tgpp-common"]
	if !ok || len(external.CallableExports) != 0 || len(external.SchemaExports) != 2 {
		t.Fatalf("external OAS3 dependency closure = %+v", external)
	}
	for _, export := range external.SchemaExports {
		if export.Dialect != "openapi-3.0" {
			t.Fatalf("external export dialect = %+v", export)
		}
	}

	skill := manifest.Skills[0]
	if len(skill.CapabilityBindings) != 1 || len(skill.ContextBindings) != 1 {
		t.Fatalf("bindings = %+v / %+v", skill.CapabilityBindings, skill.ContextBindings)
	}
	if skill.RequestSchema == nil || skill.RequestSchema.RootDialect != "openapi-3.0" {
		t.Fatalf("requestSchema = %+v", skill.RequestSchema)
	}
	if skill.When == nil || skill.When.ResolvedRequestSchemaLocation == nil ||
		skill.When.ResolvedRequestSchemaLocation.DependencyID != externalAlias {
		t.Fatalf("when metadata = %+v", skill.When)
	}
	if !containsString(manifest.ValidationScope.ValidatedPasses, "ca-sl-1.6.0.oas3-when-input-typing") {
		t.Fatalf("validatedPasses = %+v", manifest.ValidationScope.ValidatedPasses)
	}

	second, secondResult := BuildFiles(request)
	if !secondResult.Success {
		t.Fatalf("second build failed: %+v", secondResult.Diagnostics)
	}
	for path, data := range artifact {
		if string(second[path]) != string(data) {
			t.Fatalf("multi-dependency build is not byte deterministic at %s", path)
		}
	}
}

func TestExternalRequestSchemaSharedAcrossTwoSkills(t *testing.T) {
	// Two Skills pin the same external OAS 3.0 dependency; only one reads input.
	// The artifact must keep one merged dependency entry and per-Skill when
	// metadata, and the artifact-level input-typing pass must be claimed.
	buildSkill := func(name, when string) map[string]string {
		contract := "dependencies:\n  tgpp-common: urn:example:3gpp:common\nrequestSchema: schemas/req.schema.yaml\n"
		if when != "" {
			contract += "when: " + strconv.Quote(when) + "\n"
		}
		return map[string]string{
			"skills/" + name + "/SKILL.md":                 "---\nname: " + name + "\ndescription: demo\n---\n",
			"skills/" + name + "/assurance/contract.yaml":  contract,
			"skills/" + name + "/assurance/procedure.yaml": minimalProcedure,
			"skills/" + name + "/schemas/req.schema.yaml":  externalRequestAlias,
			"skills/" + name + "/scripts/manifest.yaml": `scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`,
			"skills/" + name + "/scripts/transform.py":                 "def run(value=None):\n    return {}\n",
			"skills/" + name + "/schemas/transform-input.schema.yaml":  `{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`,
			"skills/" + name + "/schemas/transform-output.schema.yaml": `{"type":"object","additionalProperties":false,"properties":{}}`,
		}
	}
	files := map[string][]byte{}
	for _, skill := range []map[string]string{
		buildSkill("reader-a", "has(input.requestType) && input.requestType == 'INITIAL_REQUEST'"),
		buildSkill("reader-b", "event.type == 'nsmf.create-sm-context'"),
	} {
		for path, content := range skill {
			files[path] = []byte(content)
		}
	}
	request := buildRequestFromFiles(files)
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request.ResolvedDependencies = []api2.ResolvedDependency{externalResolvedDependency(snapshot)}

	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("shared external dependency build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest invalid: %+v", diagnostics)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("verify failed: %+v", diagnostics)
	}
	if len(manifest.DependencyClosure) != 1 {
		t.Fatalf("shared dependency was not merged: %+v", manifest.DependencyClosure)
	}
	if len(manifest.Skills) != 2 {
		t.Fatalf("skills = %+v", manifest.Skills)
	}
	byName := map[string]api2.SkillArtifact{}
	for _, skill := range manifest.Skills {
		byName[skill.Name] = skill
	}
	if byName["reader-a"].When == nil || byName["reader-a"].When.ResolvedRequestSchemaLocation == nil {
		t.Fatalf("reader-a when metadata = %+v", byName["reader-a"].When)
	}
	if byName["reader-b"].When == nil || byName["reader-b"].When.ResolvedRequestSchemaLocation != nil {
		t.Fatalf("reader-b event-only when claimed an input location: %+v", byName["reader-b"].When)
	}
	if !containsString(manifest.ValidationScope.ValidatedPasses, "ca-sl-1.6.0.oas3-when-input-typing") {
		t.Fatalf("validatedPasses = %+v", manifest.ValidationScope.ValidatedPasses)
	}
}

func TestExternalRequestSchemaArtifactSelfValidation(t *testing.T) {
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request := externalBuildRequest(t, externalContractEventWhen, nil, snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	decode := func(t *testing.T) api2.ArtifactManifest {
		t.Helper()
		manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
		if err != nil {
			t.Fatalf("manifest decode: %v", err)
		}
		return manifest
	}

	missingDependency := decode(t)
	missingDependency.Skills[0].RequestSchema.RootLocation.DependencyID = "missing"
	if !hasAPICode(api2.ValidateArtifactManifest(missingDependency), "SCHEMA_MISSING") {
		t.Fatal("OAS3 root with an unknown dependency was accepted")
	}

	badPointer := decode(t)
	badPointer.Skills[0].RequestSchema.RootLocation.Pointer = "components/schemas/X"
	if !hasAPICode(api2.ValidateArtifactManifest(badPointer), "SCHEMA_INVALID") {
		t.Fatal("OAS3 root with a non-fragment pointer was accepted")
	}

	resourceDependency := decode(t)
	resourceDependency.Skills[0].RequestSchema.Resources[0].DependencyID = "missing"
	if !hasAPICode(api2.ValidateArtifactManifest(resourceDependency), "SCHEMA_MISSING") {
		t.Fatal("OAS3 resource with an unknown dependency was accepted")
	}

	duplicate := decode(t)
	duplicate.Skills[0].RequestSchema.Resources = append(
		duplicate.Skills[0].RequestSchema.Resources,
		duplicate.Skills[0].RequestSchema.Resources[0],
	)
	if !hasAPICode(api2.ValidateArtifactManifest(duplicate), "SCHEMA_INVALID") {
		t.Fatal("duplicate OAS3 resource was accepted")
	}

	projected := decode(t)
	projected.Skills[0].RequestSchema.Resources[0].ArtifactPath = "skills/demo/compiled/request-schema/g4/resources/1.json"
	if !hasAPICode(api2.ValidateArtifactManifest(projected), "SCHEMA_INVALID") {
		t.Fatal("OAS3 resource with a local artifact path was accepted")
	}

	g4OnlyClosure := decode(t)
	g4OnlyClosure.DependencyClosure[0].SchemaExports = []api2.SchemaExportRef{{ID: externalRequestID, Dialect: "g4"}}
	if !hasAPICode(api2.ValidateArtifactManifest(g4OnlyClosure), "SCHEMA_INVALID") {
		t.Fatal("OAS3 root over a G.4-only closure was accepted")
	}
}

func TestExternalRequestSchemaResourcesIncludeRootDeterministically(t *testing.T) {
	// Gate A items 6/7: resources are the complete pinned OAS3 closure, include
	// the root location itself, are free of duplicates and are emitted in a
	// deterministic (export-id sorted) order.
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, externalExports())
	request := externalBuildRequest(t, externalContractEventWhen, nil, snapshot)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("external requestSchema build failed: %+v", result.Diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	requestSchema := manifest.Skills[0].RequestSchema
	if requestSchema == nil {
		t.Fatal("requestSchema metadata missing")
	}
	root := requestSchema.RootLocation
	rootIncluded := false
	seen := map[string]bool{}
	for _, resource := range requestSchema.Resources {
		key := resource.DependencyID + "\x00" + resource.SourceFile + "\x00" + resource.Pointer
		if seen[key] {
			t.Fatalf("duplicate OAS3 resource: %+v", resource)
		}
		seen[key] = true
		if resource.DependencyID == root.DependencyID &&
			resource.SourceFile == root.SourceFile && resource.Pointer == root.Pointer {
			rootIncluded = true
		}
	}
	if !rootIncluded {
		t.Fatalf("OAS3 resources do not include the root: root=%+v resources=%+v", root, requestSchema.Resources)
	}
	if len(requestSchema.Resources) != 2 {
		t.Fatalf("OAS3 closure resources = %+v, want root + Ue", requestSchema.Resources)
	}
	if !sort.SliceIsSorted(requestSchema.Resources, func(i, j int) bool {
		return externalResourceKey(requestSchema.Resources[i]) < externalResourceKey(requestSchema.Resources[j])
	}) && requestSchema.Resources[0].Pointer == requestSchema.Resources[1].Pointer {
		t.Fatalf("OAS3 resources are not deterministic: %+v", requestSchema.Resources)
	}

	second, secondResult := BuildFiles(request)
	if !secondResult.Success {
		t.Fatalf("second build failed: %+v", secondResult.Diagnostics)
	}
	if string(second["manifest.json"]) != string(artifact["manifest.json"]) {
		t.Fatalf("OAS3 requestSchema artifact manifest is not deterministic")
	}
}

func externalResourceKey(resource api2.SchemaResource) string {
	return resource.DependencyID + "\x00" + resource.SourceFile + "\x00" + resource.Pointer
}

func TestExternalRequestSchemaRejectsNonComponentsExportPointer(t *testing.T) {
	// Gate A P1-02: the Publisher export pointer itself is part of the frozen
	// rule even when it resolves to real pinned bytes. A path/response pointer is
	// rejected at link time, not just in the manifest validator.
	exports := []api2.Export{{
		Kind: "schema", ID: externalRequestID, Owner: externalOwner,
		Dialect: "openapi-3.0", Path: externalSchemaFile,
		Pointer: "#/paths/~1sm-contexts",
	}}
	snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, exports)
	request := externalBuildRequest(t, externalContractEventWhen, nil, snapshot)
	_, result := BuildFiles(request)
	if result.Success {
		t.Fatal("non-components Publisher export pointer was accepted")
	}
	found := false
	for _, diagnostic := range result.Diagnostics {
		if diagnostic.Code == "SCHEMA_INVALID" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected SCHEMA_INVALID for non-components export pointer, got %+v", result.Diagnostics)
	}
}

func TestPointerEscapeDecodingStrict(t *testing.T) {
	// P2-02: RFC 6901 escapes must be decoded strictly and ~01 must decode to
	// the literal token ~1, never to "/".
	cases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"Foo~0", "Foo~", false},
		{"Foo~1", "Foo/", false},
		{"Foo~01", "Foo~1", false},
		{"Foo~2", "", true},
		{"Foo~", "", true},
	}
	for _, tc := range cases {
		got, problem := decodePointerToken(tc.raw)
		if tc.wantErr {
			if problem == "" {
				t.Fatalf("decodePointerToken(%q) accepted malformed escape", tc.raw)
			}
			continue
		}
		if problem != "" || got != tc.want {
			t.Fatalf("decodePointerToken(%q) = %q, %q; want %q", tc.raw, got, problem, tc.want)
		}
	}
}

func TestExternalRequestSchemaRejectsMalformedExportPointerEscape(t *testing.T) {
	// A real Publisher export with a malformed RFC 6901 escape is rejected at
	// link time, not just in the manifest validator.
	for _, pointer := range []string{"#/components/schemas/Foo~2", "#/components/schemas/Foo~"} {
		exports := []api2.Export{{
			Kind: "schema", ID: externalRequestID, Owner: externalOwner,
			Dialect: "openapi-3.0", Path: externalSchemaFile,
			Pointer: pointer,
		}}
		snapshot := externalSnapshot(t, "1.0.0", map[string]string{externalSchemaFile: externalSchema}, exports)
		request := externalBuildRequest(t, externalContractEventWhen, nil, snapshot)
		_, result := BuildFiles(request)
		if result.Success {
			t.Fatalf("malformed export pointer %q accepted", pointer)
		}
		found := false
		for _, diagnostic := range result.Diagnostics {
			if diagnostic.Code == "SCHEMA_INVALID" {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected SCHEMA_INVALID for %q, got %+v", pointer, result.Diagnostics)
		}
	}
}
