package env

import (
	"math"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// Observation dimensions
const (
	SelfDim   = 24                                    // Dimensions for self entity
	ActionDim = 12                                    // Dimensions per action entity (no padding)
	ObsSize   = SelfDim + agent.ActionCount*ActionDim // Total: 24 + 14*12 = 192
)

// Observation normalization constants
const (
	WalkingSpeedMps       = 1.6     // Average walking speed in meters per second
	MaxQueueLenNorm       = 10.0    // Maximum queue length for normalization
	MaxQueueWaitSec       = 300.0   // Maximum queue wait time (5 minutes) for normalization
	MaxServiceTimeSec     = 180.0   // Maximum service time (3 minutes) for normalization
	UrgentDepartureWindow = 10 * 60 // 10 minutes before departure = urgent
)

// Observe generates the observation vector for an agent.
func (e *Env) Observe(a *agent.Agent, legal []bool) []float32 {
	obs := make([]float32, ObsSize)

	// Write self entity (24 dims at start)
	writeSelf := func(vals []float32) {
		for i := 0; i < SelfDim && i < len(vals); i++ {
			obs[i] = vals[i]
		}
	}

	// Write action entity (12 dims each, starting after self)
	writeAction := func(actIdx int, vals []float32) {
		base := SelfDim + actIdx*ActionDim
		for i := 0; i < ActionDim && i < len(vals); i++ {
			obs[base+i] = vals[i]
		}
	}

	// Self entity (entity 0)
	timeLeft := util.Clamp01((a.DepartAtSec - e.NowSec) / a.DepartAtSec)
	stageNorm := float32(a.Stage) / float32(agent.StageDone)

	// Zone one-hot (3 zones: outside=-1, landside=0, airside=1)
	zOut, z0, z1 := float32(0), float32(0), float32(0)
	switch a.Zone {
	case airport.ZoneOutside:
		zOut = 1
	case airport.ZoneLandside:
		z0 = 1
	case airport.ZoneAirside:
		z1 = 1
	}

	// Local occupancy
	localOcc := util.Clamp01(float32(e.Queues.Occupancy(a.PosNode)) / MaxQueueLenNorm)

	// Weather comfort
	weatherComfort := e.Weather.ComfortScore()

	// Profile features
	introvert := a.Profile.Introvert
	stressProne := a.Profile.StressProne
	patience := a.Profile.Patience

	// Walking state
	walking := float32(0)
	if a.Walking.Active {
		walking = a.Walking.Progress
	}

	// Boarding window status
	boardingOpen := float32(0)
	if e.IsBoardingOpen(a) {
		boardingOpen = 1
	}

	// Time buffer: estimated time to gate vs time remaining
	distToGate := e.Airport.Distance(a.PosNode, a.GateNode)
	if math.IsInf(float64(distToGate), 1) {
		distToGate = e.MaxDist
	}
	etaToGate := distToGate / WalkingSpeedMps
	timeRemaining := a.DepartAtSec - e.NowSec
	timeBuffer := timeRemaining - etaToGate
	// Normalize: positive = have buffer, negative = cutting it close
	// Scale to 30-min boarding window
	bufferNorm := util.Clamp01((timeBuffer + BoardingWindowSec) / (2 * BoardingWindowSec))

	// Queue state for abandonment decisions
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

	writeSelf([]float32{
		// Needs (7)
		a.Needs.Hunger,
		a.Needs.Thirst,
		a.Needs.Pee,
		a.Needs.Poo,
		a.Needs.Tired,
		a.Needs.Social,
		a.Needs.Panic,
		// Stage and time (2)
		stageNorm,
		timeLeft,
		// Zone one-hot (3)
		zOut, z0, z1,
		// Context (5)
		localOcc,
		weatherComfort,
		introvert,
		stressProne,
		patience,
		// State (1)
		walking,
		// Time awareness (2)
		boardingOpen,
		bufferNorm,
		// Queue state (3)
		inQueue,
		queuePos,
		queueWaited,
		// Padding to 24
		0,
	})

	// Action candidate entities (entities 1..ActionCount)
	for actIdx := 0; actIdx < agent.ActionCount; actIdx++ {
		act := agent.Action(actIdx)
		target := e.ChooseTargetForAction(a, act)

		// Distance to target
		d := e.Airport.Distance(a.PosNode, target)
		if math.IsInf(float64(d), 1) {
			d = e.MaxDist
		}
		distNorm := util.Clamp01(d / e.MaxDist)

		// Occupancy at target
		occNorm := float32(0)
		if target >= 0 {
			occNorm = util.Clamp01(float32(e.Queues.Occupancy(target)) / MaxQueueLenNorm)
		}

		// Availability
		avail := float32(0)
		if legal[actIdx] {
			avail = 1
		}

		// Urgency based on relevant need
		urg := e.urgencyForAction(a, act)

		// Stage relevance
		stageRel := float32(1)
		if act != agent.ActProgress {
			if (a.DepartAtSec - e.NowSec) < UrgentDepartureWindow {
				stageRel = 0.2
			}
		}

		// Action type normalized
		typ := float32(actIdx) / float32(agent.ActionCount)

		// Panic penalty for ground actions
		panicPen := act.PanicPenalty()

		// Is ground action
		isGround := float32(0)
		if act.IsGroundAction() {
			isGround = 1
		}

		// Service time normalized
		svcNorm := util.Clamp01(act.ServiceTimeSec() / MaxServiceTimeSec)

		// Food-specific features (only relevant for ActFood)
		foodPrefScore := float32(0)
		foodCuisineNorm := float32(0)
		if act == agent.ActFood && target >= 0 && target < len(e.Airport.Nodes) {
			cuisine := e.Airport.Nodes[target].Cuisine
			if cuisine >= 0 && int(cuisine) < len(a.Profile.FoodPrefs) {
				foodPrefScore = a.Profile.FoodPrefs[cuisine]
				foodCuisineNorm = float32(cuisine) / float32(airport.CuisineCount)
			}
		}

		writeAction(actIdx, []float32{
			distNorm,
			occNorm,
			avail,
			urg,
			timeLeft,
			stageRel,
			typ,
			panicPen,
			isGround,
			svcNorm,
			// Food-specific (2)
			foodPrefScore,
			foodCuisineNorm,
		})
	}

	return obs
}

func (e *Env) urgencyForAction(a *agent.Agent, act agent.Action) float32 {
	switch act {
	case agent.ActFood:
		return a.Needs.Hunger
	case agent.ActDrink:
		return a.Needs.Thirst
	case agent.ActPee, agent.ActPeeOnGround:
		return a.Needs.Pee
	case agent.ActPoo, agent.ActPooOnGround:
		return a.Needs.Poo
	case agent.ActBench, agent.ActSleepOnGround:
		return a.Needs.Tired
	case agent.ActSocial, agent.ActTalkToPassenger:
		return a.Needs.Social
	case agent.ActCalm:
		return a.Needs.Panic
	case agent.ActProgress:
		// Urgency increases as time runs out
		return 1 - util.Clamp01((a.DepartAtSec-e.NowSec)/a.DepartAtSec)
	default:
		return 0
	}
}
