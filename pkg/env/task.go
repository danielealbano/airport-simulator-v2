package env

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// SleepOnGroundEfficiency is the multiplier for rest gain when sleeping on ground vs bench.
const SleepOnGroundEfficiency = 0.7

func (e *Env) updateTask(a *agent.Agent, dt float32) {
	if !a.Task.Active {
		return
	}
	a.Task.RemainSec -= dt
}

func (e *Env) checkFlightMissed(a *agent.Agent) {
	if e.NowSec > a.DepartAtSec && !a.Boarded {
		a.Missed = true
		a.Done = true
	}
}

// StartTask begins a task at the current location.
// Returns false if the task could not be started (e.g., queue is full).
func (e *Env) StartTask(a *agent.Agent, act agent.Action, targetNode int) bool {
	serviceSec := act.ServiceTimeSec()
	var queueWaitSec float32

	// Reset queue tracking
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	if act.RequiresPOI() && targetNode >= 0 {
		node := e.Airport.Nodes[targetNode]
		// Check capacity for POIs (capacity > 0 means there's a limit)
		if node.Capacity > 0 && e.Queues.IsQueueFull(targetNode, node.Capacity) {
			return false // Queue is full, cannot start task
		}
		q := e.Queues.GetOrCreate(targetNode, node.Capacity)
		q.Join(a.ID, e.NowSec)

		// Use action's service time for queue wait calculation (unified)
		waitTime := q.WaitTime(a.ID, serviceSec)
		queueWaitSec = waitTime
		serviceSec += waitTime

		// Track queue membership for abandonment
		a.InQueueNode = targetNode
	}

	// Handle queue for progress actions (checkin, gate, security)
	if act == agent.ActProgress && targetNode >= 0 {
		nodeType := e.Airport.Nodes[targetNode].Type
		if nodeType == airport.NodeCheckin || nodeType == airport.NodeGate ||
			nodeType == airport.NodeSecurityEntry {
			node := e.Airport.Nodes[targetNode]
			q := e.Queues.GetOrCreate(targetNode, node.Capacity)
			q.Join(a.ID, e.NowSec)

			waitTime := q.WaitTime(a.ID, node.BaseServiceSec)
			queueWaitSec = waitTime
			serviceSec += node.BaseServiceSec + waitTime // Include actual service time

			a.InQueueNode = targetNode
		}
	}

	a.Task = agent.Task{
		Active:       true,
		Action:       act,
		TargetNode:   targetNode,
		RemainSec:    serviceSec,
		StartedAtSec: e.NowSec,
		QueueWaitSec: queueWaitSec,
	}
	return true
}

