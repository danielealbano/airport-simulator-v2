package env

import (
	"math"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// Visibility thresholds (in hops/cells)
const (
	HopsQueueVisible = 30 // ~15-20m: can see queue length
	HopsFullInfo     = 10 // ~5-7m: service time, total time visible
)

// POIVisibility represents how much information is available about a POI.
type POIVisibility int

const (
	VisibilityFar   POIVisibility = iota // Only distance known
	VisibilityQueue                      // +queue length visible
	VisibilityFull                       // +service time, total time
)

// Observation dimensions
const (
	SelfDim   = 37                                    // Dimensions for self entity (includes intent context + consecutive waits)
	ActionDim = 8                                     // Dimensions per action entity (+1 for visibility level)
	ObsSize   = SelfDim + agent.ActionCount*ActionDim // Total: 37 + 30*8 = 277
)

// Observation normalization constants
const (
	WalkingSpeedMps       = 1.2   // Average walking speed in meters per second
	MaxQueueLenNorm       = 10.0  // Maximum queue length for normalization
	MaxQueueWaitSec       = 300.0 // Maximum queue wait time (5 minutes) for normalization
	MaxServiceTimeSec     = 300.0 // Maximum service time (5 minutes) for normalization
	MaxTempDeviation      = 10.0  // Maximum temperature deviation for normalization
	MaxConsecutiveWaits   = 10.0  // Maximum consecutive waits for normalization
)

// Observe generates the observation vector for an agent.
func (e *Env) Observe(a *agent.Agent, legal []bool) []float32 {
	obs := make([]float32, ObsSize)

	// Write self entity (36 dims at start)
	writeSelf := func(vals []float32) {
		for i := 0; i < SelfDim && i < len(vals); i++ {
			obs[i] = vals[i]
		}
	}

	// Write action entity (8 dims each, starting after self)
	writeAction := func(actIdx int, vals []float32) {
		base := SelfDim + actIdx*ActionDim
		for i := 0; i < ActionDim && i < len(vals); i++ {
			obs[base+i] = vals[i]
		}
	}

	// === Self entity features (36 dims) ===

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

	// Context (7): walking, boarding_open, in_queue, queue_pos, queue_waited, smoker_level, consecutive_waits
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
	consecutiveWaitsNorm := util.Clamp01(float32(a.ConsecutiveWaits) / MaxConsecutiveWaits)

	// Buffer (4): time_buffer, local_occupancy, current_temp, comfort_deviation
	distToGate := e.distance(a.PosNode, a.GateNode)
	if math.IsInf(float64(distToGate), 1) {
		distToGate = e.MaxDist
	}
	etaToGate := distToGate / WalkingSpeedMps
	timeRemaining := a.DepartAtSec - e.NowSec
	timeBuffer := timeRemaining - etaToGate
	bufferNorm := util.Clamp01((timeBuffer + BoardingWindowSec) / (2 * BoardingWindowSec))
	localOcc := util.Clamp01(float32(e.Queues.Occupancy(a.PosNode)) / MaxQueueLenNorm)

	// Thermal features
	currentTemp := e.getTemperature(a.PosNode)
	comfortTemp := a.Profile.ComfortTemp
	if comfortTemp == 0 {
		comfortTemp = 21.0 // Default comfort temp
	}
	tempDeviation := currentTemp - comfortTemp
	tempDeviationNorm := util.Clamp01((tempDeviation + MaxTempDeviation) / (2 * MaxTempDeviation))
	thermalDiscomfort := util.Clamp01(util.Abs(tempDeviation) / MaxTempDeviation * a.Profile.ThermalSensitivity)

	// Intent context (4 dims): previous action, stored distance, stored queue len, is_continuing
	prevActionNorm := float32(0)
	if a.IntendedAction != agent.ActNone {
		prevActionNorm = float32(a.IntendedAction) / float32(agent.ActionCount-1)
	}
	prevDistNorm := a.IntendedDistance   // Already normalized when stored
	prevQueueNorm := a.IntendedQueueLen  // Already normalized when stored
	isContinuing := float32(0)
	if a.Walking.Active && a.IntendedDestination >= 0 {
		isContinuing = 1
	}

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
		// Context (7)
		walking,
		boardingOpen,
		inQueue,
		queuePos,
		queueWaited,
		smokerLevel,
		consecutiveWaitsNorm,
		// Buffer + Thermal (4)
		bufferNorm,
		localOcc,
		tempDeviationNorm,
		thermalDiscomfort,
		// Intent context (4)
		prevActionNorm,
		prevDistNorm,
		prevQueueNorm,
		isContinuing,
	})

	// === Action candidate entities (30 actions × 8 dims each) ===
	for actIdx := 0; actIdx < agent.ActionCount; actIdx++ {
		act := agent.Action(actIdx)
		target := e.ChooseTargetForAction(a, act)

		// Calculate visibility based on hops distance
		visibility := e.getVisibility(a.PosNode, target)

		// 1. Distance - normalized distance to target (always known)
		d := e.distance(a.PosNode, target)
		if math.IsInf(float64(d), 1) {
			d = e.MaxDist
		}
		distNorm := util.Clamp01(d / e.MaxDist)

		// 2. Queue length - only visible within HopsQueueVisible
		queueLenNorm := float32(0)
		if visibility >= VisibilityQueue && target >= 0 {
			queueLen := float32(e.Queues.Occupancy(target))
			queueLenNorm = util.Clamp01(queueLen / MaxQueueLenNorm)
		}

		// 3. Service time - only visible within HopsFullInfo
		serviceTimeNorm := float32(0)
		if visibility >= VisibilityFull {
		serviceTime := act.ServiceTimeSec()
		if target >= 0 && target < len(e.Airport.Nodes) {
			node := e.Airport.Nodes[target]
			if node.BaseServiceSec > 0 {
				serviceTime = node.BaseServiceSec
			}
		}
			serviceTimeNorm = util.Clamp01(serviceTime / MaxServiceTimeSec)
		}

		// 4. Total time - only visible within HopsFullInfo
		totalTimeNorm := float32(0)
		if visibility >= VisibilityFull && target >= 0 {
		walkTime := d / WalkingSpeedMps
			queueLen := float32(e.Queues.Occupancy(target))
		queueWaitTime := queueLen * 30.0 // ~30s per person in queue
			serviceTime := act.ServiceTimeSec()
			if target < len(e.Airport.Nodes) && e.Airport.Nodes[target].BaseServiceSec > 0 {
				serviceTime = e.Airport.Nodes[target].BaseServiceSec
			}
		totalTime := walkTime + queueWaitTime + serviceTime
			totalTimeNorm = util.Clamp01(totalTime / (5 * 60))
		}

		// 5. Is legal
		isLegal := float32(0)
		if legal[actIdx] {
			isLegal = 1
		}

		// 6. Need urgency - urgency of need this action addresses
		needUrgency := e.urgencyForAction(a, act)

		// 7. Visibility level (0=far, 0.5=queue, 1=full)
		visibilityLevel := float32(visibility) / 2.0

		// 8. Target temperature (normalized deviation from comfort, if visible)
		targetTempNorm := float32(0.5) // Neutral if not visible
		if visibility >= VisibilityQueue && target >= 0 {
			targetTemp := e.getTemperature(target)
			targetTempDev := targetTemp - comfortTemp
			targetTempNorm = util.Clamp01((targetTempDev + MaxTempDeviation) / (2 * MaxTempDeviation))
		}

		writeAction(actIdx, []float32{
			distNorm,
			queueLenNorm,
			serviceTimeNorm,
			totalTimeNorm,
			isLegal,
			needUrgency,
			visibilityLevel,
			targetTempNorm,
		})
	}

	return obs
}

