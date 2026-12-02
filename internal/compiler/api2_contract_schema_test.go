package compiler

// AC-013-03 contract-shape guard for the Compiler /2 freeze candidate.
//
// These tests only prove that the published /2 schemas are well-formed Draft
// 2020-12 schemas and that the intended positive/fail-closed shapes are
// expressible. They are not product Build/Verify evidence and they do not
// freeze the contracts: the /2 family stays PENDING_INDEPENDENT_REVIEW until
// SR-013 independent review completes.

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

const api2ContractDir = "../../contracts/2/"

func compileAPI2Schema(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	raw, err := os.ReadFile(api2ContractDir + name)
	if err != nil {
		t.Fatalf("read schema %s: %v", name, err)
	}
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("decode schema %s: %v", name, err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	if err := compiler.AddResource("urn:test:api2:v1", value); err != nil {
		t.Fatalf("register schema %s: %v", name, err)
	}
	schema, err := compiler.Compile("urn:test:api2:v1")
	if err != nil {
		t.Fatalf("compile schema %s: %v", name, err)
	}
	return schema
}

func decodeAPI2Document(t *testing.T, document string) any {
	t.Helper()
	var value any
	decoder := json.NewDecoder(bytes.NewReader([]byte(document)))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("decode document: %v", err)
	}
	return value
}

