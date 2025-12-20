package agent

import (
	"github.com/danielealbano/airport-simulator/pkg/airport"
)

// Action represents an action the agent can take.
type Action int

// ActNone represents no pending action (sentinel value).
const ActNone Action = -1

const (
	ActProgress Action = iota // Go to next stage
	ActFood                   // Go eat at food stall
	ActDrink                  // Go drink
	ActPee                    // Go to WC to pee
	ActPoo                    // Go to WC to poo
	ActPeeOnGround            // Emergency pee at current position
	ActPooOnGround            // Emergency poo at current position
	ActBench                  // Go rest on bench
	ActSocial                 // Go to social spot
	ActCalm                   // Go to calm spot
	ActSmoke                  // Go to smoking area
	ActSleepOnGround          // Emergency sleep at current position
	ActTalkToPassenger        // Talk to nearby passenger
	ActWait                   // Wait in place
)

// ActionCount is the total number of actions.
const ActionCount = 14

// String returns the string representation of an Action.
func (a Action) String() string {
	switch a {
	case ActProgress:
		return "progress"
	case ActFood:
		return "food"
	case ActDrink:
		return "drink"
	case ActPee:
		return "pee"
	case ActPoo:
		return "poo"
	case ActPeeOnGround:
		return "pee_on_ground"
	case ActPooOnGround:
		return "poo_on_ground"
	case ActBench:
		return "bench"
	case ActSocial:
		return "social"
	case ActCalm:
		return "calm"
	case ActSmoke:
		return "smoke"
	case ActSleepOnGround:
		return "sleep_on_ground"
	case ActTalkToPassenger:
		return "talk_to_passenger"
	case ActWait:
		return "wait"
	default:
		return "unknown"
	}
}

// IsGroundAction returns true if action happens at current position without going to a POI.
func (a Action) IsGroundAction() bool {
	switch a {
	case ActPeeOnGround, ActPooOnGround, ActSleepOnGround, ActWait:
		return true
	default:
		return false
	}
}

// RequiresPOI returns true if action requires going to a specific POI node.
func (a Action) RequiresPOI() bool {
	switch a {
	case ActFood, ActDrink, ActPee, ActPoo, ActBench, ActSocial, ActCalm, ActSmoke:
		return true
	default:
		return false
	}
}

// TargetNodeType returns the node type required for this action.
// Returns -1 if action doesn't require a specific node type.
func (a Action) TargetNodeType() airport.NodeType {
	switch a {
	case ActFood:
		return airport.NodeFood
	case ActDrink:
		return airport.NodeDrink
	case ActPee:
		return airport.NodeWC
	case ActPoo:
		return airport.NodeWC
	case ActBench:
		return airport.NodeBench
	case ActSocial:
		return airport.NodeSocialSpot
	case ActCalm:
		return airport.NodeCalmSpot
	case ActSmoke:
		return airport.NodeSmokingArea
	default:
		return airport.NodeType(-1)
	}
}

// ServiceTimeSec returns the base service time for this action.
func (a Action) ServiceTimeSec() float32 {
	switch a {
	case ActProgress:
		return 0 // Just travel time
	case ActFood:
		return 180 // 3 min quick bite
	case ActDrink:
		return 90 // 1.5 min
	case ActPee:
		return 45 // At urinal
	case ActPoo:
		return 120 // 2 min at stall
	case ActPeeOnGround:
		return 20
	case ActPooOnGround:
		return 45
	case ActBench:
		return 180 // 3 min rest
	case ActSocial:
		return 180 // 3 min socializing
	case ActCalm:
		return 120 // 2 min relaxation
	case ActSmoke:
		return 180 // 3 min cigarette
	case ActSleepOnGround:
		return 300 // 5 min nap
	case ActTalkToPassenger:
		return 90 // 1.5 min chat
	case ActWait:
		return 5
	default:
		return 5
	}
}

// PanicPenalty returns the panic increase from performing this action.
// Ground actions cause embarrassment.
func (a Action) PanicPenalty() float32 {
	switch a {
	case ActPeeOnGround:
		return 0.30
	case ActPooOnGround:
		return 0.50
	case ActSleepOnGround:
		return 0.10
	default:
		return 0
	}
}

// IsNeedSatisfying returns true if this action satisfies a need.
func (a Action) IsNeedSatisfying() bool {
	switch a {
	case ActFood, ActDrink, ActPee, ActPoo, ActPeeOnGround, ActPooOnGround,
		ActBench, ActSocial, ActCalm, ActSmoke, ActSleepOnGround, ActTalkToPassenger:
		return true
	default:
		return false
	}
}

// TargetNeedIndex returns the need index this action satisfies, or NeedIdxNone.
func (a Action) TargetNeedIndex() int {
	switch a {
	case ActFood:
		return NeedIdxHunger
	case ActDrink:
		return NeedIdxThirst
	case ActPee, ActPeeOnGround:
		return NeedIdxPee
	case ActPoo, ActPooOnGround:
		return NeedIdxPoo
	case ActBench, ActSleepOnGround:
		return NeedIdxTired
	case ActSocial, ActTalkToPassenger:
		return NeedIdxSocial
	case ActCalm:
		return NeedIdxPanic
	case ActSmoke:
		return NeedIdxSmoke
	default:
		return NeedIdxNone
	}
}