// FinishTask completes a task and applies effects.
func (e *Env) FinishTask(a *agent.Agent, needsCfg config.NeedsCfg) float32 {
	var stageBonus float32

	// Store action info before clearing
	actionForTimeline := a.Task.Action
	startSecForTimeline := a.Task.StartedAtSec
	targetNodeForTimeline := a.Task.TargetNode
	queueWaitForTimeline := a.Task.QueueWaitSec
	duration := e.NowSec - a.Task.StartedAtSec

	// Track action count
	e.Stats.ActionCounts[a.Task.Action.String()]++

	// Track POI usage if this action used a POI
	if a.Task.Action.RequiresPOI() && a.Task.TargetNode >= 0 {
		nodeType := e.Airport.Nodes[a.Task.TargetNode].Type
		e.Stats.POIUsage[nodeType.String()]++
	}

	if a.Task.TargetNode >= 0 {
		if q := e.Queues.Get(a.Task.TargetNode); q != nil {
			q.Leave(a.ID)
		}
	}

	switch a.Task.Action {
	case agent.ActFood:
		a.Needs.Hunger = util.Clamp01(a.Needs.Hunger - needsCfg.EatGain)
		a.Needs.Poo = util.Clamp01(a.Needs.Poo + needsCfg.EatToPooBump)
	case agent.ActDrink:
		a.Needs.Thirst = util.Clamp01(a.Needs.Thirst - needsCfg.DrinkGain)
		a.Needs.Pee = util.Clamp01(a.Needs.Pee + needsCfg.DrinkToPeeBump)
	case agent.ActPee:
		a.Needs.Pee = util.Clamp01(a.Needs.Pee - needsCfg.PeeGain)
	case agent.ActPoo:
		a.Needs.Poo = util.Clamp01(a.Needs.Poo - needsCfg.PooGain)
	case agent.ActPeeOnGround:
		a.Needs.Pee = util.Clamp01(a.Needs.Pee - needsCfg.PeeGain)
		a.Needs.Panic = util.Clamp01(a.Needs.Panic + a.Task.Action.PanicPenalty())
	case agent.ActPooOnGround:
		a.Needs.Poo = util.Clamp01(a.Needs.Poo - needsCfg.PooGain)
		a.Needs.Panic = util.Clamp01(a.Needs.Panic + a.Task.Action.PanicPenalty())
	case agent.ActBench:
		// Proportional rest: gain scales with time actually spent resting
		maxServiceSec := agent.ActBench.ServiceTimeSec()
		actualServiceSec := e.NowSec - a.Task.StartedAtSec
		// Account for queue wait time (only count time at front of queue)
		if a.Task.TargetNode >= 0 {
			if q := e.Queues.Get(a.Task.TargetNode); q != nil {
				node := e.Airport.Nodes[a.Task.TargetNode]
				queueWait := float32(q.Len()) * node.BaseServiceSec
				actualServiceSec = util.Maxf(0, actualServiceSec-queueWait)
			}
		}
		actualServiceSec = util.Minf(actualServiceSec, maxServiceSec)
		proportion := actualServiceSec / maxServiceSec
		a.Needs.Tired = util.Clamp01(a.Needs.Tired - needsCfg.RestGain*proportion)
	case agent.ActSleepOnGround:
		// Proportional rest for sleep on ground (less effective than bench)
		maxServiceSec := agent.ActSleepOnGround.ServiceTimeSec()
		actualServiceSec := util.Minf(e.NowSec-a.Task.StartedAtSec, maxServiceSec)
		proportion := actualServiceSec / maxServiceSec
		a.Needs.Tired = util.Clamp01(a.Needs.Tired - needsCfg.RestGain*SleepOnGroundEfficiency*proportion)
		a.Needs.Panic = util.Clamp01(a.Needs.Panic + a.Task.Action.PanicPenalty())
	case agent.ActSocial, agent.ActTalkToPassenger:
		a.Needs.Social = util.Clamp01(a.Needs.Social - needsCfg.SocialGain)
	case agent.ActCalm:
		a.Needs.Panic = util.Clamp01(a.Needs.Panic - needsCfg.CalmGain)
	case agent.ActSmoke:
		a.Needs.Smoke = util.Clamp01(a.Needs.Smoke - needsCfg.SmokeGain)
	}

	// Only check stage progress for PROGRESS actions
	// Other actions (TalkToPassenger, Wait, etc.) should not advance stage
	// even if agent happens to be at a stage-relevant node
	if a.Task.Action == agent.ActProgress && a.Task.TargetNode >= 0 {
		stageBonus = e.checkStageProgress(a, a.Task.TargetNode)
	}

	// Record timeline entry with needs snapshot after effects applied
	a.Timeline = append(a.Timeline, agent.TimelineEntry{
		Action:       actionForTimeline,
		StartSec:     startSecForTimeline,
		DurationSec:  duration,
		QueueWaitSec: queueWaitForTimeline,
		TargetNode:   targetNodeForTimeline,
		NeedsAfter:   a.Needs,  // Capture needs after action effects
		ScoreAfter:   a.Score,  // Capture score after action
		StageAfter:   a.Stage,  // Capture stage after action (shows progress)
	})

	// Clear queue tracking
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	a.Task = agent.Task{}
	return stageBonus
}

func (e *Env) checkStageProgress(a *agent.Agent, nodeID int) float32 {
	nType := e.Airport.Nodes[nodeID].Type
	prevStage := a.Stage

	switch a.Stage {
	case agent.StageToEntrance:
		if nType == airport.NodeEntrance {
			a.Stage = agent.StageToCheckin
		}
	case agent.StageToCheckin:
		if nType == airport.NodeCheckin {
			a.Stage = agent.StageToSecurity
		}
	case agent.StageToSecurity:
		if nType == airport.NodeSecurityEntry {
			exit := e.Airport.NearestNodeOfType(nodeID, airport.ZoneAirside, airport.NodeSecurityExit)
			// Only advance stage if teleport succeeds - prevents agent from being
			// in StageToGate while still physically in landside
			if exit >= 0 {
				a.PosNode = exit
				a.Zone = airport.ZoneAirside
				a.Stage = agent.StageToGate
			}
			// If exit < 0, agent stays at security entry, stage unchanged
		}
	case agent.StageToGate:
		if nType == airport.NodeGate {
			// Boarding gate check: can only board within 30 min of departure
			// Also prevent boarding if any need is at 100% (must address needs first)
			if e.NowSec >= a.DepartAtSec-BoardingWindowSec && !a.HasCriticalNeed() {
				a.Stage = agent.StageDone
				a.Boarded = true
				a.BoardedAtSec = e.NowSec
				a.Done = true
			}
			// else: agent waits at gate, can do other actions nearby
		}
	}

	if a.Stage != prevStage {
		return 1.0
	}
	return 0
}

