package api2

// Frozen `/2` pointer rules for external OpenAPI 3.0 locations.
//
// An OAS3 requestSchema root/resource location is exactly
// dependencyId + sourceFile + pointer. The pointer must select a Schema Object
// under `#/components/schemas/` with a non-empty component name; deeper RFC 6901
// tokens after the component name are allowed
// (`#/components/schemas/Foo/properties/bar`).
//
// The same rule is enforced by the JSON Schema, the Compiler manifest validator,
// the Compiler link pass and the Runtime validator/recovery.

import "regexp"

var oas3SchemaPointerPattern = regexp.MustCompile(`^#/components/schemas/[^/]+(?:/[^/]+)*$`)

// ValidOAS3SchemaPointer reports whether pointer is a frozen OAS3 Schema Object
// JSON Pointer. The empty pointer, path/response/parameter pointers and a
// pointer with an empty component name are not accepted.
func ValidOAS3SchemaPointer(pointer string) bool {
	return oas3SchemaPointerPattern.MatchString(pointer)
}
