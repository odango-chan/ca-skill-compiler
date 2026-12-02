package api2

// Gate A R2 P1-01: presence-aware rejection of OAS3 schemaId must not be
// bypassable through JSON key case variants or duplicate case-insensitive keys.
//
// Go `encoding/json` matches struct fields case-insensitively, so `"SchemaID"`
// still decodes into `Location.SchemaID`. This scanner therefore parses the raw
// document into a generic tree with case-insensitive duplicate detection and
// traverses every relevant key (`requestSchema`, `rootDialect`, `rootLocation`,
// `resources`, `when`, `resolvedRequestSchemaLocation`, `schemaId`) using
// case-insensitive lookup.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// decodeJSONTreeWithUniqueKeys parses one JSON document into a generic tree.
// Keys inside one object are compared with strings.EqualFold (matching Go's
// struct field matching); a duplicate under that folding fails closed.
func decodeJSONTreeWithUniqueKeys(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeJSONTreeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("JSON document contains more than one value")
		}
		return nil, err
	}
	return value, nil
}

func decodeJSONTreeValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delimiter, isDelimiter := token.(json.Delim)
	if !isDelimiter {
		return token, nil
	}
	switch delimiter {
	case '{':
		object := map[string]any{}
		// Duplicate detection must use exactly the same Unicode Simple Case
		// Folding semantics as strings.EqualFold (which Go's JSON field matching
		// also uses). strings.ToLower is NOT equivalent: e.g. U+017F 'ſ' folds to
		// 's' under EqualFold but ToLower leaves it unchanged, which would let
		// `requeſtSchema` bypass a folded-map duplicate check.
		seenKeys := []string{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyToken.(string)
			if !ok {
				return nil, fmt.Errorf("JSON object key is not a string")
			}
			for _, previous := range seenKeys {
				if strings.EqualFold(previous, key) {
					return nil, fmt.Errorf("JSON object has duplicate case-insensitive keys %q and %q", previous, key)
				}
			}
			seenKeys = append(seenKeys, key)
			value, err := decodeJSONTreeValue(decoder)
			if err != nil {
				return nil, err
			}
			object[key] = value
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return object, nil
	case '[':
		array := []any{}
		for decoder.More() {
			value, err := decodeJSONTreeValue(decoder)
			if err != nil {
				return nil, err
			}
			array = append(array, value)
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return array, nil
	default:
		return nil, fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
}

// objectValueEqualFold returns the value stored under name, matching keys with
// strings.EqualFold. The caller has already proven the object has no
// case-insensitive duplicate keys.
func objectValueEqualFold(object map[string]any, name string) (any, bool) {
	for key, value := range object {
		if strings.EqualFold(key, name) {
			return value, true
		}
	}
	return nil, false
}

func looksLikeOAS3Location(object map[string]any) bool {
	_, hasDependency := objectValueEqualFold(object, "dependencyId")
	_, hasSourceFile := objectValueEqualFold(object, "sourceFile")
	_, hasPointer := objectValueEqualFold(object, "pointer")
	return hasDependency && hasSourceFile && hasPointer
}

// rejectOAS3SchemaIDPresence fails closed when an OAS3 location/resource object
// carries a schemaId key under any capitalization (including empty values), and
// when case-insensitive duplicate JSON keys could make the decoder see a
// different object than the scanner.
func rejectOAS3SchemaIDPresence(data []byte) error {
	tree, err := decodeJSONTreeWithUniqueKeys(data)
	if err != nil {
		return fmt.Errorf("manifest JSON tree: %w", err)
	}
	root, ok := tree.(map[string]any)
	if !ok {
		return fmt.Errorf("manifest JSON root must be an object")
	}
	rawSkills, ok := objectValueEqualFold(root, "skills")
	if !ok {
		return nil
	}
	skills, ok := rawSkills.([]any)
	if !ok {
		return nil
	}
	for skillIndex, rawSkill := range skills {
		skill, ok := rawSkill.(map[string]any)
		if !ok {
			continue
		}
		rawRequestSchema, hasRequestSchema := objectValueEqualFold(skill, "requestSchema")
		if !hasRequestSchema {
			continue
		}
		requestSchema, ok := rawRequestSchema.(map[string]any)
		if !ok {
			continue
		}
		rawDialect, _ := objectValueEqualFold(requestSchema, "rootDialect")
		dialect, _ := rawDialect.(string)
		oas3 := strings.EqualFold(dialect, "openapi-3.0")

		if rawRoot, ok := objectValueEqualFold(requestSchema, "rootLocation"); ok {
			if location, ok := rawRoot.(map[string]any); ok {
				if _, hasSchemaID := objectValueEqualFold(location, "schemaId"); hasSchemaID && (oas3 || looksLikeOAS3Location(location)) {
					return fmt.Errorf("skills[%d].requestSchema.rootLocation: schemaId is forbidden for an OAS3 location", skillIndex)
				}
			}
		}
		if rawResources, ok := objectValueEqualFold(requestSchema, "resources"); ok {
			if resources, ok := rawResources.([]any); ok {
				for resourceIndex, rawResource := range resources {
					resource, ok := rawResource.(map[string]any)
					if !ok {
						continue
					}
					if _, hasSchemaID := objectValueEqualFold(resource, "schemaId"); hasSchemaID && (oas3 || looksLikeOAS3Location(resource)) {
						return fmt.Errorf("skills[%d].requestSchema.resources[%d]: schemaId is forbidden for an OAS3 resource", skillIndex, resourceIndex)
					}
				}
			}
		}
		if oas3 {
			if rawWhen, ok := objectValueEqualFold(skill, "when"); ok {
				if when, ok := rawWhen.(map[string]any); ok {
					if rawResolved, ok := objectValueEqualFold(when, "resolvedRequestSchemaLocation"); ok {
						if resolved, ok := rawResolved.(map[string]any); ok {
							if _, hasSchemaID := objectValueEqualFold(resolved, "schemaId"); hasSchemaID {
								return fmt.Errorf("skills[%d].when.resolvedRequestSchemaLocation: schemaId is forbidden for an OAS3 location", skillIndex)
							}
						}
					}
				}
			}
		}
	}
	return nil
}
