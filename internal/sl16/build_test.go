package sl16

import (
	"bytes"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

func buildRequestFromFiles(files map[string][]byte) api2.BuildRequest {
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{}, ResolvedDependencies: []api2.ResolvedDependency{},
	}
	for path, data := range files {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: data})
	}
	return request
}

func simpleProcedurePackage() map[string][]byte {
	return assurancePackage("{}", map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
	})
}

func TestBuildProcedureOnlyArtifact(t *testing.T) {
	request := buildRequestFromFiles(simpleProcedurePackage())
	files, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	for _, path := range []string{
		"manifest.json",
		"skills/demo/compiled/procedure.json",
		"skills/demo/compiled/ingress-links.json",
	} {
		if _, ok := files[path]; !ok {
			t.Fatalf("missing artifact file: %s (have %v)", path, sortedKeys2(files))
		}
	}
	manifest, err := api2.DecodeArtifactManifestJSON(files["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest invalid: %+v", diagnostics)
	}
	if len(result.OutputFiles) != 5 {
		t.Fatalf("outputFiles = %+v", result.OutputFiles)
	}
	for _, path := range []string{
		"skills/demo/compiled/scripts/transform.py",
		"skills/demo/compiled/scripts/schemas/1.json",
		"skills/demo/compiled/scripts/schemas/2.json",
	} {
		if _, ok := files[path]; !ok {
			t.Fatalf("missing script artifact file: %s (have %v)", path, sortedKeys2(files))
		}
	}
}

func TestBuildIsByteDeterministicAndVerifyRejectsTamper(t *testing.T) {
	request := buildRequestFromFiles(simpleProcedurePackage())
	first, _ := BuildFiles(request)
	second, _ := BuildFiles(request)
	if len(first) != len(second) {
		t.Fatalf("file set differs")
	}
	for path, data := range first {
		if !bytes.Equal(data, second[path]) {
			t.Fatalf("non-deterministic bytes: %s", path)
		}
	}
	if diagnostics := VerifyArtifact(request, first); len(diagnostics) != 0 {
		t.Fatalf("verify rejected a clean artifact: %+v", diagnostics)
	}

	tampered := map[string][]byte{}
	for path, data := range first {
		tampered[path] = data
	}
	tampered["skills/demo/compiled/procedure.json"] = append([]byte{}, first["skills/demo/compiled/procedure.json"]...)
	tampered["skills/demo/compiled/procedure.json"][0] = 'X'
	if diagnostics := VerifyArtifact(request, tampered); !containsCode(diagnostics, "ARTIFACT_VERIFY_INVALID") {
		t.Fatalf("verify accepted tampered artifact: %+v", diagnostics)
	}

	missing := map[string][]byte{}
	for path, data := range first {
		if path != "skills/demo/compiled/ingress-links.json" {
			missing[path] = data
		}
	}
	if diagnostics := VerifyArtifact(request, missing); !containsCode(diagnostics, "ARTIFACT_VERIFY_INVALID") {
		t.Fatalf("verify accepted missing file: %+v", diagnostics)
	}
}

func TestBuildFailureCarriesNoOutput(t *testing.T) {
	files := assurancePackage("when: \"input.requestType == 'INITIAL_REQUEST'\"", map[string]string{
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
	})
	result := Build(buildRequestFromFiles(files))
	if result.Success {
		t.Fatal("invalid package built")
	}
	if len(result.OutputFiles) != 0 {
		t.Fatalf("failed build carries output: %+v", result.OutputFiles)
	}
	if len(result.Diagnostics) == 0 {
		t.Fatal("failed build carries no diagnostic")
	}
	if result.APIVersion != api2.BuildResultAPIVersion {
		t.Fatalf("result apiVersion = %q", result.APIVersion)
	}
}

func TestBuildInputWhenArtifact(t *testing.T) {
	files := assurancePackage(
		"when: \"has(input.requestType) && input.requestType == 'INITIAL_REQUEST'\"\nrequestSchema: schemas/req.schema.yaml\n",
		map[string]string{
			"skills/demo/assurance/procedure.yaml": minimalProcedure,
			"skills/demo/schemas/req.schema.yaml":  inputSchema,
		},
	)
	request := buildRequestFromFiles(files)
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	for _, path := range []string{
		"skills/demo/compiled/when.checked.pb",
		"skills/demo/compiled/when.types.pb",
		"skills/demo/compiled/request-schema/descriptor.json",
		"skills/demo/compiled/request-schema/g4/root.json",
	} {
		if _, ok := artifact[path]; !ok {
			t.Fatalf("missing %s", path)
		}
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if diagnostics := api2.ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("manifest invalid: %+v", diagnostics)
	}
	skill := manifest.Skills[0]
	if skill.RequestSchema == nil || skill.When == nil {
		t.Fatalf("manifest metadata missing: %+v", skill)
	}
	if diagnostics := VerifyArtifact(request, artifact); len(diagnostics) != 0 {
		t.Fatalf("verify failed: %+v", diagnostics)
	}
}

