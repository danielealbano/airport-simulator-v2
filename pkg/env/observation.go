package env

import (
	"math"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// Observation dimensions
const (
	SelfDim   = 32                                    // Dimensions for self entity
	ActionDim = 7                                     // Dimensions per action entity (dist, queueLen, serviceTime, totalTime, legal, urgency, pad)
	ObsSize   = SelfDim + agent.ActionCount*ActionDim // Total: 32 + 30*7 = 242
)

// Observation normalization constants
const (
	WalkingSpeedMps   = 1.2   // Average walking speed in meters per second
	MaxQueueLenNorm   = 10.0  // Maximum queue length for normalization
	MaxQueueWaitSec   = 300.0 // Maximum queue wait time (5 minutes) for normalization
	MaxServiceTimeSec = 300.0 // Maximum service time (5 minutes) for normalization
)

// Observe generates the observation vector for an agent.
func (e *Env) Observe(a *agent.Agent, legal []bool) []float32 {
	obs := make([]float32, ObsSize)

	// Write self entity (32 dims at start)
	writeSelf := func(vals []float32) {
		for i := 0; i < SelfDim && i < len(vals); i++ {
			obs[i] = vals[i]
		}
	}

	// Write action entity (5 dims each, starting after self)
	writeAction := func(actIdx int, vals []float32) {
		base := SelfDim + actIdx*ActionDim
		for i := 0; i < ActionDim && i < len(vals); i++ {
			obs[base+i] = vals[i]
		}
	}

	// === Self entity features (32 dims) ===

	// Needs (8)
	hunger := a.Needs.Hunger
	thirst := a.Needs.Thirst
	pee := a.Needs.Pee
	poo := a.Needs.Poo
	tired := a.Needs.Tired
	social := a.Needs.Social
	panic := a.Needs.Panic
	smoke := a.Needs.Smoke

	// Urgency (3)
	peeUrgency := a.Needs.PeeUrgency
	pooUrgency := a.Needs.PooUrgency
	tiredUrgency := a.Needs.TiredUrgency

	// Control traits (3)
	bladderControl := a.Profile.BladderControl
	bowelControl := a.Profile.BowelControl
	fatigueControl := a.Profile.FatigueControl

	// Profile (3)
	introvert := a.Profile.Introvert
	stressProne := a.Profile.StressProne
	patience := a.Profile.Patience

	// State (5): stage, time_left, zone_one_hot(3)
	stageNorm := float32(a.Stage) / float32(agent.StageDone)
	timeLeft := util.Clamp01((a.DepartAtSec - e.NowSec) / a.DepartAtSec)
	// Zone one-hot
	zOut, z0, z1 := float32(0), float32(0), float32(0)
	switch a.Zone {
	case airport.ZoneOutside:
		zOut = 1
	case airport.ZoneLandside:
		z0 = 1
	case airport.ZoneAirside:
		z1 = 1
	}

	// Context (6): walking, boarding_open, in_queue, queue_pos, queue_waited, smoker_level
	walking := float32(0)
	if a.Walking.Active {
		walking = a.Walking.Progress
	}
	boardingOpen := float32(0)
	if e.IsBoardingOpen(a) {
		boardingOpen = 1
	}
	inQueue := float32(0)
	queuePos := float32(0)
	queueWaited := float32(0)
	if a.IsInQueue() {
		inQueue = 1
		pos := e.QueuePosition(a)
		if pos >= 0 {
			queuePos = util.Clamp01(float32(pos) / MaxQueueLenNorm)
		}
		queueWaited = util.Clamp01(e.QueueWaitedSec(a) / MaxQueueWaitSec)
	}
	smokerLevel := a.Profile.SmokerLevel

	// Buffer (4): time_buffer, local_occupancy, padding, padding
	distToGate := e.Airport.Distance(a.PosNode, a.GateNode)
	if math.IsInf(float64(distToGate), 1) {
		distToGate = e.MaxDist
	}
	etaToGate := distToGate / WalkingSpeedMps
	timeRemaining := a.DepartAtSec - e.NowSec
	timeBuffer := timeRemaining - etaToGate
	bufferNorm := util.Clamp01((timeBuffer + BoardingWindowSec) / (2 * BoardingWindowSec))
	localOcc := util.Clamp01(float32(e.Queues.Occupancy(a.PosNode)) / MaxQueueLenNorm)

	writeSelf([]float32{
		// Needs (8)
		hunger,
		thirst,
		pee,
		poo,
		tired,
		social,
		panic,
		smoke,
		// Urgency (3)
		peeUrgency,
		pooUrgency,
		tiredUrgency,
		// Control traits (3)
		bladderControl,
		bowelControl,
		fatigueControl,
		// Profile (3)
		introvert,
		stressProne,
		patience,
		// State (5)
		stageNorm,
		timeLeft,
		zOut, z0, z1,
		// Context (6)
		walking,
		boardingOpen,
		inQueue,
		queuePos,
		queueWaited,
		smokerLevel,
		// Buffer (4)
		bufferNorm,
		localOcc,
		0, // padding (was weather_comfort)
		0, // padding
	})

	// === Action candidate entities (30 actions × 7 dims each) ===
	for actIdx := 0; actIdx < agent.ActionCount; actIdx++ {
		act := agent.Action(actIdx)
		target := e.ChooseTargetForAction(a, act)

		// 1. Distance - normalized distance to target
		d := e.Airport.Distance(a.PosNode, target)
		if math.IsInf(float64(d), 1) {
			d = e.MaxDist
		}
		distNorm := util.Clamp01(d / e.MaxDist)

		// 2. Queue length - how many people in queue (helps agent avoid long queues)
		queueLen := float32(0)
		if target >= 0 {
			queueLen = float32(e.Queues.Occupancy(target))
		}
		queueLenNorm := util.Clamp01(queueLen / MaxQueueLenNorm)

		// 3. Service time - base service duration for this action (allows runtime changes)
		serviceTime := act.ServiceTimeSec()
		if target >= 0 && target < len(e.Airport.Nodes) {
			// Use node's base service time if available (for stage actions)
			node := e.Airport.Nodes[target]
			if node.BaseServiceSec > 0 {
				serviceTime = node.BaseServiceSec
			}
		}
		serviceTimeNorm := util.Clamp01(serviceTime / MaxServiceTimeSec)

		// 4. Total time - walk + queue + service (computed estimate)
		walkTime := d / WalkingSpeedMps
		queueWaitTime := queueLen * 30.0 // ~30s per person in queue
		totalTime := walkTime + queueWaitTime + serviceTime
		totalTimeNorm := util.Clamp01(totalTime / (5 * 60)) // Normalize to 5 minutes

		// 5. Is legal
		isLegal := float32(0)
		if legal[actIdx] {
			isLegal = 1
		}

		// 6. Need urgency - urgency of need this action addresses
		needUrgency := e.urgencyForAction(a, act)

		// 7. Padding (reserved for future use)
		padding := float32(0)

		writeAction(actIdx, []float32{
			distNorm,
			queueLenNorm,
			serviceTimeNorm,
			totalTimeNorm,
			isLegal,
			needUrgency,
			padding,
		})
	}

	return obs
}

func (e *Env) urgencyForAction(a *agent.Agent, act agent.Action) float32 {
	// For choice actions, use the base action to determine the need
	base := act.BaseAction()
	switch base {
	case agent.ActFood_0:
		return a.Needs.Hunger
	case agent.ActDrink_0:
		return a.Needs.Thirst
	case agent.ActPee_0:
		return a.Needs.Pee
	case agent.ActPoo_0:
		return a.Needs.Poo
	case agent.ActBench_0:
		return a.Needs.Tired
	case agent.ActSocial_0:
		return a.Needs.Social
	case agent.ActCalm_0:
		return a.Needs.Panic
	case agent.ActSmoke_0:
		return a.Needs.Smoke
	}

	// Fixed actions
	switch act {
	case agent.ActTalkToPassenger:
		return a.Needs.Social
	case agent.ActEnterAirport, agent.ActCheckin, agent.ActSecurityEntry, agent.ActBoard:
		// Urgency increases as time runs out for all stage actions
		return 1 - util.Clamp01((a.DepartAtSec-e.NowSec)/a.DepartAtSec)
	default:
		return 0
	}
}
