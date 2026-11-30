package api2

import (
	"strings"
	"testing"
)

func buildRequestDoc(fields ...string) string {
	base := `{"apiVersion":"` + BuildRequestAPIVersion + `","languageTarget":"` + LanguageTarget + `","files":[{"path":"skills/demo/SKILL.md","bytes":"e30="}],"resolvedDependencies":[]`
	for _, field := range fields {
		base += "," + field
	}
	return base + "}"
}

func buildRequestDocWithDependency(dependency string) string {
	return `{"apiVersion":"` + BuildRequestAPIVersion + `","languageTarget":"` + LanguageTarget + `","files":[{"path":"skills/demo/SKILL.md","bytes":"e30="}],"resolvedDependencies":[` + dependency + `]}`
}

func ownerDependencyDoc(interfacePath, kind string) string {
	return `{"dependencyId":"mas","kind":"` + kind + `","stablePackageId":"urn:openamsm:mas:tool-contracts","version":"1.6.0","publisher":{"id":"urn:openamsm:mas:tool-contracts","kind":"owner"},"languageTarget":"` + LanguageTarget + `","interfacePackagePath":"` + interfacePath + `","files":[{"path":"manifest.json","bytes":"e30="}]}`
}

const validInterfacePackage = `{
	"apiVersion": "connectionagent.io/interface-package/2",
	"packageId": "urn:openamsm:mas:tool-contracts",
	"version": "1.6.0",
	"languageTarget": "connectionagent.io/v1.6.0",
	"publisher": {"id": "urn:openamsm:mas:tool-contracts", "kind": "owner"},
	"dependencies": [],
	"exports": [
		{"kind": "capability", "id": "mas.sc.context.create", "owner": "openamsm.smf.mas", "callables": ["SC.CREATE_SM_CONTEXT"]},
		{"kind": "callable", "id": "SC.CREATE_SM_CONTEXT", "owner": "openamsm.smf.mas", "callableKind": "operation", "effect": "MUTATION", "inputSchemaRef": "urn:in", "outputSchemaRef": "urn:out"},
		{"kind": "schema", "id": "urn:in", "owner": "openamsm.smf.mas", "dialect": "g4", "path": "schemas/in.json"},
		{"kind": "schema", "id": "urn:out", "owner": "openamsm.smf.mas", "dialect": "g4", "path": "schemas/out.json"}
	],
	"files": [{"path": "schemas/in.json"}, {"path": "schemas/out.json"}, {"path": "manifest.json"}]
}`

func manifestDoc(requestSchema, when string) string {
	skill := `{"name":"demo","sourceFiles":["skills/demo/SKILL.md"],"compiledFiles":["skills/demo/compiled/procedure.json","skills/demo/compiled/when.checked.pb","skills/demo/compiled/when.types.pb"],"capabilityBindings":[]`
	if requestSchema != "" {
		skill += `,"requestSchema":` + requestSchema
	}
	if when != "" {
		skill += `,"when":` + when
	}
	skill += "}"
	return `{"apiVersion":"` + ArtifactManifestAPIVersion + `","languageTarget":"` + LanguageTarget + `",
	"validationScope":{"status":"STATIC_LANGUAGE_VALIDATION","validatedPasses":["ca-sl-1.6.0.author-structure"],"notValidated":["runtime-selection"]},
	"generator":{"name":"ca-skill-compiler","version":"3.0.0"},
	"dependencyClosure":[],
	"skills":[` + skill + `],
	"outputFiles":[
		{"path":"skills/demo/compiled/procedure.json","role":"procedure"},
		{"path":"skills/demo/compiled/when.checked.pb","role":"when-checked-expr"},
		{"path":"skills/demo/compiled/when.types.pb","role":"when-descriptor-set"}]}`
}

const validWhen = `{"checkedExprPath":"skills/demo/compiled/when.checked.pb","descriptorSetPath":"skills/demo/compiled/when.types.pb","sourcePath":"skills/demo/assurance/contract.yaml","sourceRange":{"startLine":2,"startColumn":1,"endLine":2,"endColumn":40}}`