func TestVerifyRejectsLegacyArtifactVersion(t *testing.T) {
	request := buildRequestFromFiles(simpleProcedurePackage())
	artifact, _ := BuildFiles(request)
	legacy := map[string][]byte{}
	for path, data := range artifact {
		legacy[path] = data
	}
	manifest := bytes.ReplaceAll(artifact["manifest.json"], []byte(api2.ArtifactManifestAPIVersion), []byte("connectionagent.io/compiler-artifact/v1alpha5"))
	legacy["manifest.json"] = manifest
	if diagnostics := VerifyArtifact(request, legacy); !containsCode(diagnostics, "API_VERSION_MISMATCH") {
		t.Fatalf("legacy artifact not rejected: %+v", diagnostics)
	}
}

func containsCode(diagnostics []api2.Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}

func sortedKeys2(files map[string][]byte) []string {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	return keys
}

func TestBuildSuccessKeepsWarningDiagnostics(t *testing.T) {
	request := buildRequestFromFiles(simpleProcedurePackage())
	snapshot := testSnapshot(t, "mas", "urn:example:mas", []api2.Export{
		{Kind: "schema", ID: "urn:unused", Owner: "o", Dialect: "g4", Path: "schemas/unused.json"},
	}, "schemas/unused.json")
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if !result.Success {
		t.Fatalf("warning-only build failed: %+v", result.Diagnostics)
	}
	if !containsCode(result.Diagnostics, "UNUSED_DEPENDENCY") {
		t.Fatalf("successful BuildResult dropped the warning: %+v", result.Diagnostics)
	}
	if len(result.DependencyClosure) != 0 {
		t.Fatalf("unused dependency entered closure: %+v", result.DependencyClosure)
	}
	if diagnostics := api2.ValidateBuildResult(result); len(diagnostics) != 0 {
		t.Fatalf("result with warning invalid: %+v", diagnostics)
	}
	manifest, err := api2.DecodeArtifactManifestJSON(artifact["manifest.json"])
	if err != nil {
		t.Fatalf("manifest decode: %v", err)
	}
	if len(manifest.DependencyClosure) != 0 {
		t.Fatalf("manifest closure = %+v", manifest.DependencyClosure)
	}
}

func TestBuildFailureKeepsEarlierWarnings(t *testing.T) {
	// CA-SL 1.6.0 Script argument binding resolves literals before assembly, so
	// a non-finite scalar is now a SCRIPT_CONTRACT_INVALID failure. The invariant
	// under test is that a failure raised after dependency resolution still
	// carries the earlier UNUSED_DEPENDENCY warning.
	procedure := "start: n1\nnodes:\n  n1:\n    operation:\n      script: transform\n      arguments:\n        value: .inf\n      routes:\n        SUCCEEDED: SUCCEEDED\n"
	files := assurancePackage("{}", map[string]string{"skills/demo/assurance/procedure.yaml": procedure})
	request := buildRequestFromFiles(files)
	snapshot := testSnapshot(t, "mas", "urn:example:mas", []api2.Export{
		{Kind: "schema", ID: "urn:unused", Owner: "o", Dialect: "g4", Path: "schemas/unused.json"},
	}, "schemas/unused.json")
	request.ResolvedDependencies = []api2.ResolvedDependency{{
		DependencyID: snapshot.Alias, Kind: api2.DependencyKindInterfacePackage,
		StablePackageID: snapshot.StablePackageID, Version: snapshot.Version,
		Publisher: snapshot.Publisher, LanguageTarget: api2.LanguageTarget,
		InterfacePackagePath: snapshot.InterfacePackagePath, Files: snapshotFiles(snapshot),
	}}
	artifact, result := BuildFiles(request)
	if result.Success || len(artifact) != 0 {
		t.Fatalf("assembly failure produced an artifact: %+v", result)
	}
	if !containsCode(result.Diagnostics, "UNUSED_DEPENDENCY") || !containsCode(result.Diagnostics, "SCRIPT_CONTRACT_INVALID") {
		t.Fatalf("failure diagnostics dropped the earlier warning: %+v", result.Diagnostics)
	}
}
