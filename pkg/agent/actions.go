package agent

import (
	"github.com/danielealbano/airport-simulator/pkg/airport"
)

// Action represents an action the agent can take.
type Action int

// ActNone represents no pending action (sentinel value).
const ActNone Action = -1

const (
	// Choice actions (x3 candidates each) = 24 actions
	ActFood_0 Action = iota
	ActFood_1
	ActFood_2
	ActDrink_0
	ActDrink_1
	ActDrink_2
	ActPee_0
	ActPee_1
	ActPee_2
	ActPoo_0
	ActPoo_1
	ActPoo_2
	ActBench_0
	ActBench_1
	ActBench_2
	ActSocial_0
	ActSocial_1
	ActSocial_2
	ActCalm_0
	ActCalm_1
	ActCalm_2
	ActSmoke_0
	ActSmoke_1
	ActSmoke_2
	// Fixed target actions = 6 actions
	ActWait            // Wait in place
	ActTalkToPassenger // Talk to nearby passenger
	ActEnterAirport    // Outside -> Landside (enter through entrance)
	ActCheckin         // Complete check-in at counter
	ActSecurityEntry   // Go through security checkpoint
	ActBoard           // Board the plane at gate
)

// ActionCount is the total number of actions (selectable by model).
const ActionCount = 30

// Incident pseudo-actions (not selectable, timeline-only, outside ActionCount)
const (
	ActIncidentPee      Action = ActionCount + iota // Pee accident
	ActIncidentPoo                                  // Poo accident
	ActIncidentCollapse                             // Exhaustion collapse
)

// Legacy action aliases for compatibility (map to _0 variants)
const (
	ActFood   = ActFood_0
	ActDrink  = ActDrink_0
	ActPee    = ActPee_0
	ActPoo    = ActPoo_0
	ActBench  = ActBench_0
	ActSocial = ActSocial_0
	ActCalm   = ActCalm_0
	ActSmoke  = ActSmoke_0
)

// String returns the string representation of an Action.
func (a Action) String() string {
	switch a {
	case ActFood_0:
		return "food_0"
	case ActFood_1:
		return "food_1"
	case ActFood_2:
		return "food_2"
	case ActDrink_0:
		return "drink_0"
	case ActDrink_1:
		return "drink_1"
	case ActDrink_2:
		return "drink_2"
	case ActPee_0:
		return "pee_0"
	case ActPee_1:
		return "pee_1"
	case ActPee_2:
		return "pee_2"
	case ActPoo_0:
		return "poo_0"
	case ActPoo_1:
		return "poo_1"
	case ActPoo_2:
		return "poo_2"
	case ActBench_0:
		return "bench_0"
	case ActBench_1:
		return "bench_1"
	case ActBench_2:
		return "bench_2"
	case ActSocial_0:
		return "social_0"
	case ActSocial_1:
		return "social_1"
	case ActSocial_2:
		return "social_2"
	case ActCalm_0:
		return "calm_0"
	case ActCalm_1:
		return "calm_1"
	case ActCalm_2:
		return "calm_2"
	case ActSmoke_0:
		return "smoke_0"
	case ActSmoke_1:
		return "smoke_1"
	case ActSmoke_2:
		return "smoke_2"
	case ActWait:
		return "wait"
	case ActTalkToPassenger:
		return "talk_to_passenger"
	case ActEnterAirport:
		return "enter_airport"
	case ActCheckin:
		return "checkin"
	case ActSecurityEntry:
		return "security_entry"
	case ActBoard:
		return "board"
	// Incident pseudo-actions
	case ActIncidentPee:
		return "incident_pee"
	case ActIncidentPoo:
		return "incident_poo"
	case ActIncidentCollapse:
		return "incident_collapse"
	default:
		return "unknown"
	}
}

// IsGroundAction returns true if action happens at current position without going to a POI.
func (a Action) IsGroundAction() bool {
	return a == ActWait
}

// IsChoiceAction returns true if this action is one of the indexed choice actions (x3 variants).
func (a Action) IsChoiceAction() bool {
	return a >= ActFood_0 && a <= ActSmoke_2
}

// BaseAction returns the _0 variant of a choice action, or the action itself for fixed actions.
// Example: ActFood_1 -> ActFood_0, ActWait -> ActWait
func (a Action) BaseAction() Action {
	if !a.IsChoiceAction() {
		return a
	}
	// Each POI type has 3 variants, so divide by 3 and multiply by 3
	return Action((int(a) / 3) * 3)
}

// CandidateIndex returns the candidate index (0, 1, or 2) for choice actions.
// Returns 0 for fixed actions.
func (a Action) CandidateIndex() int {
	if !a.IsChoiceAction() {
		return 0
	}
	return int(a) % 3
}