func TestDecodeAndValidateBuildRequest(t *testing.T) {
	cases := []struct {
		name       string
		document   string
		wantDecode bool
		wantCode   string
	}{
		{"minimal", buildRequestDoc(), true, ""},
		{"owner dependency", buildRequestDocWithDependency(ownerDependencyDoc("manifest.json", "interface-package")), true, ""},
		{"legacy api version", strings.Replace(buildRequestDoc(), BuildRequestAPIVersion, "connectionagent.io/compiler-build-request/v1alpha5", 1), true, "API_VERSION_MISMATCH"},
		{"legacy language", strings.Replace(buildRequestDoc(), LanguageTarget, "connectionagent.io/v1alpha5", 1), true, "LANGUAGE_TARGET_MISMATCH"},
		{"duplicate source path", strings.Replace(buildRequestDoc(), `"files":[{"path":"skills/demo/SKILL.md","bytes":"e30="}]`, `"files":[{"path":"skills/demo/SKILL.md","bytes":"e30="},{"path":"skills/demo/SKILL.md","bytes":"e30="}]`, 1), true, "DUPLICATE_PATH"},
		{"missing interface package path", buildRequestDocWithDependency(ownerDependencyDoc("missing.json", "interface-package")), true, "INTERFACE_PACKAGE_PATH_MISSING"},
		{"source bundle rejected", buildRequestDocWithDependency(ownerDependencyDoc("manifest.json", "source-bundle")), true, "DEPENDENCY_KIND_UNSUPPORTED"},
		{"unknown field", strings.Replace(buildRequestDoc(), `"resolvedDependencies":[]`, `"resolvedDependencies":[],"sha256":"x"`, 1), false, ""},
		{"null files", `{"apiVersion":"` + BuildRequestAPIVersion + `","languageTarget":"` + LanguageTarget + `","files":null,"resolvedDependencies":[]}`, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request, err := DecodeBuildRequestJSON([]byte(tc.document))
			if !tc.wantDecode {
				if err == nil {
					t.Fatal("expected transport decode rejection")
				}
				return
			}
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			diagnostics := ValidateBuildRequest(request)
			if tc.wantCode == "" {
				if len(diagnostics) != 0 {
					t.Fatalf("expected admission, got %+v", diagnostics)
				}
				return
			}
			for _, diagnostic := range diagnostics {
				if diagnostic.Code == tc.wantCode {
					return
				}
			}
			t.Fatalf("expected %s, got %+v", tc.wantCode, diagnostics)
		})
	}
}

func TestBuildResultFailClosed(t *testing.T) {
	valid := `{"apiVersion":"` + BuildResultAPIVersion + `","success":true,"diagnostics":[],"dependencyClosure":[],"outputFiles":[{"path":"skills/demo/compiled/procedure.json","role":"procedure"}]}`
	result, err := DecodeBuildResultJSON([]byte(valid))
	if err != nil {
		t.Fatalf("decode valid result: %v", err)
	}
	if diagnostics := ValidateBuildResult(result); len(diagnostics) != 0 {
		t.Fatalf("valid result rejected: %+v", diagnostics)
	}

	failed := `{"apiVersion":"` + BuildResultAPIVersion + `","success":false,"diagnostics":[{"severity":"error","phase":"C_STATIC","code":"CEL_INVALID","path":"skills/demo/assurance/contract.yaml","message":"x"}],"dependencyClosure":[],"outputFiles":[{"path":"skills/demo/compiled/procedure.json","role":"procedure"}]}`
	result, err = DecodeBuildResultJSON([]byte(failed))
	if err != nil {
		t.Fatalf("decode failed result: %v", err)
	}
	diagnostics := ValidateBuildResult(result)
	found := false
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "PARTIAL_OUTPUT_ON_FAILURE" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected PARTIAL_OUTPUT_ON_FAILURE, got %+v", diagnostics)
	}
}

