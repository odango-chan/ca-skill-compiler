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