func TestAPI2ContractsCompileAndEnforceShape(t *testing.T) {
	schemas := map[string]*jsonschema.Schema{
		"build-request":         compileAPI2Schema(t, "build-request.schema.json"),
		"build-result":          compileAPI2Schema(t, "build-result.schema.json"),
		"dependency-inspection": compileAPI2Schema(t, "dependency-inspection.schema.json"),
		"artifact-manifest":     compileAPI2Schema(t, "artifact-manifest.schema.json"),
		"interface-package":     compileAPI2Schema(t, "interface-package.schema.json"),
	}

	const (
		buildRequestAPI   = "connectionagent.io/compiler-build-request/2"
		buildResultAPI    = "connectionagent.io/compiler-build-result/2"
		inspectionAPI     = "connectionagent.io/compiler-dependency-inspection/2"
		artifactAPI       = "connectionagent.io/compiler-artifact/2"
		interfacePkgAPI   = "connectionagent.io/interface-package/2"
		languageTargetV16 = "connectionagent.io/v1.6.0"
	)

	buildRequestMinimal := `{
		"apiVersion": "` + buildRequestAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"files": [{"path": "skills/demo/SKILL.md", "bytes": "e30="}],
		"resolvedDependencies": []
	}`

	buildRequestWithOwnerDependency := `{
		"apiVersion": "` + buildRequestAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"files": [{"path": "skills/demo/assurance/contract.yaml", "bytes": "e30="}],
		"resolvedDependencies": [{
			"dependencyId": "mas",
			"kind": "interface-package",
			"stablePackageId": "urn:openamsm:mas:tool-contracts",
			"version": "1.6.0",
			"publisher": {"id": "urn:openamsm:mas:tool-contracts", "kind": "owner"},
			"languageTarget": "` + languageTargetV16 + `",
			"interfacePackagePath": "manifest.json",
			"files": [{"path": "manifest.json", "bytes": "e30="}]
		}]
	}`

	buildRequestWrongLanguage := `{
		"apiVersion": "` + buildRequestAPI + `",
		"languageTarget": "connectionagent.io/v1alpha5",
		"files": [{"path": "skills/demo/SKILL.md", "bytes": "e30="}],
		"resolvedDependencies": []
	}`

	buildRequestUnknownDependencyKind := `{
		"apiVersion": "` + buildRequestAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"files": [{"path": "skills/demo/SKILL.md", "bytes": "e30="}],
		"resolvedDependencies": [{
			"dependencyId": "oas",
			"kind": "source-bundle",
			"stablePackageId": "urn:example:oas",
			"version": "1.0.0",
			"publisher": {"id": "urn:example:oas", "kind": "3gpp-common"},
			"languageTarget": "` + languageTargetV16 + `",
			"interfacePackagePath": "manifest.json",
			"files": [{"path": "manifest.json", "bytes": "e30="}]
		}]
	}`

	buildRequestUnknownField := `{
		"apiVersion": "` + buildRequestAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"files": [{"path": "skills/demo/SKILL.md", "bytes": "e30="}],
		"resolvedDependencies": [],
		"digest": "sha256:0000000000000000000000000000000000000000000000000000000000000000"
	}`

	buildResultSuccess := `{
		"apiVersion": "` + buildResultAPI + `",
		"success": true,
		"diagnostics": [],
		"dependencyClosure": [],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	buildResultFailureWithClosure := `{
		"apiVersion": "` + buildResultAPI + `",
		"success": false,
		"diagnostics": [{
			"severity": "error",
			"phase": "C_STATIC",
			"code": "CEL_INVALID",
			"path": "skills/demo/assurance/contract.yaml",
			"message": "unsafe input access"
		}],
		"dependencyClosure": [{
			"dependencyId": "mas",
			"stablePackageId": "urn:example:mas",
			"version": "1.6.0",
			"publisher": {"id": "urn:example:publisher", "kind": "owner"},
			"callableExports": [],
			"schemaExports": []
		}],
		"outputFiles": []
	}`

	buildResultFailureWithOutput := `{
		"apiVersion": "` + buildResultAPI + `",
		"success": false,
		"diagnostics": [{
			"severity": "error",
			"phase": "C_STATIC",
			"code": "CEL_INVALID",
			"path": "skills/demo/assurance/contract.yaml",
			"message": "unsafe input access"
		}],
		"dependencyClosure": [],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	inspectionSchemaOnly := `{
		"apiVersion": "` + inspectionAPI + `",
		"diagnostics": [],
		"dependencies": [{
			"dependencyId": "host-context",
			"stablePackageId": "urn:connectionagent:ca:host-context",
			"version": "1.6.0",
			"publisher": {"id": "urn:connectionagent:ca:host-context", "kind": "host-context"},
			"role": "schema-only",
			"capabilityExports": [],
			"callableExports": [],
			"schemaExports": ["urn:connectionagent:ca:context:subject:v1"]
		}],
		"capabilities": [],
		"callables": [],
		"schemas": []
	}`

	inspectionSchemaOnlyWithCapability := `{
		"apiVersion": "` + inspectionAPI + `",
		"diagnostics": [],
		"dependencies": [{
			"dependencyId": "host-context",
			"stablePackageId": "urn:connectionagent:ca:host-context",
			"version": "1.6.0",
			"publisher": {"id": "urn:connectionagent:ca:host-context", "kind": "host-context"},
			"role": "schema-only",
			"capabilityExports": ["host-context.read"],
			"callableExports": [],
			"schemaExports": ["urn:connectionagent:ca:context:subject:v1"]
		}],
		"capabilities": [],
		"callables": [],
		"schemas": []
	}`

	interfacePackagePositive := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:openamsm:mas:tool-contracts",
		"version": "1.6.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:openamsm:mas:tool-contracts", "kind": "owner"},
		"dependencies": [],
		"exports": [
			{"kind": "capability", "id": "mas.sc.context.create", "owner": "openamsm.smf.mas", "callables": ["SC.CREATE_SM_CONTEXT"]},
			{
				"kind": "callable",
				"id": "SC.CREATE_SM_CONTEXT",
				"owner": "openamsm.smf.mas",
				"callableKind": "operation",
				"effect": "MUTATION",
				"inputSchemaRef": "urn:openamsm:mas:schema:create-input",
				"outputSchemaRef": "urn:openamsm:mas:schema:create-output"
			},
			{"kind": "schema", "id": "urn:openamsm:mas:schema:create-input", "owner": "openamsm.smf.mas", "dialect": "g4", "path": "schemas/sc-create_sm_context.input.schema.json"}
		],
		"files": [{"path": "schemas/sc-create_sm_context.input.schema.json"}]
	}`

	interfacePackagePointerEmpty := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:example:pkg",
		"version": "1.0.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:example:owner", "kind": "owner"},
		"dependencies": [],
		"exports": [
			{"kind": "schema", "id": "urn:example:schema", "owner": "urn:example:owner", "dialect": "openapi-3.0", "path": "schemas/root.yaml", "pointer": ""}
		],
		"files": [{"path": "schemas/root.yaml"}]
	}`

	interfacePackagePointerMalformedEscape := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:example:pkg",
		"version": "1.0.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:example:owner", "kind": "owner"},
		"dependencies": [],
		"exports": [
			{"kind": "schema", "id": "urn:example:schema", "owner": "urn:example:owner", "dialect": "openapi-3.0", "path": "schemas/root.yaml", "pointer": "#/a~2"}
		],
		"files": [{"path": "schemas/root.yaml"}]
	}`

	interfacePackageTwoCallables := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:openamsm:mas:tool-contracts",
		"version": "1.6.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:openamsm:mas:tool-contracts", "kind": "owner"},
		"dependencies": [],
		"exports": [
			{"kind": "capability", "id": "mas.sc.context.create", "owner": "openamsm.smf.mas", "callables": ["A", "B"]}
		],
		"files": [{"path": "manifest.json"}]
	}`

	interfacePackageSchemaOnly := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:connectionagent:ca:host-context",
		"version": "2.0.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:connectionagent:owner:ca-context", "kind": "host-context"},
		"dependencies": [],
		"exports": [
			{"kind": "schema", "id": "urn:connectionagent:ca:context:subject:v1", "owner": "urn:connectionagent:owner:ca-context", "dialect": "g4", "path": "subject.schema.json"}
		],
		"files": [{"path": "subject.schema.json"}]
	}`

	interfacePackageEmptyExports := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:connectionagent:ca:host-context",
		"version": "2.0.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:connectionagent:owner:ca-context", "kind": "host-context"},
		"dependencies": [],
		"exports": [],
		"files": [{"path": "manifest.json"}]
	}`

	interfacePackageEvidenceOnly := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:connectionagent:ca:host-context",
		"version": "2.0.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:connectionagent:owner:ca-context", "kind": "host-context"},
		"dependencies": [],
		"exports": [
			{"kind": "evidenceGuarantee", "id": "urn:ctx:evidence", "owner": "urn:connectionagent:owner:ca-context", "path": "evidence.json"}
		],
		"files": [{"path": "evidence.json"}]
	}`

	interfacePackageSchemaAndEvidence := `{
		"apiVersion": "` + interfacePkgAPI + `",
		"packageId": "urn:connectionagent:ca:host-context",
		"version": "2.0.0",
		"languageTarget": "` + languageTargetV16 + `",
		"publisher": {"id": "urn:connectionagent:owner:ca-context", "kind": "host-context"},
		"dependencies": [],
		"exports": [
			{"kind": "schema", "id": "urn:connectionagent:ca:context:subject:v1", "owner": "urn:connectionagent:owner:ca-context", "dialect": "g4", "path": "subject.schema.json"},
			{"kind": "evidenceGuarantee", "id": "urn:ctx:evidence", "owner": "urn:connectionagent:owner:ca-context", "path": "evidence.json"}
		],
		"files": [{"path": "subject.schema.json"}, {"path": "evidence.json"}]
	}`

	inspectionSchemaOnlyWithoutSchema := `{
		"apiVersion": "` + inspectionAPI + `",
		"diagnostics": [],
		"dependencies": [{
			"dependencyId": "host-context",
			"stablePackageId": "urn:connectionagent:ca:host-context",
			"version": "1.6.0",
			"publisher": {"id": "urn:connectionagent:ca:host-context", "kind": "host-context"},
			"role": "schema-only",
			"capabilityExports": [],
			"callableExports": [],
			"schemaExports": []
		}],
		"capabilities": [],
		"callables": [],
		"schemas": []
	}`

	artifactManifestContextBindings := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [{
			"dependencyId": "host-context",
			"stablePackageId": "urn:connectionagent:ca:host-context",
			"version": "2.0.0",
			"publisher": {"id": "urn:connectionagent:owner:ca-context", "kind": "host-context"},
			"callableExports": [],
			"schemaExports": [{"id": "urn:connectionagent:ca:context:subject:v1", "dialect": "g4"}]
		}],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"contextBindings": [{
				"name": "subject",
				"dependencyId": "host-context",
				"stablePackageId": "urn:connectionagent:ca:host-context",
				"schemaId": "urn:connectionagent:ca:context:subject:v1",
				"dialect": "g4",
				"schemaPath": "subject.schema.json"
			}]
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestG4 := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure", "ca-sl-1.6.0.cel"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": [
				"skills/demo/compiled/procedure.json",
				"skills/demo/compiled/when.checked.pb",
				"skills/demo/compiled/when.types.pb"
			],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "g4",
				"rootLocation": {"artifactPath": "skills/demo/compiled/request-schema/g4/root.json"},
				"resources": [{"dialect": "g4", "artifactPath": "skills/demo/compiled/request-schema/g4/root.json"}]
			},
			"when": {
				"checkedExprPath": "skills/demo/compiled/when.checked.pb",
				"descriptorSetPath": "skills/demo/compiled/when.types.pb",
				"sourcePath": "skills/demo/assurance/contract.yaml",
				"sourceRange": {"startLine": 4, "startColumn": 1, "endLine": 4, "endColumn": 64}
			}
		}],
		"outputFiles": [
			{"path": "skills/demo/compiled/procedure.json", "role": "procedure"},
			{"path": "skills/demo/compiled/when.checked.pb", "role": "when-checked-expr"},
			{"path": "skills/demo/compiled/when.types.pb", "role": "when-descriptor-set"}
		]
	}`

	artifactManifestDialectMismatch := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {"artifactPath": "skills/demo/compiled/request-schema/g4/root.json"},
				"resources": []
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestWrongWhenSource := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"when": {
				"checkedExprPath": "skills/demo/compiled/when.checked.pb",
				"descriptorSetPath": "skills/demo/compiled/when.types.pb",
				"sourcePath": "skills/demo/SKILL.md",
				"sourceRange": {"startLine": 1, "startColumn": 1, "endLine": 1, "endColumn": 1}
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestScriptsAndEvidence := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure", "ca-sl-1.6.0.script-registry"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [{
			"dependencyId": "mas",
			"stablePackageId": "urn:example:mas",
			"version": "1.6.0",
			"publisher": {"id": "urn:example:publisher", "kind": "owner"},
			"callableExports": [],
			"schemaExports": [],
			"evidenceGuaranteeExports": [{"id": "guarantee.qos", "owner": "urn:example:publisher", "sourcePath": "evidence.json"}]
		}],
		"skills": [{
			"name": "demo",
			"sourceFiles": [
				"skills/demo/scripts/normalize.py",
				"skills/demo/schemas/normalize-input.schema.yaml",
				"skills/demo/schemas/normalize-output.schema.yaml"
			],
			"compiledFiles": [
				"skills/demo/compiled/procedure.json",
				"skills/demo/compiled/scripts/normalize.py",
				"skills/demo/compiled/scripts/schemas/1.json",
				"skills/demo/compiled/scripts/schemas/2.json"
			],
			"capabilityBindings": [],
			"scripts": [{
				"scriptId": "normalize",
				"purpose": "transform",
				"entrypoint": "run",
				"sourcePath": "scripts/normalize.py",
				"artifactPath": "skills/demo/compiled/scripts/normalize.py",
				"inputSchema": {
					"sourcePath": "schemas/normalize-input.schema.yaml",
					"artifactPath": "skills/demo/compiled/scripts/schemas/1.json",
					"resources": []
				},
				"outputSchema": {
					"sourcePath": "schemas/normalize-output.schema.yaml",
					"artifactPath": "skills/demo/compiled/scripts/schemas/2.json",
					"resources": []
				}
			}],
			"evidenceGuarantees": [{
				"predicateId": "ok",
				"parameter": "label",
				"guarantee": "mas::guarantee.qos",
				"dependencyId": "mas",
				"stablePackageId": "urn:example:mas",
				"exportId": "guarantee.qos",
				"owner": "urn:example:publisher",
				"sourcePath": "evidence.json"
			}]
		}],
		"outputFiles": [
			{"path": "skills/demo/compiled/procedure.json", "role": "procedure"},
			{"path": "skills/demo/compiled/scripts/normalize.py", "role": "script-source"},
			{"path": "skills/demo/compiled/scripts/schemas/1.json", "role": "script-schema"},
			{"path": "skills/demo/compiled/scripts/schemas/2.json", "role": "script-schema"}
		]
	}`

	artifactManifestOAS3RequestSchema := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure", "ca-sl-1.6.0.oas3-request-schema-link"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [{
			"dependencyId": "tgpp-common",
			"stablePackageId": "urn:example:3gpp:common",
			"version": "1.0.0",
			"publisher": {"id": "urn:example:publisher:3gpp", "kind": "3gpp-common"},
			"callableExports": [],
			"schemaExports": [{"id": "urn:example:3gpp:SmContextCreateData", "dialect": "openapi-3.0"}]
		}],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml", "skills/demo/schemas/req.schema.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/SmContextCreateData"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/SmContextCreateData"
				}, {
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Ue"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3WithArtifactPath := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/SmContextCreateData"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"artifactPath": "skills/demo/compiled/request-schema/g4/root.json",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Ue"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3ResourcesEmpty := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/SmContextCreateData"
				},
				"resources": []
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3ResourcesG4 := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/SmContextCreateData"
				},
				"resources": [{
					"dialect": "g4",
					"artifactPath": "skills/demo/compiled/request-schema/g4/root.json"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestG4ResourcesOAS3 := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "g4",
				"rootLocation": {"artifactPath": "skills/demo/compiled/request-schema/g4/root.json"},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Ue"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3DeepPointer := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/SmContextCreateData/properties/supi"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/SmContextCreateData/properties/supi"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3PathPointer := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/paths/~1sm-contexts"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/paths/~1sm-contexts"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3EmptyComponentPointer := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3EmptyDeepTokenPointer := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Foo/"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Foo/"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestContextPointerEmpty := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "g4",
				"rootLocation": {"artifactPath": "skills/demo/compiled/request-schema/g4/root.json"},
				"resources": []
			},
			"contextBindings": [{"name": "subject", "dependencyId": "host-context", "stablePackageId": "urn:connectionagent:ca:host-context", "schemaId": "urn:connectionagent:ca:context:subject:v1", "dialect": "g4", "schemaPath": "subject.schema.json", "pointer": ""}]
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestContextPointerRelative := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "g4",
				"rootLocation": {"artifactPath": "skills/demo/compiled/request-schema/g4/root.json"},
				"resources": []
			},
			"contextBindings": [{"name": "subject", "dependencyId": "host-context", "stablePackageId": "urn:connectionagent:ca:host-context", "schemaId": "urn:connectionagent:ca:context:subject:v1", "dialect": "g4", "schemaPath": "subject.schema.json", "pointer": "components/schemas/Subject"}]
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3EscapedPointer := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Foo~01"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Foo~01"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	artifactManifestOAS3MalformedEscapePointer := `{
		"apiVersion": "` + artifactAPI + `",
		"languageTarget": "` + languageTargetV16 + `",
		"validationScope": {
			"status": "STATIC_LANGUAGE_VALIDATION",
			"validatedPasses": ["ca-sl-1.6.0.author-structure"],
			"notValidated": ["runtime-selection"]
		},
		"generator": {"name": "ca-skill-compiler", "version": "3.0.0"},
		"dependencyClosure": [],
		"skills": [{
			"name": "demo",
			"sourceFiles": ["skills/demo/assurance/contract.yaml"],
			"compiledFiles": ["skills/demo/compiled/procedure.json"],
			"capabilityBindings": [],
			"requestSchema": {
				"sourceRef": "schemas/req.schema.yaml",
				"rootDialect": "openapi-3.0",
				"rootLocation": {
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Foo~2"
				},
				"resources": [{
					"dialect": "openapi-3.0",
					"dependencyId": "tgpp-common",
					"sourceFile": "TS29502.json",
					"pointer": "#/components/schemas/Foo~2"
				}]
			}
		}],
		"outputFiles": [{"path": "skills/demo/compiled/procedure.json", "role": "procedure"}]
	}`

	cases := []struct {
		name       string
		schema     string
		document   string
		wantAccept bool
	}{
		{"build request minimal", "build-request", buildRequestMinimal, true},
		{"build request owner dependency", "build-request", buildRequestWithOwnerDependency, true},
		{"build request legacy language target", "build-request", buildRequestWrongLanguage, false},
		{"build request source-bundle rejected until SR-031", "build-request", buildRequestUnknownDependencyKind, false},
		{"build request digest field rejected", "build-request", buildRequestUnknownField, false},
		{"build result success", "build-result", buildResultSuccess, true},
		{"build result failure carries no output", "build-result", buildResultFailureWithOutput, false},
		{"build result failure carries no dependency closure", "build-result", buildResultFailureWithClosure, false},
		{"inspection schema-only closure", "dependency-inspection", inspectionSchemaOnly, true},
		{"inspection schema-only cannot carry capability", "dependency-inspection", inspectionSchemaOnlyWithCapability, false},
		{"inspection schema-only requires a Schema export", "dependency-inspection", inspectionSchemaOnlyWithoutSchema, false},
		{"interface package positive", "interface-package", interfacePackagePositive, true},
		{"interface package capability cardinality", "interface-package", interfacePackageTwoCallables, false},
		{"interface package schema-only", "interface-package", interfacePackageSchemaOnly, true},
		{"interface package explicit empty export pointer", "interface-package", interfacePackagePointerEmpty, true},
		{"interface package malformed export pointer escape", "interface-package", interfacePackagePointerMalformedEscape, false},
		{"interface package empty exports", "interface-package", interfacePackageEmptyExports, false},
		{"interface package evidence-only", "interface-package", interfacePackageEvidenceOnly, false},
		{"interface package schema plus evidence", "interface-package", interfacePackageSchemaAndEvidence, false},
		{"artifact manifest local g4 and when", "artifact-manifest", artifactManifestG4, true},
		{"artifact manifest context bindings", "artifact-manifest", artifactManifestContextBindings, true},
		{"artifact manifest scripts and evidence guarantees", "artifact-manifest", artifactManifestScriptsAndEvidence, true},
		{"artifact manifest dialect/location mismatch", "artifact-manifest", artifactManifestDialectMismatch, false},
		{"artifact manifest external OAS3 request schema", "artifact-manifest", artifactManifestOAS3RequestSchema, true},
		{"artifact manifest external OAS3 resources may not be empty", "artifact-manifest", artifactManifestOAS3ResourcesEmpty, false},
		{"artifact manifest OAS3 root rejects G.4 resource", "artifact-manifest", artifactManifestOAS3ResourcesG4, false},
		{"artifact manifest G.4 root rejects OAS3 resource", "artifact-manifest", artifactManifestG4ResourcesOAS3, false},
		{"artifact manifest external OAS3 resource with artifact path", "artifact-manifest", artifactManifestOAS3WithArtifactPath, false},
		{"artifact manifest when source location", "artifact-manifest", artifactManifestWrongWhenSource, false},
		{"artifact manifest OAS3 deep schema pointer", "artifact-manifest", artifactManifestOAS3DeepPointer, true},
		{"artifact manifest OAS3 path pointer rejected", "artifact-manifest", artifactManifestOAS3PathPointer, false},
		{"artifact manifest OAS3 empty component pointer rejected", "artifact-manifest", artifactManifestOAS3EmptyComponentPointer, false},
		{"artifact manifest OAS3 empty deep token pointer rejected", "artifact-manifest", artifactManifestOAS3EmptyDeepTokenPointer, false},
		{"artifact manifest OAS3 escaped pointer accepted", "artifact-manifest", artifactManifestOAS3EscapedPointer, true},
		{"artifact manifest OAS3 malformed escape pointer rejected", "artifact-manifest", artifactManifestOAS3MalformedEscapePointer, false},
		{"artifact manifest context pointer explicit empty accepted", "artifact-manifest", artifactManifestContextPointerEmpty, true},
		{"artifact manifest context pointer relative rejected", "artifact-manifest", artifactManifestContextPointerRelative, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := schemas[tc.schema].Validate(decodeAPI2Document(t, tc.document))
			if tc.wantAccept && err != nil {
				t.Fatalf("expected schema accept, got: %v", err)
			}
			if !tc.wantAccept && err == nil {
				t.Fatal("expected schema rejection, got accept")
			}
		})
	}
}
