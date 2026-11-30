package sl16

// DependencyInspection /2: the read-only projection of the resolved Interface
// Package closure. It separates capability roots from the Schema-only closure
// and never exposes a Callable to the author; it is a Compiler diagnostic
// surface, not a runtime selector.

import (
	"sort"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

// Inspect builds the /2 DependencyInspection for one BuildRequest.
func Inspect(request api2.BuildRequest) api2.DependencyInspection {
	inspection := api2.DependencyInspection{
		APIVersion:   api2.DependencyInspectionAPIVersion,
		Diagnostics:  []api2.Diagnostic{},
		Dependencies: []api2.InspectedDependency{},
		Capabilities: []api2.InspectedCapability{},
		Callables:    []api2.InspectedCallable{},
		Schemas:      []api2.InspectedSchema{},
	}
	if diagnostics := api2.ValidateBuildRequest(request); apiHasError(diagnostics) {
		inspection.Diagnostics = diagnostics
		return inspection
	}
	for _, dependency := range request.ResolvedDependencies {
		files := map[string][]byte{}
		for _, file := range dependency.Files {
			files[file.Path] = file.Bytes
		}
		data, ok := files[dependency.InterfacePackagePath]
		if !ok {
			inspection.Diagnostics = append(inspection.Diagnostics, api2.Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "DEPENDENCY_SNAPSHOT_MISSING",
				Path: dependency.InterfacePackagePath, Message: "interface package manifest is missing from the dependency snapshot",
			})
			continue
		}
		manifest, err := api2.DecodeInterfacePackageJSON(data)
		if err != nil {
			inspection.Diagnostics = append(inspection.Diagnostics, api2.Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SCHEMA_INVALID",
				Path: dependency.InterfacePackagePath, Message: err.Error(),
			})
			continue
		}
		inspection.Diagnostics = append(inspection.Diagnostics, api2.ValidateInterfacePackage(manifest)...)

		schemaPaths := map[string]string{}
		schemaList := []api2.Export{}
		callableList := []api2.Export{}
		capabilityList := []api2.Export{}
		for _, export := range manifest.Exports {
			switch export.Kind {
			case "schema":
				schemaList = append(schemaList, export)
				schemaPaths[export.ID] = export.Path
			case "callable":
				callableList = append(callableList, export)
			case "capability":
				capabilityList = append(capabilityList, export)
			}
		}

		entry := api2.InspectedDependency{
			DependencyID: dependency.DependencyID, StablePackageID: dependency.StablePackageID,
			Version: dependency.Version, Publisher: dependency.Publisher,
			Role: "schema-only", CapabilityExports: []string{}, CallableExports: []string{}, SchemaExports: []string{},
		}
		if len(capabilityList) > 0 {
			entry.Role = "capability"
		}
		for _, export := range capabilityList {
			entry.CapabilityExports = append(entry.CapabilityExports, export.ID)
			for _, callableID := range export.Callables {
				inspection.Capabilities = append(inspection.Capabilities, api2.InspectedCapability{
					DependencyID: dependency.DependencyID, Owner: export.Owner, ID: export.ID, CallableID: callableID,
				})
			}
		}
		for _, export := range callableList {
			entry.CallableExports = append(entry.CallableExports, export.ID)
			sourcePath := schemaPaths[export.InputSchemaRef]
			if sourcePath == "" {
				sourcePath = dependency.InterfacePackagePath
			}
			inspection.Callables = append(inspection.Callables, api2.InspectedCallable{
				DependencyID: dependency.DependencyID, Owner: export.Owner,
				Kind: export.CallableKind, ID: export.ID, Effect: export.Effect,
				InputSchemaID: export.InputSchemaRef, OutputSchemaID: export.OutputSchemaRef,
				SourcePath: sourcePath,
			})
		}
		for _, export := range schemaList {
			entry.SchemaExports = append(entry.SchemaExports, export.ID)
			inspection.Schemas = append(inspection.Schemas, api2.InspectedSchema{
				DependencyID: dependency.DependencyID, Owner: export.Owner, ID: export.ID,
				Dialect: export.Dialect, SourcePath: export.Path, Pointer: export.Pointer,
			})
		}
		sort.Strings(entry.CapabilityExports)
		sort.Strings(entry.CallableExports)
		sort.Strings(entry.SchemaExports)
		inspection.Dependencies = append(inspection.Dependencies, entry)
	}
	sort.SliceStable(inspection.Dependencies, func(i, j int) bool {
		return inspection.Dependencies[i].DependencyID < inspection.Dependencies[j].DependencyID
	})
	sort.SliceStable(inspection.Capabilities, func(i, j int) bool {
		if inspection.Capabilities[i].DependencyID != inspection.Capabilities[j].DependencyID {
			return inspection.Capabilities[i].DependencyID < inspection.Capabilities[j].DependencyID
		}
		return inspection.Capabilities[i].ID < inspection.Capabilities[j].ID
	})
	sort.SliceStable(inspection.Callables, func(i, j int) bool {
		if inspection.Callables[i].DependencyID != inspection.Callables[j].DependencyID {
			return inspection.Callables[i].DependencyID < inspection.Callables[j].DependencyID
		}
		return inspection.Callables[i].ID < inspection.Callables[j].ID
	})
	sort.SliceStable(inspection.Schemas, func(i, j int) bool {
		if inspection.Schemas[i].DependencyID != inspection.Schemas[j].DependencyID {
			return inspection.Schemas[i].DependencyID < inspection.Schemas[j].DependencyID
		}
		return inspection.Schemas[i].ID < inspection.Schemas[j].ID
	})
	return inspection
}
