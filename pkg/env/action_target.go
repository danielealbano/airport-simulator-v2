package env

import (
	"math"
	"sort"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// NextStageTarget returns the target node for the agent's current stage.
func (e *Env) NextStageTarget(a *agent.Agent) int {
	switch a.Stage {
	case agent.StageToEntrance:
		return a.EntranceNode
	case agent.StageToCheckin:
		return a.CheckinNode
	case agent.StageToSecurity:
		return a.SecEntry
	case agent.StageToGate:
		return a.GateNode
	default:
		return a.PosNode
	}
}

// ChooseTargetForAction returns the target node for an action.
func (e *Env) ChooseTargetForAction(a *agent.Agent, act agent.Action) int {
	var target int

	switch act {
	case agent.ActProgress:
		target = e.NextStageTarget(a)
	case agent.ActPee:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeWC)
	case agent.ActPoo:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeWC)
	case agent.ActFood:
		// Use weighted selection (preference + distance)
		candidates := e.TopFoodCandidates(a, 3)
		if len(candidates) > 0 {
			target = candidates[0] // Best weighted candidate
		} else {
			target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeFood)
		}
	case agent.ActDrink:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeDrink)
	case agent.ActBench:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeBench)
	case agent.ActSocial:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeSocialSpot)
	case agent.ActCalm:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeCalmSpot)
	case agent.ActSmoke:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeSmokingArea)
	default:
		target = a.PosNode
	}

	// GUARD: Post-security agents must stay in airside - cannot go back to landside
	if a.Stage >= agent.StageToGate && target >= 0 && target < len(e.Airport.Nodes) {
		if e.Airport.Nodes[target].Zone == airport.ZoneLandside {
			return a.PosNode // Stay in place rather than go back
		}
	}

	return target
}

// foodCandidate represents a food node with its weighted score.
type foodCandidate struct {
	nodeID int
	score  float32
}

// TopFoodCandidates returns the top N food nodes by weighted score (preference + distance).
// Higher preference and closer distance result in higher scores.
func (e *Env) TopFoodCandidates(a *agent.Agent, maxCandidates int) []int {
	foods := e.Airport.GetNodesByTypeZone(a.Zone, airport.NodeFood)
	if len(foods) == 0 {
		return nil
	}

	candidates := make([]foodCandidate, 0, len(foods))
	for _, id := range foods {
		cuisine := e.Airport.Nodes[id].Cuisine
		if cuisine < 0 || int(cuisine) >= len(a.Profile.FoodPrefs) {
			continue // Skip invalid cuisine
		}

		pref := a.Profile.FoodPrefs[cuisine]
		dist := e.Airport.Distance(a.PosNode, id)
		if math.IsInf(float64(dist), 1) {
			continue // Unreachable
		}
		normDist := util.Clamp01(dist / e.MaxDist)

		// Score: 40% preference, 60% proximity (1 - normDist)
		score := pref*0.4 + (1-normDist)*0.6
		candidates = append(candidates, foodCandidate{nodeID: id, score: score})
	}

	if len(candidates) == 0 {
		return nil
	}

	// Sort descending by score
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	// Return top N
	n := len(candidates)
	if n > maxCandidates {
		n = maxCandidates
	}
	result := make([]int, n)
	for i := 0; i < n; i++ {
		result[i] = candidates[i].nodeID
	}
	return result
}