func TestValidateInterfacePackageOneToOne(t *testing.T) {
	pkg, err := DecodeInterfacePackageJSON([]byte(validInterfacePackage))
	if err != nil {
		t.Fatalf("decode valid package: %v", err)
	}
	if diagnostics := ValidateInterfacePackage(pkg); len(diagnostics) != 0 {
		t.Fatalf("valid package rejected: %+v", diagnostics)
	}

	twoCallables := strings.Replace(validInterfacePackage, `"callables": ["SC.CREATE_SM_CONTEXT"]`, `"callables": ["SC.CREATE_SM_CONTEXT","SC.OTHER"]`, 1)
	pkg, err = DecodeInterfacePackageJSON([]byte(twoCallables))
	if err != nil {
		t.Fatalf("decode two-callable package: %v", err)
	}
	if !hasCode(ValidateInterfacePackage(pkg), "CAPABILITY_CALLABLE_CARDINALITY_INVALID") {
		t.Fatal("expected CAPABILITY_CALLABLE_CARDINALITY_INVALID")
	}

	unresolved := strings.Replace(validInterfacePackage, `"SC.CREATE_SM_CONTEXT"]`, `"SC.UNKNOWN"]`, 1)
	pkg, err = DecodeInterfacePackageJSON([]byte(unresolved))
	if err != nil {
		t.Fatalf("decode unresolved package: %v", err)
	}
	if !hasCode(ValidateInterfacePackage(pkg), "CAPABILITY_UNRESOLVED") {
		t.Fatal("expected CAPABILITY_UNRESOLVED")
	}

	orphan := pkg
	orphan.Exports = append(orphan.Exports, Export{
		Kind: "callable", ID: "SC.ORPHAN", Owner: "openamsm.smf.mas",
		CallableKind: "operation", Effect: "READ",
		InputSchemaRef: "urn:in", OutputSchemaRef: "urn:out",
	})
	if !hasCode(ValidateInterfacePackage(orphan), "CALLABLE_CAPABILITY_CARDINALITY_INVALID") {
		t.Fatal("expected CALLABLE_CAPABILITY_CARDINALITY_INVALID for an orphan Callable")
	}

	missingFile := strings.Replace(validInterfacePackage, `"files": [{"path": "schemas/in.json"}, {"path": "schemas/out.json"}, {"path": "manifest.json"}]`, `"files": [{"path": "schemas/in.json"}, {"path": "manifest.json"}]`, 1)
	pkg, err = DecodeInterfacePackageJSON([]byte(missingFile))
	if err != nil {
		t.Fatalf("decode missing-file package: %v", err)
	}
	if !hasCode(ValidateInterfacePackage(pkg), "EXPORT_SCHEMA_FILE_MISSING") {
		t.Fatal("expected EXPORT_SCHEMA_FILE_MISSING")
	}
}

func TestValidateArtifactManifestClosure(t *testing.T) {
	manifest, err := DecodeArtifactManifestJSON([]byte(manifestDoc("", validWhen)))
	if err != nil {
		t.Fatalf("decode valid manifest: %v", err)
	}
	if diagnostics := ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("valid manifest rejected: %+v", diagnostics)
	}

	g4Schema := `{"sourceRef":"schemas/req.schema.yaml","rootDialect":"g4","rootLocation":{"artifactPath":"skills/demo/compiled/procedure.json"},"resources":[]}`
	manifest, err = DecodeArtifactManifestJSON([]byte(manifestDoc(g4Schema, validWhen)))
	if err != nil {
		t.Fatalf("decode g4 manifest: %v", err)
	}
	if diagnostics := ValidateArtifactManifest(manifest); len(diagnostics) != 0 {
		t.Fatalf("g4 manifest rejected: %+v", diagnostics)
	}

	oasSchemaWithG4Location := `{"sourceRef":"schemas/req.schema.yaml","rootDialect":"openapi-3.0","rootLocation":{"artifactPath":"skills/demo/compiled/procedure.json"},"resources":[]}`
	manifest, err = DecodeArtifactManifestJSON([]byte(manifestDoc(oasSchemaWithG4Location, validWhen)))
	if err != nil {
		t.Fatalf("decode mismatched manifest: %v", err)
	}
	if !hasCode(ValidateArtifactManifest(manifest), "SCHEMA_INVALID") {
		t.Fatal("expected SCHEMA_INVALID for dialect/location mismatch")
	}

	badWhen := strings.Replace(validWhen, "skills/demo/assurance/contract.yaml", "skills/demo/SKILL.md", 1)
	manifest, err = DecodeArtifactManifestJSON([]byte(manifestDoc("", badWhen)))
	if err != nil {
		t.Fatalf("decode bad when manifest: %v", err)
	}
	if !hasCode(ValidateArtifactManifest(manifest), "SOURCE_PATH_INVALID") {
		t.Fatal("expected SOURCE_PATH_INVALID")
	}
}

func TestLegacyV1Alpha5DocumentsAreNotAccepted(t *testing.T) {
	legacy := `{"apiVersion":"connectionagent.io/compiler-build-request/v1alpha5","languageTarget":"connectionagent.io/v1alpha5","files":[],"resolvedDependencies":[]}`
	request, err := DecodeBuildRequestJSON([]byte(legacy))
	if err != nil {
		t.Fatalf("legacy shape decodes as /2 DTO: %v", err)
	}
	if !hasCode(ValidateBuildRequest(request), "API_VERSION_MISMATCH") {
		t.Fatal("legacy v1alpha5 request must fail closed")
	}
	if !hasCode(ValidateBuildRequest(request), "LANGUAGE_TARGET_MISMATCH") {
		t.Fatal("legacy v1alpha5 language must fail closed")
	}
}

