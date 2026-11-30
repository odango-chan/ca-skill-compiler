package sl16

// Synthetic TEST_FIXTURE_ONLY inspection fixture; not Provider 2.0.0.

import (
	"encoding/json"
	"testing"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

func TestInspectSeparatesCapabilityAndSchemaOnly(t *testing.T) {
	capabilityExports := capabilityFixture()
	capabilityManifest := testInterfaceManifest(t, "urn:example:mas", capabilityExports, "schemas/in.json", "schemas/out.json")
	schemaOnlyManifest := testInterfaceManifest(t, "urn:example:host", []api2.Export{
		{Kind: "schema", ID: "urn:ctx:subject", Owner: "host", Dialect: "g4", Path: "schemas/subject.json"},
	}, "schemas/subject.json")

	request := api2.BuildRequest{
		APIVersion: api2.BuildRequestAPIVersion, LanguageTarget: api2.LanguageTarget,
		Files: []api2.SourceFile{{Path: "skills/demo/SKILL.md", Bytes: []byte("---\nname: demo\n---\n")}},
		ResolvedDependencies: []api2.ResolvedDependency{
			{
				DependencyID: "mas", Kind: api2.DependencyKindInterfacePackage,
				StablePackageID: "urn:example:mas", Version: "1.6.0",
				Publisher:      api2.Publisher{ID: "urn:example:publisher", Kind: "owner"},
				LanguageTarget: api2.LanguageTarget, InterfacePackagePath: "manifest.json",
				Files: []api2.SnapshotFile{
					{Path: "manifest.json", Bytes: capabilityManifest},
					{Path: "schemas/in.json", Bytes: []byte("{}")},
					{Path: "schemas/out.json", Bytes: []byte("{}")},
				},
			},
			{
				DependencyID: "host", Kind: api2.DependencyKindInterfacePackage,
				StablePackageID: "urn:example:host", Version: "1.6.0",
				Publisher:      api2.Publisher{ID: "urn:example:publisher", Kind: "host-context"},
				LanguageTarget: api2.LanguageTarget, InterfacePackagePath: "manifest.json",
				Files: []api2.SnapshotFile{
					{Path: "manifest.json", Bytes: schemaOnlyManifest},
					{Path: "schemas/subject.json", Bytes: []byte("{}")},
				},
			},
		},
	}
	inspection := Inspect(request)
	if len(inspection.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", inspection.Diagnostics)
	}
	if len(inspection.Dependencies) != 2 {
		t.Fatalf("dependencies = %+v", inspection.Dependencies)
	}
	if inspection.Dependencies[1].DependencyID != "mas" || inspection.Dependencies[1].Role != "capability" {
		t.Fatalf("capability dependency misclassified: %+v", inspection.Dependencies[1])
	}
	if inspection.Dependencies[0].DependencyID != "host" || inspection.Dependencies[0].Role != "schema-only" {
		t.Fatalf("schema-only dependency misclassified: %+v", inspection.Dependencies[0])
	}
	if len(inspection.Capabilities) != 1 || inspection.Capabilities[0].CallableID != "C" {
		t.Fatalf("capabilities = %+v", inspection.Capabilities)
	}
	if len(inspection.Callables) != 1 || inspection.Callables[0].InputSchemaID != "urn:in" || inspection.Callables[0].SourcePath != "schemas/in.json" {
		t.Fatalf("callables = %+v", inspection.Callables)
	}
	if len(inspection.Schemas) != 3 {
		t.Fatalf("schemas = %+v", inspection.Schemas)
	}
	raw, err := json.Marshal(inspection)
	if err != nil {
		t.Fatalf("marshal inspection: %v", err)
	}
	decoded, err := api2.DecodeDependencyInspectionJSON(raw)
	if err != nil {
		t.Fatalf("decode inspection: %v", err)
	}
	if len(decoded.Dependencies) != 2 {
		t.Fatalf("round trip lost dependencies")
	}
}
