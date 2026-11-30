package sl16

// Deterministic local reference resolution.
//
// G.4, the CEL input type builder and the Context resolver all resolve local
// references through this single implementation. A reference is a POSIX
// URI-reference: it must not carry a scheme, authority, query or fragment, it
// must not be absolute, and path.Clean must keep the target inside the declared
// root (Skill package for requestSchema, dependency snapshot for Context). This
// is what makes `../common.schema.yaml` resolve to the parent directory rather
// than to a same-named decoy in the referring directory.

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// referenceCandidates returns the ordered unique candidate paths for one local
// URI-reference. Package-root-relative paths (for example
// `schemas/common.schema.yaml`) are tried first for compatibility with the
// published CA-SL profile; genuinely relative paths then resolve against the
// referring file's directory. Every candidate must stay inside rootPrefix.
func referenceCandidates(fromPath, rootPrefix, reference string) ([]string, error) {
	if reference == "" {
		return nil, fmt.Errorf("local reference is empty")
	}
	if strings.Contains(reference, "\\") {
		return nil, fmt.Errorf("local reference must use POSIX separators: %s", reference)
	}
	parsed, err := url.Parse(reference)
	if err != nil {
		return nil, fmt.Errorf("local reference is not a valid URI-reference: %s", reference)
	}
	if parsed.Scheme != "" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("local reference must be a relative path without scheme, authority, query or fragment: %s", reference)
	}
	refPath := parsed.Path
	if refPath == "" {
		return nil, fmt.Errorf("local reference has no path: %s", reference)
	}
	if path.IsAbs(refPath) || strings.HasPrefix(refPath, "/") {
		return nil, fmt.Errorf("local reference must not be absolute: %s", reference)
	}

	candidates := []string{}
	seen := map[string]bool{}
	add := func(candidate string) error {
		if !withinRoot(candidate, rootPrefix) {
			return fmt.Errorf("local reference escapes its package root: %s", reference)
		}
		if !seen[candidate] {
			seen[candidate] = true
			candidates = append(candidates, candidate)
		}
		return nil
	}
	if rootPrefix != "" && !strings.HasPrefix(refPath, ".") {
		if err := add(path.Clean(path.Join(rootPrefix, refPath))); err != nil {
			return nil, err
		}
	}
	relative := path.Clean(path.Join(path.Dir(fromPath), refPath))
	if err := add(relative); err != nil {
		return nil, err
	}
	return candidates, nil
}

func withinRoot(target, rootPrefix string) bool {
	if target == "" || target == "." || path.IsAbs(target) {
		return false
	}
	if target == ".." || strings.HasPrefix(target, "../") {
		return false
	}
	if rootPrefix == "" {
		return true
	}
	return target == rootPrefix || strings.HasPrefix(target, rootPrefix+"/")
}