func hasCode(diagnostics []Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}

func TestValidateInterfacePackageSchemaOnlyInvariants(t *testing.T) {
	base := func(exports string, files string) InterfacePackage {
		raw := `{"apiVersion":"` + InterfacePackageAPIVersion + `","packageId":"urn:example:host","version":"2.0.0","languageTarget":"` + LanguageTarget + `","publisher":{"id":"urn:example:host","kind":"host-context"},"dependencies":[],"exports":[` + exports + `],"files":[` + files + `]}`
		pkg, err := DecodeInterfacePackageJSON([]byte(raw))
		if err != nil {
			t.Fatalf("decode package: %v", err)
		}
		return pkg
	}
	validSchema := `{"kind":"schema","id":"urn:ctx","owner":"host","dialect":"g4","path":"subject.json"}`
	evidence := `{"kind":"evidenceGuarantee","id":"urn:ev","owner":"host","path":"evidence.json"}`

	if diagnostics := ValidateInterfacePackage(base(validSchema, `{"path":"subject.json"}`)); len(diagnostics) != 0 {
		t.Fatalf("valid schema-only package rejected: %+v", diagnostics)
	}
	if !hasCode(ValidateInterfacePackage(base("", `{"path":"manifest.json"}`)), "EXPORT_INVALID") {
		t.Fatal("empty exports accepted")
	}
	if !hasCode(ValidateInterfacePackage(base(evidence, `{"path":"evidence.json"}`)), "EXPORT_INVALID") {
		t.Fatal("evidence-only package accepted")
	}
	if !hasCode(ValidateInterfacePackage(base(validSchema+","+evidence, `{"path":"subject.json"},{"path":"evidence.json"}`)), "EXPORT_INVALID") {
		t.Fatal("schema plus evidence accepted as schema-only")
	}
	pkg := base(validSchema, `{"path":"subject.json"}`)
	pkg.Files = nil
	if !hasCode(ValidateInterfacePackage(pkg), "REQUIRED_FIELD_MISSING") {
		t.Fatal("empty files accepted")
	}
}

func TestDecodeRequiredArrayFields(t *testing.T) {
	requestMissingFiles := `{"apiVersion":"` + BuildRequestAPIVersion + `","languageTarget":"` + LanguageTarget + `","resolvedDependencies":[]}`
	if _, err := DecodeBuildRequestJSON([]byte(requestMissingFiles)); err == nil {
		t.Fatal("BuildRequest without files decoded")
	}
	requestMissingDependencies := `{"apiVersion":"` + BuildRequestAPIVersion + `","languageTarget":"` + LanguageTarget + `","files":[]}`
	if _, err := DecodeBuildRequestJSON([]byte(requestMissingDependencies)); err == nil {
		t.Fatal("BuildRequest without resolvedDependencies decoded")
	}
	resultMissingClosure := `{"apiVersion":"` + BuildResultAPIVersion + `","success":false,"diagnostics":[],"outputFiles":[]}`
	if _, err := DecodeBuildResultJSON([]byte(resultMissingClosure)); err == nil {
		t.Fatal("BuildResult without dependencyClosure decoded")
	}
	inspectionMissingSchemas := `{"apiVersion":"` + DependencyInspectionAPIVersion + `","diagnostics":[],"dependencies":[],"capabilities":[],"callables":[]}`
	if _, err := DecodeDependencyInspectionJSON([]byte(inspectionMissingSchemas)); err == nil {
		t.Fatal("DependencyInspection without schemas decoded")
	}
}

func TestFailedBuildResultRejectsDependencyClosure(t *testing.T) {
	failed := `{"apiVersion":"` + BuildResultAPIVersion + `","success":false,"diagnostics":[{"severity":"error","phase":"C_STATIC","code":"CEL_INVALID","path":"skills/demo/assurance/contract.yaml","message":"x"}],"dependencyClosure":[{"dependencyId":"mas","stablePackageId":"urn:example:mas","version":"1.6.0","publisher":{"id":"urn:p","kind":"owner"},"callableExports":[],"schemaExports":[]}],"outputFiles":[]}`
	result, err := DecodeBuildResultJSON([]byte(failed))
	if err != nil {
		t.Fatalf("decode failed result: %v", err)
	}
	if !hasCode(ValidateBuildResult(result), "PARTIAL_OUTPUT_ON_FAILURE") {
		t.Fatal("failed result with dependency closure accepted")
	}
}
