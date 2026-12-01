package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

const minimalProcedure = `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

func testRequest(t *testing.T) []byte {
	t.Helper()
	files := map[string]string{
		"skills/demo/SKILL.md":                 "---\nname: demo\ndescription: demo\n---\n",
		"skills/demo/assurance/contract.yaml":  "{}\n",
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/scripts/manifest.yaml": `scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`,
		"skills/demo/scripts/transform.py":                 "def run(value=None):\n    return {}\n",
		"skills/demo/schemas/transform-input.schema.yaml":  `{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`,
		"skills/demo/schemas/transform-output.schema.yaml": `{"type":"object","additionalProperties":false,"properties":{}}`,
	}
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{}, ResolvedDependencies: []api2.ResolvedDependency{},
	}
	for path, content := range files {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: []byte(content)})
	}
	raw, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	return raw
}

func writeRequest(t *testing.T, raw []byte) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "request.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write request: %v", err)
	}
	return path
}

func TestCLIEndToEndCheckBuildVerify(t *testing.T) {
	requestPath := writeRequest(t, testRequest(t))
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", "--request", requestPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exited %d: %s %s", code, stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"inspect", "--request", requestPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("inspect exited %d: %s %s", code, stdout.String(), stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte(api2.DependencyInspectionAPIVersion)) {
		t.Fatalf("inspect output missing api version: %s", stdout.String())
	}

	out := filepath.Join(t.TempDir(), "artifact")
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"build", "--request", requestPath, "--out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("build exited %d: %s %s", code, stdout.String(), stderr.String())
	}
	for _, path := range []string{"manifest.json", "skills/demo/compiled/procedure.json"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(path))); err != nil {
			t.Fatalf("missing artifact %s: %v", path, err)
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"verify", "--request", requestPath, "--artifact", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("verify exited %d: %s %s", code, stdout.String(), stderr.String())
	}

	procedure := filepath.Join(out, "skills", "demo", "compiled", "procedure.json")
	data, err := os.ReadFile(procedure)
	if err != nil {
		t.Fatalf("read procedure: %v", err)
	}
	data[0] = 'X'
	if err := os.WriteFile(procedure, data, 0o644); err != nil {
		t.Fatalf("tamper procedure: %v", err)
	}
	stdout.Reset()
	if code := run([]string{"verify", "--request", requestPath, "--artifact", out}, &stdout, &stderr); code != 1 {
		t.Fatalf("tampered verify exited %d, want 1", code)
	}
}

func TestCLICheckIsSnapshotAware(t *testing.T) {
	// An external OAS 3.0 requestSchema root with an input-typed when can only be
	// typed with the pinned snapshot; `check` must behave exactly like Build's
	// static phase instead of reporting the snapshot-less boundary.
	packageFiles := map[string]string{
		"skills/demo/SKILL.md":                 "---\nname: demo\ndescription: demo\n---\n",
		"skills/demo/assurance/contract.yaml":  "dependencies:\n  tgpp-common: urn:example:3gpp:common\nrequestSchema: schemas/req.schema.yaml\nwhen: \"has(input.requestType) && input.requestType == 'INITIAL_REQUEST'\"\n",
		"skills/demo/assurance/procedure.yaml": minimalProcedure,
		"skills/demo/schemas/req.schema.yaml":  "$ref: tgpp-common::urn:example:3gpp:SmContextCreateData\n",
		"skills/demo/scripts/manifest.yaml": `scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`,
		"skills/demo/scripts/transform.py":                 "def run(value=None):\n    return {}\n",
		"skills/demo/schemas/transform-input.schema.yaml":  `{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`,
		"skills/demo/schemas/transform-output.schema.yaml": `{"type":"object","additionalProperties":false,"properties":{}}`,
	}
	source := `{"components": {"schemas": {"SmContextCreateData": {"type": "object", "required": ["supi"], "properties": {"supi": {"type": "string"}, "requestType": {"type": "string", "enum": ["INITIAL_REQUEST"]}}}}}}`
	manifest := map[string]any{
		"apiVersion":     api2.InterfacePackageAPIVersion,
		"packageId":      "urn:example:3gpp:common",
		"version":        "1.0.0",
		"languageTarget": api2.LanguageTarget,
		"publisher":      map[string]any{"id": "urn:example:publisher:3gpp", "kind": "3gpp-common"},
		"dependencies":   []any{},
		"exports": []any{map[string]any{
			"kind": "schema", "id": "urn:example:3gpp:SmContextCreateData",
			"owner": "urn:example:publisher:3gpp", "dialect": "openapi-3.0",
			"path": "TS29502.json", "pointer": "#/components/schemas/SmContextCreateData",
		}},
		"files": []any{map[string]any{"path": "TS29502.json"}},
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{},
		ResolvedDependencies: []api2.ResolvedDependency{{
			DependencyID: "tgpp-common", Kind: api2.DependencyKindInterfacePackage,
			StablePackageID: "urn:example:3gpp:common", Version: "1.0.0",
			Publisher:      api2.Publisher{ID: "urn:example:publisher:3gpp", Kind: "3gpp-common"},
			LanguageTarget: api2.LanguageTarget, InterfacePackagePath: "manifest.json",
			Files: []api2.SnapshotFile{
				{Path: "manifest.json", Bytes: manifestBytes},
				{Path: "TS29502.json", Bytes: []byte(source)},
			},
		}},
	}
	for path, content := range packageFiles {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: []byte(content)})
	}
	raw, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	requestPath := writeRequest(t, raw)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", "--request", requestPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("snapshot-aware check exited %d: %s %s", code, stdout.String(), stderr.String())
	}

	// Without the pinned dependency the same package fails closed.
	request.ResolvedDependencies = []api2.ResolvedDependency{}
	raw, _ = json.Marshal(request)
	requestPath = writeRequest(t, raw)
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check", "--request", requestPath}, &stdout, &stderr); code != 1 {
		t.Fatalf("check without pinned snapshot exited %d, want 1: %s", code, stdout.String())
	}
	// A request that selects no target fails the static check exactly like Build.
	request.Targets = []string{"missing-skill"}
	raw, _ = json.Marshal(request)
	requestPath = writeRequest(t, raw)
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check", "--request", requestPath}, &stdout, &stderr); code != 1 {
		t.Fatalf("check with unselected target exited %d, want 1: %s", code, stdout.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("TARGET_MISSING")) {
		t.Fatalf("missing TARGET_MISSING diagnostic: %s", stdout.String())
	}
}

func TestCLIRejectsLegacyRequestAndExistingOutput(t *testing.T) {
	legacy := api2.BuildRequest{
		APIVersion:           "connectionagent.io/compiler-build-request/v1alpha5",
		LanguageTarget:       "connectionagent.io/v1alpha5",
		Files:                []api2.SourceFile{{Path: "skills/demo/SKILL.md", Bytes: []byte("---\nname: demo\n---\n")}},
		ResolvedDependencies: []api2.ResolvedDependency{},
	}
	raw, _ := json.Marshal(legacy)
	requestPath := writeRequest(t, raw)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", "--request", requestPath}, &stdout, &stderr); code != 1 {
		t.Fatalf("legacy check exited %d, want 1", code)
	}

	requestPath = writeRequest(t, testRequest(t))
	out := filepath.Join(t.TempDir(), "artifact")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if code := run([]string{"build", "--request", requestPath, "--out", out}, &stdout, &stderr); code != 1 {
		t.Fatalf("build over existing dir exited %d, want 1", code)
	}
}