// getVisibility returns the visibility level for a target POI based on distance.
func (e *Env) getVisibility(fromNode, toNode int) POIVisibility {
	if e.Grid == nil {
		// Fallback: full visibility if no grid (old behavior)
		return VisibilityFull
	}

	hops := e.Grid.HopsDistance(fromNode, toNode)

	if hops <= HopsFullInfo {
		return VisibilityFull
	}
	if hops <= HopsQueueVisible {
		return VisibilityQueue
	}
	return VisibilityFar
}

// getTemperature returns the temperature at a node.
// Uses world coordinates from the node to lookup temperature in the grid.
// This works for both grid mode (where nodeID = cellID) and KNN mode (where nodeID is sequential).
func (e *Env) getTemperature(nodeID int) float32 {
	if e.Grid == nil || nodeID < 0 || nodeID >= len(e.Airport.Nodes) {
		return 21.0 // Default comfortable temp if no grid or invalid node
	}
	node := e.Airport.Nodes[nodeID]
	return e.Grid.GetTemperatureAtWorld(node.X, node.Y)
}

// distance returns the distance between two nodes using PathCache if available.
func (e *Env) distance(from, to int) float32 {
	if e.PathCache != nil {
		return e.PathCache.Distance(from, to)
	}
	// Fallback to precomputed distances
	if e.Airport.Dist != nil {
		return e.Airport.Distance(from, to)
	}
	// Last resort: estimate using grid
	if e.Grid != nil {
		return e.Grid.ManhattanDistance(from, to)
	}
	return float32(math.Inf(1))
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
