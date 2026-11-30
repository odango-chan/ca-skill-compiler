package sl16

// Procedure graph and Capability grant checks.
//
// This is the package-independent half of Capability linking: an operation or
// observation may only use a Capability the same Skill Contract grants, every
// grant must be used, routes must land on a declared node or a terminal token,
// and the node graph must be acyclic. Package resolution (exact Owner/Provider
// Interface Package, one-to-one Callable membership) is a later pass.

import "sort"

var terminalRouteTargets = map[string]bool{"SUCCEEDED": true, "FAILED": true}

func checkProcedure(skill *Skill, diagnostics *[]Diagnostic) {
	if skill.Procedure == nil {
		return
	}
	procedure := skill.Procedure
	grants := map[string]bool{}
	contexts := map[string]bool{}
	if skill.Contract != nil {
		for _, capability := range skill.Contract.Capabilities {
			grants[capability.ID] = true
		}
		for _, context := range skill.Contract.Contexts {
			contexts[context.Name] = true
		}
	}
	for _, input := range procedure.Inputs {
		name, _, ok := splitContextSource(input.Source)
		if !ok {
			continue
		}
		if !contexts[name] {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "SOURCE_PATH_INVALID",
				Path: input.Ref.Path, Line: input.Ref.Line, Column: input.Ref.Column,
				Message: "Procedure input source does not bind a declared Context: " + input.Source,
			})
		}
	}
	used := map[string]bool{}
	for _, node := range procedure.Nodes {
		if terminalRouteTargets[node.ID] {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "NODE_ID_RESERVED",
				Path: procedure.Path, Line: node.Ref.Line, Column: node.Ref.Column,
				Message: "node id is reserved for a terminal route target: " + node.ID,
			})
		}
		for _, route := range nodeRoutes(node) {
			if !terminalRouteTargets[route.Target] && procedure.ByID[route.Target] == nil {
				*diagnostics = append(*diagnostics, Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "ROUTE_TARGET_INVALID",
					Path: procedure.Path, Line: route.Ref.Line, Column: route.Ref.Column,
					Message: "route target is neither a declared node nor a terminal token: " + route.Target,
				})
			}
		}
		for _, capability := range nodeCapabilities(node) {
			used[capability] = true
			if !grants[capability] {
				*diagnostics = append(*diagnostics, Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_NOT_GRANTED",
					Path: procedure.Path, Line: node.Ref.Line, Column: node.Ref.Column,
					Message: "Capability is used but not granted by the Skill Contract: " + capability,
				})
			}
		}
	}
	grantsIDs := make([]string, 0, len(grants))
	for id := range grants {
		grantsIDs = append(grantsIDs, id)
	}
	sort.Strings(grantsIDs)
	for _, id := range grantsIDs {
		if !used[id] {
			*diagnostics = append(*diagnostics, Diagnostic{
				Severity: "error", Phase: "C_STATIC", Code: "CAPABILITY_GRANT_UNUSED",
				Path:    procedure.Path,
				Message: "Contract grants a Capability that no Procedure stage uses: " + id,
			})
		}
	}
	detectControlFlowCycles(procedure, diagnostics)
}

func nodeCapabilities(node *ProcedureNode) []string {
	capabilities := []string{}
	if node.Operation != nil && node.Operation.Capability != "" {
		capabilities = append(capabilities, node.Operation.Capability)
	}
	if node.Observation != nil && node.Observation.Capability != "" {
		capabilities = append(capabilities, node.Observation.Capability)
	}
	return capabilities
}

func detectControlFlowCycles(procedure *Procedure, diagnostics *[]Diagnostic) {
	state := map[string]int{} // 0 unvisited, 1 in stack, 2 done
	var visit func(node *ProcedureNode) bool
	visit = func(node *ProcedureNode) bool {
		state[node.ID] = 1
		for _, route := range nodeRoutes(node) {
			target := procedure.ByID[route.Target]
			if target == nil {
				continue
			}
			if state[target.ID] == 1 {
				*diagnostics = append(*diagnostics, Diagnostic{
					Severity: "error", Phase: "C_STATIC", Code: "CONTROL_FLOW_CYCLE",
					Path: procedure.Path, Line: route.Ref.Line, Column: route.Ref.Column,
					Message: "Procedure control flow contains a cycle through node: " + target.ID,
				})
				return true
			}
			if state[target.ID] == 0 && visit(target) {
				return true
			}
		}
		state[node.ID] = 2
		return false
	}
	for _, node := range procedure.Nodes {
		if state[node.ID] == 0 {
			if visit(node) {
				return
			}
		}
	}
}

// nodeRoutes returns every route of a node, including operation and observation
// stages (which are not PredicateStages).
func nodeRoutes(node *ProcedureNode) []Route {
	routes := []Route{}
	if node.Precondition != nil {
		routes = append(routes, node.Precondition.Routes...)
	}
	if node.Postcondition != nil {
		routes = append(routes, node.Postcondition.Routes...)
	}
	if node.Operation != nil {
		routes = append(routes, node.Operation.Routes...)
	}
	if node.Observation != nil {
		routes = append(routes, node.Observation.Routes...)
	}
	return routes
}
