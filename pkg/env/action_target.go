package env

import (
	"math"
	"sort"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
)

// ChooseTargetForAction returns the target node for an action.
func (e *Env) ChooseTargetForAction(a *agent.Agent, act agent.Action) int {
	var target int

	// Handle choice actions (indexed POI actions)
	if act.IsChoiceAction() {
		nodeType := act.TargetNodeType()
		candidates := e.GetTopCandidates(a, nodeType, 3)
		idx := act.CandidateIndex()
		if idx < len(candidates) {
			target = candidates[idx]
		} else if len(candidates) > 0 {
			target = candidates[0] // Fall back to first candidate
		} else {
			target = a.PosNode // No candidates available
		}
	} else {
		// Fixed target actions
		switch act {
		case agent.ActEnterAirport:
			target = a.EntranceNode
		case agent.ActCheckin:
			target = a.CheckinNode
		case agent.ActSecurityEntry:
			target = a.SecEntry
		case agent.ActBoard:
			target = a.GateNode
		default:
			target = a.PosNode
		}
	}

	// GUARD: Post-security agents must stay in airside - cannot go back to landside
	if a.Stage >= agent.StageToGate && target >= 0 && target < len(e.Airport.Nodes) {
		if e.Airport.Nodes[target].Zone == airport.ZoneLandside {
			return a.PosNode // Stay in place rather than go back
		}
	}

	return target
}

// nodeCandidate represents a node with its distance for sorting.
type nodeCandidate struct {
	nodeID int
	dist   float32
}

// GetTopCandidates returns the top N nearest nodes of a given type, sorted by distance.
// Filters out unreachable nodes and nodes with full queues.
func (e *Env) GetTopCandidates(a *agent.Agent, nodeType airport.NodeType, n int) []int {
	nodes := e.Airport.GetNodesByTypeZone(a.Zone, nodeType)
	if len(nodes) == 0 {
		return nil
	}

	// Skip capacity check if: queues disabled OR (queues+waits enabled AND allow-full)
	skipCapacityCheck := !e.EnableQueues || (e.EnableQueueWait && e.AllowFullQueues)

	candidates := make([]nodeCandidate, 0, len(nodes))
	for _, id := range nodes {
		dist := e.Airport.Distance(a.PosNode, id)
		if math.IsInf(float64(dist), 1) {
			continue // Unreachable
		}
		// Skip nodes with full queues (unless capacity check is skipped)
		if !skipCapacityCheck {
			node := e.Airport.Nodes[id]
			if node.Type.HasCapacityLimit() && e.Queues.IsQueueFull(id, node.Capacity) {
				continue
			}
		}
		candidates = append(candidates, nodeCandidate{nodeID: id, dist: dist})
	}

	if len(candidates) == 0 {
		return nil
	}

	// Sort by distance (ascending)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].dist < candidates[j].dist
	})

	// Return top N
	count := len(candidates)
	if count > n {
		count = n
	}
	result := make([]int, count)
	for i := 0; i < count; i++ {
		result[i] = candidates[i].nodeID
	}
	return result
}

// CandidateCount returns how many candidates are available for a POI type.
// Filters out unreachable nodes and nodes with full queues (if queue limits enabled).
func (e *Env) CandidateCount(a *agent.Agent, nodeType airport.NodeType) int {
	// Skip capacity check if: queues disabled OR (queues+waits enabled AND allow-full)
	skipCapacityCheck := !e.EnableQueues || (e.EnableQueueWait && e.AllowFullQueues)

	nodes := e.Airport.GetNodesByTypeZone(a.Zone, nodeType)
	count := 0
	for _, id := range nodes {
		dist := e.Airport.Distance(a.PosNode, id)
		if math.IsInf(float64(dist), 1) {
			continue // Unreachable
		}
		// Skip nodes with full queues (unless capacity check is skipped)
		if !skipCapacityCheck {
			node := e.Airport.Nodes[id]
			if node.Type.HasCapacityLimit() && e.Queues.IsQueueFull(id, node.Capacity) {
				continue
			}
		}
		count++
	}
	return count
}

