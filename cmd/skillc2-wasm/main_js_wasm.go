//go:build js && wasm

// Command skillc2-wasm exposes the same CA-SL 1.6.0 /2 core as the native CLI.
// There is no second implementation: check/build/verify/inspect call internal/sl16.
package main

import (
	"encoding/base64"
	"encoding/json"
	"syscall/js"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
	"github.com/odango-chan/ca-skill-compiler/internal/sl16"
)

func respond(command string) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return errorJSON("REQUEST_INVALID", "expected BuildRequest JSON string")
		}
		request, err := api2.DecodeBuildRequestJSON([]byte(args[0].String()))
		if err != nil {
			return errorJSON("REQUEST_INVALID", err.Error())
		}
		switch command {
		case "check":
			if diagnostics := api2.ValidateBuildRequest(request); len(diagnostics) > 0 {
				return resultJSON(api2.BuildResult{APIVersion: api2.BuildResultAPIVersion, Success: false, Diagnostics: diagnostics, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{}})
			}
			files := map[string][]byte{}
			for _, file := range request.Files {
				files[file.Path] = file.Bytes
			}
			_, diagnostics := sl16.Check(files)
			result := api2.BuildResult{APIVersion: api2.BuildResultAPIVersion, Success: len(diagnostics) == 0, Diagnostics: []api2.Diagnostic{}, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{}}
			for _, diagnostic := range diagnostics {
				result.Diagnostics = append(result.Diagnostics, api2.Diagnostic{Severity: diagnostic.Severity, Phase: diagnostic.Phase, Code: diagnostic.Code, Path: diagnostic.Path, Line: diagnostic.Line, Column: diagnostic.Column, Message: diagnostic.Message})
			}
			return resultJSON(result)
		case "build":
			artifact, result := sl16.BuildFiles(request)
			if !result.Success {
				return resultJSON(result)
			}
			encoded := map[string]string{}
			for path, data := range artifact {
				encoded[path] = base64.StdEncoding.EncodeToString(data)
			}
			payload := map[string]any{"result": result, "files": encoded}
			raw, err := json.Marshal(payload)
			if err != nil {
				return errorJSON("INTERNAL", err.Error())
			}
			return string(raw)
		default:
			return errorJSON("REQUEST_INVALID", "unknown command")
		}
	})
}

func verifyRespond() js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 2 || args[0].Type() != js.TypeString || args[1].Type() != js.TypeString {
			return errorJSON("REQUEST_INVALID", "expected request JSON and artifact JSON")
		}
		request, err := api2.DecodeBuildRequestJSON([]byte(args[0].String()))
		if err != nil {
			return errorJSON("REQUEST_INVALID", err.Error())
		}
		encoded := map[string]string{}
		if err := json.Unmarshal([]byte(args[1].String()), &encoded); err != nil {
			return errorJSON("ARTIFACT_VERIFY_INVALID", err.Error())
		}
		artifact := map[string][]byte{}
		for path, value := range encoded {
			data, err := base64.StdEncoding.DecodeString(value)
			if err != nil {
				return errorJSON("ARTIFACT_VERIFY_INVALID", err.Error())
			}
			artifact[path] = data
		}
		diagnostics := sl16.VerifyArtifact(request, artifact)
		if diagnostics == nil {
			diagnostics = []api2.Diagnostic{}
		}
		raw, err := json.Marshal(diagnostics)
		if err != nil {
			return errorJSON("INTERNAL", err.Error())
		}
		return string(raw)
	})
}

func inspectRespond() js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return errorJSON("REQUEST_INVALID", "expected BuildRequest JSON string")
		}
		request, err := api2.DecodeBuildRequestJSON([]byte(args[0].String()))
		if err != nil {
			return errorJSON("REQUEST_INVALID", err.Error())
		}
		raw, err := json.Marshal(sl16.Inspect(request))
		if err != nil {
			return errorJSON("INTERNAL", err.Error())
		}
		return string(raw)
	})
}

func resultJSON(result api2.BuildResult) string {
	raw, err := json.Marshal(result)
	if err != nil {
		return errorJSON("INTERNAL", err.Error())
	}
	return string(raw)
}

func errorJSON(code, message string) string {
	raw, _ := json.Marshal(api2.BuildResult{APIVersion: api2.BuildResultAPIVersion, Success: false, Diagnostics: []api2.Diagnostic{{Severity: "error", Phase: "C_STATIC", Code: code, Message: message}}, DependencyClosure: []api2.Dependency{}, OutputFiles: []api2.OutputFile{}})
	return string(raw)
}

func main() {
	check, build := respond("check"), respond("build")
	verify := verifyRespond()
	inspect := inspectRespond()
	js.Global().Set("skillc2Check", check)
	js.Global().Set("skillc2Build", build)
	js.Global().Set("skillc2Verify", verify)
	js.Global().Set("skillc2Inspect", inspect)
	<-make(chan struct{})
}
