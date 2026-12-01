package sl16

// CA-SL 1.6.0 §8.1 / §11 Predicate Evidence guarantee ownership link.
//
// A Predicate may require Evidence guarantees in `evidence.requires`. The
// authored reference must resolve to exactly one Evidence guarantee export
// (`kind=evidenceGuarantee`) of a dependency declared by the Skill, so the
// guarantee is owned by a formal Owner / Package contract rather than by the
// Skill source or a Script.
//
// The accepted reference forms are the exact exported guarantee ID and the
// qualified forms `<alias>::<exportId>` (the CA-SL QualifiedSchemaId form) and
// `<alias>.<exportId>` (the §8.1 example form). Resolution is fail-closed:
// zero or multiple matches reject the Build, and the raw author string is kept
// only as source evidence, never re-interpreted at runtime.
//
// The evidence descriptor file content (Authority/Scope/Correlation/Freshness)
// is owned by the Publisher; this pass proves link identity, owner attribution
// and snapshot file presence, not the descriptor's business semantics.

import (
	"sort"
	"strings"

	"github.com/odango-chan/ca-skill-compiler/internal/api2"
)

// EvidenceGuaranteeBinding is one checked Predicate guarantee link.
type EvidenceGuaranteeBinding struct {
	PredicateID     string
	Parameter       string
	Guarantee       string
	DependencyID    string
	StablePackageID string
	ExportID        string
	Owner           string
	SourcePath      string
}

type evidenceCandidate struct {
	alias  string
	export api2.Export
}

func linkPredicateEvidence(skill *CheckedSkill, resolved []resolvedSnapshot) ([]EvidenceGuaranteeBinding, []Diagnostic) {
	diagnostics := []Diagnostic{}
	bindings := []EvidenceGuaranteeBinding{}
	if skill == nil || skill.Predicates == nil {
		return bindings, diagnostics
	}
	byAlias := map[string]resolvedSnapshot{}
	for _, candidate := range resolved {
		byAlias[candidate.snapshot.Alias] = candidate
	}
	// Deterministic traversal: PredicateSet order is author order, which is the
	// stable source order for evidence selectors.
	for _, definition := range skill.Predicates.Definitions {
		for _, requirement := range definition.EvidenceRequirements {
			candidates, problem := resolveEvidenceGuarantee(requirement.Guarantee, resolved)
			if problem != "" {
				diagnostics = append(diagnostics, diag("EVIDENCE_GUARANTEE_LINK_INVALID", skill.Predicates.Path, requirement.Ref.Node, problem))
				continue
			}
			selected := candidates[0]
			snapshot, ok := byAlias[selected.alias]
			if !ok {
				diagnostics = append(diagnostics, diag("EVIDENCE_GUARANTEE_LINK_INVALID", skill.Predicates.Path, requirement.Ref.Node,
					"Evidence guarantee resolves to a dependency that is no longer resolved: "+selected.alias))
				continue
			}
			if !exportFileDeclared(snapshot.manifest, selected.export.Path) {
				diagnostics = append(diagnostics, diag("EVIDENCE_GUARANTEE_LINK_INVALID", skill.Predicates.Path, requirement.Ref.Node,
					"Evidence guarantee export file is not declared by the Interface Package: "+selected.export.Path))
				continue
			}
			if _, present := snapshot.snapshot.Files[selected.export.Path]; !present {
				diagnostics = append(diagnostics, diag("EVIDENCE_GUARANTEE_LINK_INVALID", skill.Predicates.Path, requirement.Ref.Node,
					"Evidence guarantee export file is absent from the pinned snapshot: "+selected.export.Path))
				continue
			}
			bindings = append(bindings, EvidenceGuaranteeBinding{
				PredicateID: definition.ID, Parameter: requirement.Parameter,
				Guarantee: requirement.Guarantee, DependencyID: snapshot.snapshot.Alias,
				StablePackageID: snapshot.snapshot.StablePackageID, ExportID: selected.export.ID,
				Owner: selected.export.Owner, SourcePath: selected.export.Path,
			})
		}
	}
	sort.SliceStable(bindings, func(i, j int) bool {
		left, right := bindings[i], bindings[j]
		if left.PredicateID != right.PredicateID {
			return left.PredicateID < right.PredicateID
		}
		if left.Parameter != right.Parameter {
			return left.Parameter < right.Parameter
		}
		if left.Guarantee != right.Guarantee {
			return left.Guarantee < right.Guarantee
		}
		return left.ExportID < right.ExportID
	})
	return bindings, sortedDiagnostics(diagnostics)
}

// resolveEvidenceGuarantee returns every exported guarantee that the authored
// reference names. Exactly one match is required; the caller rejects zero and
// ambiguous matches.
func resolveEvidenceGuarantee(reference string, resolved []resolvedSnapshot) ([]evidenceCandidate, string) {
	candidates := []evidenceCandidate{}
	seen := map[string]bool{}
	add := func(alias string, export api2.Export) {
		key := alias + "\x00" + export.ID
		if seen[key] {
			return
		}
		seen[key] = true
		candidates = append(candidates, evidenceCandidate{alias: alias, export: export})
	}
	qualifiedAlias, qualifiedID, qualified := strings.Cut(reference, "::")
	for _, candidate := range resolved {
		for _, export := range candidate.manifest.Exports {
			if export.Kind != "evidenceGuarantee" {
				continue
			}
			switch {
			case qualified:
				if candidate.snapshot.Alias == qualifiedAlias && export.ID == qualifiedID {
					add(candidate.snapshot.Alias, export)
				}
			case export.ID == reference:
				add(candidate.snapshot.Alias, export)
			default:
				if alias, id, ok := splitDottedGuarantee(reference); ok &&
					candidate.snapshot.Alias == alias && export.ID == id {
					add(candidate.snapshot.Alias, export)
				}
			}
		}
	}
	switch len(candidates) {
	case 0:
		return nil, "Evidence guarantee does not resolve to any exported guarantee of a declared dependency: " + reference
	case 1:
		return candidates, ""
	default:
		return nil, "Evidence guarantee is ambiguous across dependencies: " + reference
	}
}

// splitDottedGuarantee splits the §8.1 `<alias>.<exportId>` form at the first
// dot. Aliases never contain dots (CA-SL 1.6.0 §6.1 identifier grammar), so the
// split is unambiguous.
func splitDottedGuarantee(reference string) (string, string, bool) {
	alias, id, ok := strings.Cut(reference, ".")
	if !ok || alias == "" || id == "" {
		return "", "", false
	}
	if strings.ContainsAny(alias, " \t\r\n/\\:") || strings.Contains(alias, "..") {
		return "", "", false
	}
	return alias, id, true
}

func exportFileDeclared(manifest *api2.InterfacePackage, path string) bool {
	if manifest == nil || path == "" {
		return false
	}
	for _, file := range manifest.Files {
		if file.Path == path {
			return true
		}
	}
	return false
}