// ChoiceActionCount is the number of POI types with choice variants.
const ChoiceActionCount = 8 // food, drink, pee, poo, bench, social, calm, smoke

// IsStageAction returns true if this is a stage progression action.
func (a Action) IsStageAction() bool {
	switch a {
	case ActEnterAirport, ActCheckin, ActSecurityEntry, ActBoard:
		return true
	default:
		return false
	}
}

// RequiresPOI returns true if action requires going to a specific POI node.
func (a Action) RequiresPOI() bool {
	// All choice actions require POIs
	if a.IsChoiceAction() {
		return true
	}
	return false
}

// TargetNodeType returns the node type required for this action.
// Returns -1 if action doesn't require a specific node type.
func (a Action) TargetNodeType() airport.NodeType {
	// For choice actions, use the base action to determine node type
	base := a.BaseAction()
	switch base {
	case ActFood_0:
		return airport.NodeFood
	case ActDrink_0:
		return airport.NodeDrink
	case ActPee_0:
		return airport.NodeWC
	case ActPoo_0:
		return airport.NodeWC
	case ActBench_0:
		return airport.NodeBench
	case ActSocial_0:
		return airport.NodeSocialSpot
	case ActCalm_0:
		return airport.NodeCalmSpot
	case ActSmoke_0:
		return airport.NodeSmokingArea
	}
	// Fixed actions
	switch a {
	case ActEnterAirport:
		return airport.NodeEntrance
	case ActCheckin:
		return airport.NodeCheckin
	case ActSecurityEntry:
		return airport.NodeSecurityEntry
	case ActBoard:
		return airport.NodeGate
	default:
		return airport.NodeType(-1)
	}
}

// ServiceTimeSec returns the base service time for this action.
// Stage actions return 0 as their service time comes from the node's BaseServiceSec.
func (a Action) ServiceTimeSec() float32 {
	// For choice actions, use the base action
	base := a.BaseAction()
	switch base {
	case ActFood_0:
		return 180 // 3 min quick bite
	case ActDrink_0:
		return 90 // 1.5 min
	case ActPee_0:
		return 45 // At WC
	case ActPoo_0:
		return 120 // 2 min at stall
	case ActBench_0:
		return 180 // 3 min rest
	case ActSocial_0:
		return 180 // 3 min socializing
	case ActCalm_0:
		return 120 // 2 min relaxation
	case ActSmoke_0:
		return 180 // 3 min cigarette
	}
	// Fixed actions
	switch a {
	case ActTalkToPassenger:
		return 90 // 1.5 min chat
	case ActWait:
		return 5
	case ActEnterAirport, ActCheckin, ActSecurityEntry, ActBoard:
		return 0 // Service time from node
	default:
		return 5
	}
}

// PanicPenalty returns the panic increase from performing this action.
// Note: Ground actions removed - incidents now handled by urgency system.
func (a Action) PanicPenalty() float32 {
	return 0
}

// IsNeedSatisfying returns true if this action satisfies a need.
func (a Action) IsNeedSatisfying() bool {
	// All choice actions satisfy needs
	if a.IsChoiceAction() {
		return true
	}
	// TalkToPassenger also satisfies social need
	return a == ActTalkToPassenger
}

// TargetNeedIndex returns the need index this action satisfies, or NeedIdxNone.
func (a Action) TargetNeedIndex() int {
	// For choice actions, use the base action
	base := a.BaseAction()
	switch base {
	case ActFood_0:
		return NeedIdxHunger
	case ActDrink_0:
		return NeedIdxThirst
	case ActPee_0:
		return NeedIdxPee
	case ActPoo_0:
		return NeedIdxPoo
	case ActBench_0:
		return NeedIdxTired
	case ActSocial_0:
		return NeedIdxSocial
	case ActCalm_0:
		return NeedIdxPanic
	case ActSmoke_0:
		return NeedIdxSmoke
	}
	// Fixed actions
	if a == ActTalkToPassenger {
		return NeedIdxSocial
	}
	return NeedIdxNone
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
	// For choice actions, use the base action
	base := a.BaseAction()
	switch base {
	case ActFood_0:
		return NeedIdxHunger
	case ActDrink_0:
		return NeedIdxThirst
	case ActPee_0:
		return NeedIdxPee
	case ActPoo_0:
		return NeedIdxPoo
	case ActBench_0:
		return NeedIdxTired
	case ActSocial_0:
		return NeedIdxSocial
	case ActCalm_0:
		return NeedIdxPanic
	case ActSmoke_0:
		return NeedIdxSmoke
	}
	// Fixed actions
	if a == ActTalkToPassenger {
		return NeedIdxSocial
	}
	return NeedIdxNone
}