// NeedIndex constants for indexing into blocked needs.
const (
	NeedIdxHunger = iota
	NeedIdxThirst
	NeedIdxPee
	NeedIdxPoo
	NeedIdxTired
	NeedIdxSocial
	NeedIdxPanic
	NeedIdxSmoke
	NeedIdxNone = -1
)

// BlocksNeed returns the need index that should stop increasing while
// performing this action, or NeedIdxNone if none.
func (a Action) BlocksNeed() int {
	switch a {
	case ActFood:
		return NeedIdxHunger
	case ActDrink:
		return NeedIdxThirst
	case ActPee, ActPeeOnGround:
		return NeedIdxPee
	case ActPoo, ActPooOnGround:
		return NeedIdxPoo
	case ActBench, ActSleepOnGround:
		return NeedIdxTired
	case ActSocial, ActTalkToPassenger:
		return NeedIdxSocial
	case ActCalm:
		return NeedIdxPanic
	case ActSmoke:
		return NeedIdxSmoke
	default:
		return NeedIdxNone
	}
}

// LegalActionsChecker provides context for determining legal actions.
type LegalActionsChecker struct {
	Airport         *airport.Airport
	Phase           CurriculumPhase
	OtherAgentsNear bool // For TalkToPassenger
	// IsQueueFull returns true if the queue at the given node is full.
	// If nil, queues are assumed to never be full.
	IsQueueFull func(nodeID int) bool
}

// CurriculumPhase represents the training curriculum phase.
type CurriculumPhase int

const (
	PhaseCheckin CurriculumPhase = iota
	PhaseSecurity
	PhaseGate
	PhaseFull
)

// String returns the string representation of a CurriculumPhase.
func (p CurriculumPhase) String() string {
	switch p {
	case PhaseCheckin:
		return "checkin"
	case PhaseSecurity:
		return "security"
	case PhaseGate:
		return "gate"
	case PhaseFull:
		return "full"
	default:
		return "unknown"
	}
}

// ParsePhase parses a curriculum phase string.
func ParsePhase(s string) CurriculumPhase {
	switch s {
	case "checkin":
		return PhaseCheckin
	case "security":
		return PhaseSecurity
	case "gate":
		return PhaseGate
	case "full":
		return PhaseFull
	default:
		return PhaseFull
	}
}

// LegalActions returns which actions are legal for an agent.
func LegalActions(agent *Agent, checker *LegalActionsChecker) []bool {
	legal := make([]bool, ActionCount)

	if agent.Done {
		return legal
	}

	// Progress: blocked at gate stage if agent has critical needs (can't board)
	// This signals to the model that it must address needs before boarding
	if agent.Stage == StageToGate && agent.HasCriticalNeed() {
		legal[ActProgress] = false
	} else {
		legal[ActProgress] = true
	}
	legal[ActWait] = true

	// No POIs in outside zone
	if agent.Zone == airport.ZoneOutside {
		return legal
	}

	// Early curriculum phases: only progress + wait
	if checker.Phase < PhaseFull {
		return legal
	}

	// Full phase: check POI availability and queue capacity
	z := agent.Zone

	// hasAvailable checks if a POI type exists and has at least one non-full queue
	hasAvailable := func(t airport.NodeType) bool {
		nearest := checker.Airport.NearestNodeOfType(agent.PosNode, z, t)
		if nearest < 0 {
			return false
		}
		// If no queue checker, assume available
		if checker.IsQueueFull == nil {
			return true
		}
		return !checker.IsQueueFull(nearest)
	}

	legal[ActFood] = hasAvailable(airport.NodeFood)
	legal[ActDrink] = hasAvailable(airport.NodeDrink)
	legal[ActPee] = hasAvailable(airport.NodeWC)
	legal[ActPoo] = hasAvailable(airport.NodeWC)

	legal[ActBench] = hasAvailable(airport.NodeBench)
	legal[ActSocial] = hasAvailable(airport.NodeSocialSpot)
	legal[ActCalm] = hasAvailable(airport.NodeCalmSpot)

	// Smoke: only for smokers with smoking areas available
	legal[ActSmoke] = agent.Profile.SmokerLevel > 0 && hasAvailable(airport.NodeSmokingArea)

	// Ground actions: only legal when need is high (>0.8)
	legal[ActPeeOnGround] = agent.Needs.Pee > 0.8
	legal[ActPooOnGround] = agent.Needs.Poo > 0.8
	legal[ActSleepOnGround] = agent.Needs.Tired > 0.8

	// Talk to passenger: need someone nearby
	legal[ActTalkToPassenger] = checker.OtherAgentsNear

	return legal
}

