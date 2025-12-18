package env

import (
	"math"

	"github.com/danielealbano/airport-simulator/pkg/agent"
)

// Observation dimensions
const (
	EntCount = 1 + agent.ActionCount // Self + action candidates
	EntDim   = 24                    // Dimensions per entity
	ObsSize  = EntCount * EntDim    // Total observation size
)

// Observe generates the observation vector for an agent.
func (e *Env) Observe(a *agent.Agent, legal []bool) []float32 {
	obs := make([]float32, ObsSize)

	writeEnt := func(ent int, vals []float32) {
		base := ent * EntDim
		for i := 0; i < EntDim && i < len(vals); i++ {
			obs[base+i] = vals[i]
		}
	}

	// Self entity (entity 0)
	timeLeft := clamp01((a.DepartAtSec - e.NowSec) / a.DepartAtSec)
	stageNorm := float32(a.Stage) / float32(agent.StageDone)

	// Zone one-hot
	z0, z1, z2 := float32(0), float32(0), float32(0)
	switch a.Zone {
	case 0:
		z0 = 1
	case 1:
		z1 = 1
	case 2:
		z2 = 1
	}

	// Local occupancy
	localOcc := clamp01(float32(e.Queues.Occupancy(a.PosNode)) / 10.0)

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

	writeEnt(0, []float32{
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
		z0, z1, z2,
		// Context (5)
		localOcc,
		weatherComfort,
		introvert,
		stressProne,
		patience,
		// State (1)
		walking,
		// Padding (5)
		0, 0, 0, 0, 0,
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
		distNorm := clamp01(d / e.MaxDist)

		// Occupancy at target
		occNorm := float32(0)
		if target >= 0 {
			occNorm = clamp01(float32(e.Queues.Occupancy(target)) / 10.0)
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
			if (a.DepartAtSec - e.NowSec) < 10*60 { // Within 10 min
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
		svcNorm := clamp01(act.ServiceTimeSec() / 180.0)

		writeEnt(1+actIdx, []float32{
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
			// Padding (14)
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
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
		return 1 - clamp01((a.DepartAtSec-e.NowSec)/a.DepartAtSec)
	default:
		return 0
	}
}

