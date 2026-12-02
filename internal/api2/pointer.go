package api2

// Frozen `/2` pointer rules for external OpenAPI 3.0 locations.
//
// An OAS3 requestSchema root/resource location is exactly
// dependencyId + sourceFile + pointer. The pointer must select a Schema Object
// under `#/components/schemas/` with a non-empty component name. Deeper RFC 6901
// tokens after the component name are allowed
// (`#/components/schemas/Foo/properties/bar`), but every token must be non-empty:
// `/2` deliberately uses a restricted RFC 6901 subset and rejects RFC 6901 empty
// property-name tokens (for example a trailing `/` or `//`). The same grammar is
// implemented by the Runtime consumer.
//
// Every pointer token must follow RFC 6901 escapes: `~0` is a literal `~`, `~1`
// is a literal `/`, and `~` followed by anything else is invalid. `Foo~01`
// therefore decodes to the literal token `Foo~1` (not `Foo/`).
//
// The same rule is enforced by the JSON Schema, the Compiler manifest validator,
// the Compiler link pass and the Runtime validator/recovery.
//
// The patterns require `+` per token, so `#/components/schemas/` (empty
// component), `#/components/schemas/Foo/` (trailing empty token),
// `#/components/schemas/Foo//properties/bar` (interior empty token) and
// `#/components/schemas/Foo/properties/` (trailing empty token) all fail.

import "regexp"

// token chars: anything except `/` and `~`, or the exact escapes ~0 / ~1.
var oas3SchemaPointerPattern = regexp.MustCompile(`^#/components/schemas/(?:[^/~]|~(?:0|1))+(?:/(?:[^/~]|~(?:0|1))+)*$`)

// ValidOAS3SchemaPointer reports whether pointer is a frozen OAS3 Schema Object
// JSON Pointer. The empty pointer, path/response/parameter pointers, empty
// component names and malformed `~` escapes are not accepted.
func ValidOAS3SchemaPointer(pointer string) bool {
	return oas3SchemaPointerPattern.MatchString(pointer)
}