// LegalActionsChecker provides context for determining legal actions.
type LegalActionsChecker struct {
	Airport         *airport.Airport
	Phase           CurriculumPhase
	OtherAgentsNear bool // For TalkToPassenger
	IsBoardingOpen  bool // For ActBoard
	// CandidateCount returns how many valid candidates exist for a POI type.
	// Valid candidates are reachable and have non-full queues.
	// If nil, falls back to counting all nodes of that type in zone.
	CandidateCount func(nodeType airport.NodeType) int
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

	// Wait is only legal in Full phase AND not outside the airport AND after entering
	// In Checkin/Security/Gate phases, agent must make progress (no idle waiting)
	// Outside the airport, agent must enter (no waiting at drop-off)
	// At entrance but not entered yet, agent must complete entering first
	if checker.Phase == PhaseFull && agent.Zone != airport.ZoneOutside && agent.Stage != StageToEntrance {
		legal[ActWait] = true
	}

	// Stage progression actions - restricted by curriculum phase
	// PhaseCheckin: only ActEnterAirport, ActCheckin
	// PhaseSecurity: adds ActSecurityEntry
	// PhaseGate/PhaseFull: adds ActBoard

	// ActEnterAirport: always allowed in all phases if stage matches
	// Zone can be Outside (approaching) or Landside (at entrance in waypoint-decisions mode)
	legal[ActEnterAirport] = agent.Stage == StageToEntrance &&
		(agent.Zone == airport.ZoneOutside || agent.Zone == airport.ZoneLandside)

	// ActCheckin: allowed in all phases (if zone/stage match)
	legal[ActCheckin] = agent.Zone == airport.ZoneLandside &&
		agent.Stage == StageToCheckin

	// ActSecurityEntry: only allowed in PhaseSecurity, PhaseGate, PhaseFull
	if checker.Phase >= PhaseSecurity {
		legal[ActSecurityEntry] = agent.Zone == airport.ZoneLandside &&
			agent.Stage == StageToSecurity
	}

	// ActBoard: only allowed in PhaseGate and PhaseFull
	// HasCriticalNeed() blocking only applies in PhaseFull
	if checker.Phase >= PhaseGate {
		canBoard := agent.Zone == airport.ZoneAirside &&
			agent.Stage == StageToGate &&
			checker.IsBoardingOpen
		// Only enforce critical need check in full phase
		if checker.Phase == PhaseFull {
			canBoard = canBoard && !agent.HasCriticalNeed()
		}
		legal[ActBoard] = canBoard
	}

	// No POIs in outside zone
	if agent.Zone == airport.ZoneOutside {
		return legal
	}

	// Agent at entrance but hasn't entered yet - must enter first
	// (handles waypoint-decisions mode where zone updates before action completes)
	if agent.Stage == StageToEntrance {
		return legal
	}

	// Early curriculum phases: only stage actions (no POIs)
	// Note: wait is only legal in Gate/Full phases
	if checker.Phase < PhaseFull {
		return legal
	}

	// Full phase: check POI availability
	// CandidateCount already filters out unreachable nodes and full queues
	z := agent.Zone

	// candidateCount returns how many valid candidates are available for a node type
	// (already filtered for reachability and queue availability)
	candidateCount := func(t airport.NodeType) int {
		if checker.CandidateCount != nil {
			return checker.CandidateCount(t)
		}
		// Fallback: count nodes of this type in zone (no queue filtering)
		nodes := checker.Airport.GetNodesByTypeZone(z, t)
		return len(nodes)
	}

	// setChoiceActions sets legality for a trio of indexed actions based on candidate count
	// Since CandidateCount already filters out full queues, each indexed action
	// is legal only if that specific candidate exists
	setChoiceActions := func(base Action, nodeType airport.NodeType, extraCheck bool) {
		if !extraCheck {
			return
		}
		count := candidateCount(nodeType)
		// _0 is legal if at least 1 valid candidate
		legal[base] = count >= 1
		// _1 is legal if at least 2 valid candidates
		legal[base+1] = count >= 2
		// _2 is legal if at least 3 valid candidates
		legal[base+2] = count >= 3
	}

	setChoiceActions(ActFood_0, airport.NodeFood, true)
	setChoiceActions(ActDrink_0, airport.NodeDrink, true)
	setChoiceActions(ActPee_0, airport.NodeWC, true)
	setChoiceActions(ActPoo_0, airport.NodeWC, true)
	setChoiceActions(ActBench_0, airport.NodeBench, true)
	setChoiceActions(ActSocial_0, airport.NodeSocialSpot, true)
	setChoiceActions(ActCalm_0, airport.NodeCalmSpot, true)
	// Smoke: only for smokers
	setChoiceActions(ActSmoke_0, airport.NodeSmokingArea, agent.Profile.SmokerLevel > 0)

	// Talk to passenger: need someone nearby
	legal[ActTalkToPassenger] = checker.OtherAgentsNear

	return legal
}

