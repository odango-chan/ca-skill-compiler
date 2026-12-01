package interop

// Go -> Python interop gate for the CA-SL 1.6.0 when artifact.
//
// The Go Compiler builds a real /2 artifact; Python loads the standard
// FileDescriptorSet and the standard cel.expr.CheckedExpr Any without parsing
// the CEL source and evaluates the same program. The test is skipped unless a
// pinned Python interpreter is provided, so an unavailable environment is
// NOT_RUN rather than a false PASS.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

const fixtureSchema = `type: object
additionalProperties: false
properties:
  requestType:
    type: string
    enum: [INITIAL_REQUEST, EXISTING_PDU_SESSION]
  id:
    type: string
required: [id]
`

const fixtureWhen = `event.type == "nsmf.create-sm-context" && has(input.requestType) && input.requestType == "INITIAL_REQUEST"`

const fixtureProcedure = `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

// nullableInteropSchema exercises the three-state nullable lowering: Missing,
// Explicit Null and a concrete Value.
const nullableInteropSchema = `type: object
additionalProperties: false
properties:
  optionalField:
    type: [string, "null"]
  id:
    type: string
required: [id]
`

func buildWhenArtifact(t *testing.T, skill, when, schema string) ([]byte, []byte) {
	t.Helper()
	files := map[string][]byte{
		"skills/" + skill + "/SKILL.md":                 []byte("---\nname: " + skill + "\ndescription: demo\n---\n"),
		"skills/" + skill + "/assurance/contract.yaml":  []byte("when: '" + when + "'\nrequestSchema: schemas/req.schema.yaml\n"),
		"skills/" + skill + "/assurance/procedure.yaml": []byte(fixtureProcedure),
		"skills/" + skill + "/schemas/req.schema.yaml":  []byte(schema),
		"skills/" + skill + "/scripts/manifest.yaml": []byte(`scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`),
		"skills/" + skill + "/scripts/transform.py":                 []byte("def run(value=None):\n    return {}\n"),
		"skills/" + skill + "/schemas/transform-input.schema.yaml":  []byte(`{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`),
		"skills/" + skill + "/schemas/transform-output.schema.yaml": []byte(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{}, ResolvedDependencies: []api2.ResolvedDependency{},
	}
	for path, data := range files {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: data})
	}
	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	checkedExpr := artifact["skills/"+skill+"/compiled/when.checked.pb"]
	descriptorSet := artifact["skills/"+skill+"/compiled/when.types.pb"]
	if len(checkedExpr) == 0 || len(descriptorSet) == 0 {
		t.Fatal("when protobuf files missing from the artifact")
	}
	return checkedExpr, descriptorSet
}

func TestGoPythonNullableThreeStateInterop(t *testing.T) {
	python := os.Getenv("CEL_INTEROP_PYTHON")
	if python == "" {
		t.Skip("CEL_INTEROP_PYTHON is not set: interop is NOT_RUN in this environment")
	}
	programs := []string{
		`has(input.optionalField)`,
		`input.optionalField == null`,
		`input.optionalField != null && input.optionalField == "INITIAL_REQUEST"`,
	}
	dir := t.TempDir()
	typesPath := filepath.Join(dir, "when.types.pb")
	checkedPaths := []string{}
	for index, when := range programs {
		checkedExpr, descriptorSet := buildWhenArtifact(t, "demo", when, nullableInteropSchema)
		if index == 0 {
			if err := os.WriteFile(typesPath, descriptorSet, 0o644); err != nil {
				t.Fatalf("write descriptor set: %v", err)
			}
		} else if string(descriptorSet) != string(mustRead(t, typesPath)) {
			t.Fatal("nullable descriptor sets differ between programs")
		}
		checkedPath := filepath.Join(dir, fmt.Sprintf("when-%d.checked.pb", index))
		if err := os.WriteFile(checkedPath, checkedExpr, 0o644); err != nil {
			t.Fatalf("write checked expr: %v", err)
		}
		checkedPaths = append(checkedPaths, checkedPath)
	}
	arguments := append([]string{"verify_nullable.py", typesPath}, checkedPaths...)
	command := exec.Command(python, arguments...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("python nullable interop failed: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), `"status": "PASS"`) {
		t.Fatalf("python nullable interop did not pass:\n%s", output)
	}
	t.Logf("python nullable interop: %s", strings.TrimSpace(string(output)))
}

const optionalArrayInteropSchema = `type: object
additionalProperties: false
properties:
  optionalArray:
    type: array
    items:
      type: string
`

func TestGoPythonOptionalArrayThreeStateInterop(t *testing.T) {
	python := os.Getenv("CEL_INTEROP_PYTHON")
	if python == "" {
		t.Skip("CEL_INTEROP_PYTHON is not set: interop is NOT_RUN in this environment")
	}
	programs := []string{
		`has(input.optionalArray)`,
		`has(input.optionalArray) && size(input.optionalArray) > 0`,
	}
	dir := t.TempDir()
	typesPath := filepath.Join(dir, "when.types.pb")
	checkedPaths := []string{}
	for index, when := range programs {
		checkedExpr, descriptorSet := buildWhenArtifact(t, "demo", when, optionalArrayInteropSchema)
		if index == 0 {
			if err := os.WriteFile(typesPath, descriptorSet, 0o644); err != nil {
				t.Fatalf("write descriptor set: %v", err)
			}
		} else if string(descriptorSet) != string(mustRead(t, typesPath)) {
			t.Fatal("optional-array descriptor sets differ between programs")
		}
		checkedPath := filepath.Join(dir, fmt.Sprintf("array-when-%d.checked.pb", index))
		if err := os.WriteFile(checkedPath, checkedExpr, 0o644); err != nil {
			t.Fatalf("write checked expr: %v", err)
		}
		checkedPaths = append(checkedPaths, checkedPath)
	}
	arguments := append([]string{"verify_array.py", typesPath}, checkedPaths...)
	command := exec.Command(python, arguments...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("python optional-array interop failed: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), `"status": "PASS"`) {
		t.Fatalf("python optional-array interop did not pass:\n%s", output)
	}
	t.Logf("python optional-array interop: %s", strings.TrimSpace(string(output)))
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return raw
}

func TestGoPythonCheckedExprInterop(t *testing.T) {
	python := os.Getenv("CEL_INTEROP_PYTHON")
	if python == "" {
		t.Skip("CEL_INTEROP_PYTHON is not set: interop is NOT_RUN in this environment")
	}
	files := map[string][]byte{
		"skills/demo/SKILL.md":                 []byte("---\nname: demo\ndescription: demo\n---\n"),
		"skills/demo/assurance/contract.yaml":  []byte("when: '" + fixtureWhen + "'\nrequestSchema: schemas/req.schema.yaml\n"),
		"skills/demo/assurance/procedure.yaml": []byte(fixtureProcedure),
		"skills/demo/schemas/req.schema.yaml":  []byte(fixtureSchema),
		"skills/demo/scripts/manifest.yaml": []byte(`scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`),
		"skills/demo/scripts/transform.py":                 []byte("def run(value=None):\n    return {}\n"),
		"skills/demo/schemas/transform-input.schema.yaml":  []byte(`{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`),
		"skills/demo/schemas/transform-output.schema.yaml": []byte(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{}, ResolvedDependencies: []api2.ResolvedDependency{},
	}
	for path, data := range files {
		request.Files = append(request.Files, api2.SourceFile{Path: path, Bytes: data})
	}
	artifact, result := sl16.BuildFiles(request)
	if !result.Success {
		t.Fatalf("build failed: %+v", result.Diagnostics)
	}
	checkedExpr := artifact["skills/demo/compiled/when.checked.pb"]
	descriptorSet := artifact["skills/demo/compiled/when.types.pb"]
	if len(checkedExpr) == 0 || len(descriptorSet) == 0 {
		t.Fatal("when protobuf files missing from the artifact")
	}
	dir := t.TempDir()
	checkedPath := filepath.Join(dir, "when.checked.pb")
	typesPath := filepath.Join(dir, "when.types.pb")
	if err := os.WriteFile(checkedPath, checkedExpr, 0o644); err != nil {
		t.Fatalf("write checked expr: %v", err)
	}
	if err := os.WriteFile(typesPath, descriptorSet, 0o644); err != nil {
		t.Fatalf("write descriptor set: %v", err)
	}
	command := exec.Command(python, "verify_when.py", checkedPath, typesPath)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("python interop failed: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), `"status": "PASS"`) {
		t.Fatalf("python interop did not pass:\n%s", output)
	}
	t.Logf("python interop: %s", strings.TrimSpace(string(output)))
}
