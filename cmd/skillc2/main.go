// Command skillc2 is the CA-SL 1.6.0-only Compiler 3.0.0 CLI surface.
//
// It exposes only the /2 API. There is no v1alpha5 flag, target, alias or
// fallback: an old BuildRequest fails admission and the process exits non-zero.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: skillc2 <check|build|verify|inspect> --request <file> [--out <dir>|--artifact <dir>]")
		return 2
	}
	command := args[0]
	flags := map[string]string{}
	for index := 1; index < len(args); index++ {
		argument := args[index]
		if len(argument) < 3 || argument[:2] != "--" {
			fmt.Fprintf(stderr, "unexpected argument: %s\n", argument)
			return 2
		}
		name := argument[2:]
		if index+1 >= len(args) {
			fmt.Fprintf(stderr, "missing value for --%s\n", name)
			return 2
		}
		flags[name] = args[index+1]
		index++
	}
	requestPath := flags["request"]
	if requestPath == "" {
		fmt.Fprintln(stderr, "--request is required")
		return 2
	}
	raw, err := os.ReadFile(requestPath)
	if err != nil {
		fmt.Fprintf(stderr, "read request: %v\n", err)
		return 2
	}
	request, err := api2.DecodeBuildRequestJSON(raw)
	if err != nil {
		writeResult(stdout, failed(api2.Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "REQUEST_INVALID", Message: err.Error()}))
		return 1
	}
	switch command {
	case "check":
		return runCheck(request, stdout)
	case "build":
		out := flags["out"]
		if out == "" {
			fmt.Fprintln(stderr, "build requires --out")
			return 2
		}
		return runBuild(request, out, stdout)
	case "verify":
		artifact := flags["artifact"]
		if artifact == "" {
			fmt.Fprintln(stderr, "verify requires --artifact")
			return 2
		}
		return runVerify(request, artifact, stdout)
	case "inspect":
		return runInspect(request, stdout)
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", command)
		return 2
	}
}

func runCheck(request api2.BuildRequest, stdout io.Writer) int {
	if diagnostics := api2.ValidateBuildRequest(request); len(diagnostics) > 0 {
		writeResult(stdout, failed(diagnostics...))
		return 1
	}
	files := map[string][]byte{}
	for _, file := range request.Files {
		files[file.Path] = file.Bytes
	}
	_, diagnostics := sl16.Check(files)
	result := api2.BuildResult{
		APIVersion: api2.BuildResultAPIVersion, Success: len(diagnostics) == 0,
		Diagnostics: []api2.Diagnostic{}, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{},
	}
	for _, diagnostic := range diagnostics {
		result.Diagnostics = append(result.Diagnostics, api2.Diagnostic{
			Severity: diagnostic.Severity, Phase: diagnostic.Phase, Code: diagnostic.Code,
			Path: diagnostic.Path, Line: diagnostic.Line, Column: diagnostic.Column, Message: diagnostic.Message,
		})
	}
	writeResult(stdout, result)
	if result.Success {
		return 0
	}
	return 1
}

func runBuild(request api2.BuildRequest, out string, stdout io.Writer) int {
	artifact, result := sl16.BuildFiles(request)
	writeResult(stdout, result)
	if !result.Success {
		return 1
	}
	if diagnostics := sl16.VerifyArtifact(request, artifact); len(diagnostics) > 0 {
		writeResult(stdout, api2.BuildResult{APIVersion: api2.BuildResultAPIVersion, Success: false, Diagnostics: diagnostics, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{}})
		return 1
	}
	if err := writeArtifactAtomic(out, artifact); err != nil {
		fmt.Fprintf(stdout, "%s\n", err)
		return 1
	}
	return 0
}

func runVerify(request api2.BuildRequest, artifactPath string, stdout io.Writer) int {
	artifact, err := readArtifact(artifactPath)
	if err != nil {
		writeResult(stdout, failed(api2.Diagnostic{Severity: "error", Phase: "C_STATIC", Code: "ARTIFACT_VERIFY_INVALID", Message: err.Error()}))
		return 1
	}
	diagnostics := sl16.VerifyArtifact(request, artifact)
	result := api2.BuildResult{
		APIVersion: api2.BuildResultAPIVersion, Success: len(diagnostics) == 0,
		Diagnostics: diagnostics, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{},
	}
	if result.Diagnostics == nil {
		result.Diagnostics = []api2.Diagnostic{}
	}
	writeResult(stdout, result)
	if result.Success {
		return 0
	}
	return 1
}

func runInspect(request api2.BuildRequest, stdout io.Writer) int {
	inspection := sl16.Inspect(request)
	raw, err := json.Marshal(inspection)
	if err != nil {
		fmt.Fprintln(stdout, `{"apiVersion":"`+api2.DependencyInspectionAPIVersion+`","diagnostics":[]}`)
		return 1
	}
	fmt.Fprintln(stdout, string(raw))
	for _, diagnostic := range inspection.Diagnostics {
		if diagnostic.Severity == "error" {
			return 1
		}
	}
	return 0
}

func writeArtifactAtomic(out string, artifact map[string][]byte) error {
	parent := filepath.Dir(out)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("output directory already exists: %s", out)
	}
	temp, err := os.MkdirTemp(parent, ".skillc2-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	paths := make([]string, 0, len(artifact))
	for path := range artifact {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		target := filepath.Join(temp, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, artifact[path], 0o644); err != nil {
			return err
		}
	}
	return os.Rename(temp, out)
}

func readArtifact(root string) (map[string][]byte, error) {
	artifact := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		artifact[filepath.ToSlash(relative)] = data
		return nil
	})
	return artifact, err
}

func failed(diagnostics ...api2.Diagnostic) api2.BuildResult {
	return api2.BuildResult{
		APIVersion: api2.BuildResultAPIVersion, Success: false,
		Diagnostics: diagnostics, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{},
	}
}

func writeResult(stdout io.Writer, result api2.BuildResult) {
	raw, err := json.Marshal(result)
	if err != nil {
		fmt.Fprintln(stdout, `{"apiVersion":"`+api2.BuildResultAPIVersion+`","success":false}`)
		return
	}
	fmt.Fprintln(stdout, string(raw))
}
