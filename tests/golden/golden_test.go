package golden

// Execution harness for the 24 declarative CA-SL 1.6.0 golden cases.
//
// Every case is accounted for. Cases the Compiler can actually decide are
// executed against the real 1.6.0 pipeline; cases owned by the Host runtime or
// blocked on the SR-031 Source Bundle are reported with that status instead of
// being counted as PASS. The vendored golden file is hash-checked so the
// expectations cannot be silently edited.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

const goldenPath = "ca-sl-1.6.0/golden-cases.json"
const goldenSHA256 = "092667805567c931f9b3f58db95d00e3f6461bd15f11d7128c2989f5a6c3516b"

type goldenFile struct {
	GoldenVersion string `json:"goldenVersion"`
	Cases         []struct {
		ID       string `json:"id"`
		Domain   string `json:"domain"`
		Scenario string `json:"scenario"`
		Expected string `json:"expected"`
	} `json:"cases"`
}

type binding struct {
	class      string // "compiler", "host", "blocked"
	owner      string
	note       string
	interim    bool
	files      map[string]string
	wantAccept bool
	wantCode   string
}

const procedureFixture = `start: n1
nodes:
  n1:
    operation:
      script: transform
      arguments: {}
      routes:
        SUCCEEDED: SUCCEEDED
`

const optionalRequestTypeSchema = `type: object
additionalProperties: false
properties:
  requestType:
    type: string
    enum: [INITIAL_REQUEST, EXISTING_PDU_SESSION]
`

const nullableRequestTypeSchema = `type: object
additionalProperties: false
properties:
  optionalField:
    type: [string, "null"]
`

func assurancePackage(contract string, extra map[string]string) map[string]string {
	files := map[string]string{
		"skills/demo/SKILL.md":                             "---\nname: demo\ndescription: demo\n---\n",
		"skills/demo/assurance/contract.yaml":              contract,
		"skills/demo/assurance/procedure.yaml":             procedureFixture,
		"skills/demo/scripts/manifest.yaml":                defaultTransformRegistry,
		"skills/demo/scripts/transform.py":                 defaultTransformScript,
		"skills/demo/schemas/transform-input.schema.yaml":  defaultTransformInputSchema,
		"skills/demo/schemas/transform-output.schema.yaml": defaultTransformOutputSchema,
	}
	for path, content := range extra {
		files[path] = content
	}
	return files
}

const defaultTransformRegistry = `scripts:
  transform:
    file: scripts/transform.py
    entrypoint: run
    purpose: transform
    inputSchema: schemas/transform-input.schema.yaml
    outputSchema: schemas/transform-output.schema.yaml
`

const defaultTransformScript = `def run(value=None):
    return {}
`

const defaultTransformInputSchema = `{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}`

const defaultTransformOutputSchema = `{"type":"object","additionalProperties":false,"properties":{}}`

