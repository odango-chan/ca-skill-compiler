package sl16

// Stage-level control flow for Producer availability (CA-SL 1.6.0 §6, §6.2).
//
// Node-level dominance is not enough: a Node's precondition can route past its
// operation, so "N1 dominates N2" does not prove that N1.operation.output was
// produced. The flow graph below uses each declared stage as a vertex and only
// marks a Producer as available when it has completed normally on every path to
// the consumer stage.

import "sort"

type stageKey struct {
	node string
	kind string
}

type flowEdge struct {
	to       stageKey
	produces bool
}

type stageFlow struct {
	stages    map[stageKey]bool
	edges     map[stageKey][]flowEdge
	entry     stageKey
	hasEntry  bool
	must      map[stageKey]map[stageKey]bool
	reachable map[stageKey]bool
}

func newStageFlow(procedure *Procedure) *stageFlow {
	flow := &stageFlow{
		stages: map[stageKey]bool{}, edges: map[stageKey][]flowEdge{},
		must: map[stageKey]map[stageKey]bool{}, reachable: map[stageKey]bool{},
	}
	if procedure == nil {
		return flow
	}
	for _, node := range procedure.Nodes {
		for _, kind := range nodeStages(node) {
			flow.stages[stageKey{node: node.ID, kind: kind}] = true
		}
	}
	if start := procedure.ByID[procedure.Start]; start != nil {
		if stages := nodeStages(start); len(stages) > 0 {
			flow.entry = stageKey{node: procedure.Start, kind: stages[0]}
			flow.hasEntry = true
		}
	}
	for _, node := range procedure.Nodes {
		stages := nodeStages(node)
		for index, kind := range stages {
			current := stageKey{node: node.ID, kind: kind}
			normal := normalOutcome(kind)
			for _, route := range stageRoutes(node, kind) {
				target, ok := procedure.ByID[route.Target]
				if !ok {
					// Terminal targets and dangling routes (already reported by
					// the graph check) do not continue to another stage.
					continue
				}
				targetStages := nodeStages(target)
				if len(targetStages) == 0 {
					continue
				}
				flow.edges[current] = append(flow.edges[current], flowEdge{
					to:       stageKey{node: route.Target, kind: targetStages[0]},
					produces: route.Outcome == normal,
				})
			}
			if index+1 < len(stages) {
				flow.edges[current] = append(flow.edges[current], flowEdge{
					to:       stageKey{node: node.ID, kind: stages[index+1]},
					produces: true,
				})
			}
		}
	}
	flow.computeMust()
	return flow
}

// producedBefore reports why a Producer stage is not guaranteed to have
// completed before the consumer stage entry.
func (f *stageFlow) producedBefore(producer, consumer stageKey) string {
	if f == nil || !f.stages[consumer] {
		return "consumer stage is not declared by the Procedure: " + consumer.node + "." + consumer.kind
	}
	if !f.stages[producer] {
		return "Producer stage is not declared by the Procedure: " + producer.node + "." + producer.kind
	}
	if !f.reachable[consumer] {
		return "consumer stage is not reachable from Procedure.start: " + consumer.node
	}
	if !f.must[consumer][producer] {
		return "Producer stage is not guaranteed to complete before this consumer on every path: " + producer.node + "." + producer.kind
	}
	return ""
}

func (f *stageFlow) computeMust() {
	queue := []stageKey{}
	if f.hasEntry {
		queue = append(queue, f.entry)
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if f.reachable[current] {
			continue
		}
		f.reachable[current] = true
		for _, edge := range f.edges[current] {
			queue = append(queue, edge.to)
		}
	}
	if len(f.reachable) == 0 {
		return
	}
	universal := map[stageKey]bool{}
	for stage := range f.reachable {
		universal[stage] = true
	}
	for stage := range f.reachable {
		f.must[stage] = cloneStageSet(universal)
	}
	if f.hasEntry {
		f.must[f.entry] = map[stageKey]bool{}
	}
	keys := make([]stageKey, 0, len(f.reachable))
	for stage := range f.reachable {
		keys = append(keys, stage)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].node != keys[j].node {
			return keys[i].node < keys[j].node
		}
		return keys[i].kind < keys[j].kind
	})
	for iteration := 0; iteration <= len(keys)+2; iteration++ {
		changed := false
		for _, stage := range keys {
			if f.hasEntry && stage == f.entry {
				continue
			}
			var merged map[stageKey]bool
			for predecessor := range f.reachable {
				for _, edge := range f.edges[predecessor] {
					if edge.to != stage {
						continue
					}
					contribution := cloneStageSet(f.must[predecessor])
					if edge.produces {
						contribution[predecessor] = true
					}
					if merged == nil {
						merged = contribution
						continue
					}
					merged = intersectStageSets(merged, contribution)
				}
			}
			if merged == nil {
				merged = map[stageKey]bool{}
			}
			if !sameStageSet(merged, f.must[stage]) {
				f.must[stage] = merged
				changed = true
			}
		}
		if !changed {
			break
		}
	}
}

func nodeStages(node *ProcedureNode) []string {
	stages := []string{}
	if node.Precondition != nil {
		stages = append(stages, "precondition")
	}
	if node.Operation != nil {
		stages = append(stages, "operation")
	}
	if node.Observation != nil {
		stages = append(stages, "observation")
	}
	if node.Postcondition != nil {
		stages = append(stages, "postcondition")
	}
	return stages
}

func stageRoutes(node *ProcedureNode, kind string) []Route {
	switch kind {
	case "precondition":
		if node.Precondition != nil {
			return node.Precondition.Routes
		}
	case "operation":
		if node.Operation != nil {
			return node.Operation.Routes
		}
	case "observation":
		if node.Observation != nil {
			return node.Observation.Routes
		}
	case "postcondition":
		if node.Postcondition != nil {
			return node.Postcondition.Routes
		}
	}
	return nil
}

func normalOutcome(kind string) string {
	switch kind {
	case "precondition", "postcondition":
		return "PASS"
	case "operation", "observation":
		return "SUCCEEDED"
	}
	return ""
}

func cloneStageSet(source map[stageKey]bool) map[stageKey]bool {
	clone := make(map[stageKey]bool, len(source))
	for key := range source {
		clone[key] = true
	}
	return clone
}

func intersectStageSets(left, right map[stageKey]bool) map[stageKey]bool {
	result := map[stageKey]bool{}
	for key := range left {
		if right[key] {
			result[key] = true
		}
	}
	return result
}

func sameStageSet(left, right map[stageKey]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for key := range left {
		if !right[key] {
			return false
		}
	}
	return true
}