func bindings() map[string]binding {
	closedSchema := assurancePackage("{}", map[string]string{
		"skills/demo/schemas/req.schema.yaml": "type: object\nadditionalProperties: false\nproperties:\n  a:\n    type: string\n",
	})
	return map[string]binding{
		"G0-001": {class: "compiler", wantAccept: true, files: map[string]string{
			"skills/plain/SKILL.md": "---\nname: plain\n---\n",
		}},
		"G0-002": {class: "compiler", wantCode: "UNKNOWN_FIELD", files: assurancePackage("{}", map[string]string{
			"skills/demo/SKILL.md": "---\nname: demo\nwhen: \"event.type == 'x'\"\n---\n",
		})},
		"G0-003": {class: "compiler", wantAccept: true, files: assurancePackage(`when: "event.type == 'nsmf.create-sm-context'"`, nil)},
		"G0-004": {class: "compiler", wantCode: "CEL_INVALID", files: assurancePackage(`when: "event.id == 'x'"`, nil)},
		"G0-005": {class: "host", owner: "F02/SR-005/006"},
		"G0-006": {class: "host", owner: "F02/SR-005/006"},
		"G0-007": {class: "host", owner: "F02/SR-005/006"},
		"G0-008": {class: "host", owner: "F02/SR-005/006"},
		"G0-009": {class: "compiler", wantCode: "CEL_INVALID", files: assurancePackage(`when: "input.requestType == 'INITIAL_REQUEST'"`, nil)},
		"G0-010": {class: "compiler", wantCode: "CEL_INVALID", files: assurancePackage(
			`when: "input.requestType == 'INITIAL_REQUEST'"`+"\nrequestSchema: schemas/req.schema.yaml\n",
			map[string]string{"skills/demo/schemas/req.schema.yaml": optionalRequestTypeSchema})},
		"G0-011": {class: "compiler", wantAccept: true, files: assurancePackage(
			`when: "has(input.requestType) && input.requestType == 'INITIAL_REQUEST'"`+"\nrequestSchema: schemas/req.schema.yaml\n",
			map[string]string{"skills/demo/schemas/req.schema.yaml": optionalRequestTypeSchema})},
		"G0-012": {class: "compiler", wantCode: "CEL_INVALID", files: assurancePackage(
			`when: "has(input.requestType) && input.requestType == 1"`+"\nrequestSchema: schemas/req.schema.yaml\n",
			map[string]string{"skills/demo/schemas/req.schema.yaml": optionalRequestTypeSchema})},
		"G0-013": {class: "compiler", wantCode: "CEL_INVALID", files: assurancePackage(
			`when: "input.optionalField == 'x'"`+"\nrequestSchema: schemas/req.schema.yaml\n",
			map[string]string{"skills/demo/schemas/req.schema.yaml": nullableRequestTypeSchema})},
		"G0-014": {class: "host", owner: "F02/SR-005/006"},
		"G0-015": {class: "compiler", wantAccept: true, files: closedSchema},
		"G0-016": {class: "compiler", wantCode: "SCHEMA_INVALID", files: assurancePackage(
			"requestSchema: schemas/req.schema.yaml\n",
			map[string]string{"skills/demo/schemas/req.schema.yaml": "type: object\nproperties:\n  a:\n    type: string\n"})},
		"G0-017": {class: "compiler", wantCode: "SCHEMA_INVALID", files: assurancePackage(
			"requestSchema: schemas/req.schema.yaml\n",
			map[string]string{"skills/demo/schemas/req.schema.yaml": "type: object\nadditionalProperties: false\nallOf:\n  - type: object\n"})},
		"G0-018": {class: "blocked", owner: "SR-031 Source Bundle"},
		"G0-019": {class: "blocked", owner: "SR-031 Source Bundle"},
		"G0-020": {class: "blocked", owner: "SR-031 Source Bundle"},
		"G0-021": {class: "blocked", owner: "SR-031 Source Bundle"},
		"G0-022": {class: "blocked", owner: "SR-031 Source Bundle"},
		"G0-023": {class: "blocked", owner: "SR-031 Source Bundle / OAS3 union"},
		"G0-024": {class: "blocked", owner: "SR-031 Source Bundle / OAS3 union"},
	}
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestGoldenCasesExecuted(t *testing.T) {
	if got := fileSHA256(t, goldenPath); got != goldenSHA256 {
		t.Fatalf("vendored golden file was modified: sha256 %s != %s", got, goldenSHA256)
	}
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var document goldenFile
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("decode golden: %v", err)
	}
	if document.GoldenVersion != "1.6.0" {
		t.Fatalf("goldenVersion = %q", document.GoldenVersion)
	}
	if len(document.Cases) != 24 {
		t.Fatalf("case count = %d, want 24", len(document.Cases))
	}
	table := bindings()
	if len(table) != 24 {
		t.Fatalf("binding count = %d", len(table))
	}
	for _, goldenCase := range document.Cases {
		if _, ok := table[goldenCase.ID]; !ok {
			t.Fatalf("golden case has no execution binding: %s", goldenCase.ID)
		}
	}

	report := []map[string]any{}
	compilerRuns := 0
	hostCases := 0
	blockedCases := 0
	for _, goldenCase := range document.Cases {
		entry := map[string]any{
			"id": goldenCase.ID, "expected": goldenCase.Expected,
			"domain": goldenCase.Domain, "scenario": goldenCase.Scenario,
		}
		binding := table[goldenCase.ID]
		switch binding.class {
		case "compiler":
			compilerRuns++
			files := map[string][]byte{}
			for path, content := range binding.files {
				files[path] = []byte(content)
			}
			_, diagnostics := sl16.Check(files)
			accepted := len(diagnostics) == 0
			actual := "STATIC_ACCEPT"
			codes := []string{}
			for _, diagnostic := range diagnostics {
				codes = append(codes, diagnostic.Code)
				if actual == "STATIC_ACCEPT" {
					actual = diagnostic.Code
				}
			}
			sort.Strings(codes)
			entry["actual"] = actual
			entry["codes"] = codes
			if binding.wantAccept {
				if !accepted {
					entry["status"] = "FAIL"
					t.Errorf("%s: expected STATIC_ACCEPT, got %v", goldenCase.ID, codes)
				} else {
					entry["status"] = "PASS"
				}
			} else {
				matched := false
				for _, code := range codes {
					if code == binding.wantCode {
						matched = true
					}
				}
				if !matched {
					entry["status"] = "FAIL"
					t.Errorf("%s: expected %s, got %v", goldenCase.ID, binding.wantCode, codes)
				} else if binding.interim {
					entry["status"] = "PASS_WITH_LIMITATION"
					entry["note"] = binding.note
				} else {
					entry["status"] = "PASS"
				}
			}
		case "host":
			hostCases++
			entry["status"] = "NOT_APPLICABLE_HOST"
			entry["owner"] = binding.owner
		case "blocked":
			blockedCases++
			entry["status"] = "BLOCKED_SR031"
			entry["owner"] = binding.owner
		}
		report = append(report, entry)
	}
	if compilerRuns != 12 || hostCases != 5 || blockedCases != 7 {
		t.Fatalf("classification counts = compiler %d, host %d, blocked %d; want 12/5/7", compilerRuns, hostCases, blockedCases)
	}
	encoded, _ := json.MarshalIndent(map[string]any{
		"goldenVersion": document.GoldenVersion,
		"fileSHA256":    goldenSHA256,
		"compilerRuns":  compilerRuns,
		"hostCases":     hostCases,
		"blockedCases":  blockedCases,
		"cases":         report,
	}, "", "  ")
	if path := os.Getenv("GOLDEN_REPORT"); path != "" {
		if err := os.WriteFile(path, encoded, 0o644); err != nil {
			t.Fatalf("write report: %v", err)
		}
	}
	t.Logf("golden report:\n%s", encoded)
}
