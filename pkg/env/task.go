package env

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

func (e *Env) updateTask(a *agent.Agent, dt float32) {
	if !a.Task.Active {
		return
	}
	a.Task.RemainSec -= dt
}

func (e *Env) checkFlightMissed(a *agent.Agent) {
	// NOTE: This function is now disabled. Miss penalties are applied uniformly
	// at episode end by training loop's finalizeEpisode() based on phase goals.
	// This avoids mid-episode Done marking which would bypass penalty application.
	//
	// For gate/full phases, agents who don't board in time will be caught by
	// finalizeEpisode and receive the miss penalty there.
}

// StartTask begins a task at the current location.
// Returns false if the task could not be started (e.g., queue is full).
func (e *Env) StartTask(a *agent.Agent, act agent.Action, targetNode int) bool {
	serviceSec := act.ServiceTimeSec()
	var queueWaitSec float32

	// Reset queue tracking
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	// Unified queue handling using node type
	// ActWait should never join queues - it's just waiting in place
	if targetNode >= 0 && act != agent.ActWait {
		node := e.Airport.Nodes[targetNode]
		if node.Type.HasQueue() {
			// Check capacity for nodes with limits (POIs)
			if node.Type.HasCapacityLimit() && e.Queues.IsQueueFull(targetNode, node.Capacity) {
				return false // Queue is full, cannot start task
			}

			q := e.Queues.GetOrCreate(targetNode, node.Capacity)
			q.Join(a.ID, e.NowSec)

			// Determine service time: use node's BaseServiceSec for stage actions, action's for POIs
			nodeServiceSec := node.BaseServiceSec
			if nodeServiceSec == 0 {
				nodeServiceSec = serviceSec // Fall back to action's service time
			}

			waitTime := q.WaitTime(a.ID, nodeServiceSec)
			queueWaitSec = waitTime
			serviceSec = nodeServiceSec + waitTime

			// Track queue membership for abandonment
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
		ScoreAtStart: a.Score, // Capture for timeline
		NeedsAtStart: a.Needs, // Capture for timeline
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
	scoreBeforeTimeline := a.Task.ScoreAtStart
	needsBeforeTimeline := a.Task.NeedsAtStart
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

	// Record action in history for temporal awareness
	a.History.RecordAction(a.Task.Action, e.NowSec)

	// Handle choice actions via base action
	baseAct := a.Task.Action.BaseAction()
	switch baseAct {
	case agent.ActFood_0:
		a.Needs.Hunger = util.Clamp01(a.Needs.Hunger - needsCfg.EatGain)
		a.Needs.Poo = util.Clamp01(a.Needs.Poo + needsCfg.EatToPooBump)
	case agent.ActDrink_0:
		a.Needs.Thirst = util.Clamp01(a.Needs.Thirst - needsCfg.DrinkGain)
		a.Needs.Pee = util.Clamp01(a.Needs.Pee + needsCfg.DrinkToPeeBump)
	case agent.ActPee_0:
		a.Needs.Pee = util.Clamp01(a.Needs.Pee - needsCfg.PeeGain)
	case agent.ActPoo_0:
		a.Needs.Poo = util.Clamp01(a.Needs.Poo - needsCfg.PooGain)
	case agent.ActBench_0:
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
	case agent.ActSocial_0:
		a.Needs.Social = util.Clamp01(a.Needs.Social - needsCfg.SocialGain)
	case agent.ActCalm_0:
		a.Needs.Panic = util.Clamp01(a.Needs.Panic - needsCfg.CalmGain)
	case agent.ActSmoke_0:
		a.Needs.Smoke = util.Clamp01(a.Needs.Smoke - needsCfg.SmokeGain)
	}

	// Handle fixed actions
	switch a.Task.Action {
	case agent.ActTalkToPassenger:
		a.Needs.Social = util.Clamp01(a.Needs.Social - needsCfg.SocialGain)
	case agent.ActEnterAirport:
		if a.Stage == agent.StageToEntrance {
			a.Stage = agent.StageToCheckin
			stageBonus = 1.0
		}
	case agent.ActCheckin:
		if a.Stage == agent.StageToCheckin {
			a.Stage = agent.StageToSecurity
			stageBonus = 1.0
		}
	case agent.ActSecurityEntry:
		if a.Stage == agent.StageToSecurity {
			// Teleport to security exit
			exit := e.Airport.NearestNodeOfType(a.Task.TargetNode, airport.ZoneAirside, airport.NodeSecurityExit)
			if exit >= 0 {
				a.PosNode = exit
				a.Zone = airport.ZoneAirside
				a.Stage = agent.StageToGate
				stageBonus = 1.0
			}
		}
	case agent.ActBoard:
		if a.Stage == agent.StageToGate {
			// Boarding succeeds - LegalActions already checked boarding window and critical needs
			a.Stage = agent.StageDone
			a.Boarded = true
			a.BoardedAtSec = e.NowSec
			a.Done = true
			stageBonus = 1.0
		}
	}

	// Record timeline entry with needs snapshot before and after effects applied
	a.Timeline = append(a.Timeline, agent.TimelineEntry{
		Action:       actionForTimeline,
		StartSec:     startSecForTimeline,
		DurationSec:  duration,
		QueueWaitSec: queueWaitForTimeline,
		TargetNode:   targetNodeForTimeline,
		NeedsBefore:  needsBeforeTimeline, // Capture needs when action started
		NeedsAfter:   a.Needs,             // Capture needs after action effects
		ScoreBefore:  scoreBeforeTimeline, // Capture score when action started
		ScoreAfter:   a.Score,             // Capture score after action (will be updated by training loop)
		StageAfter:   a.Stage,             // Capture stage after action (shows progress)
	})

	// Clear queue tracking
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	a.Task = agent.Task{}
	return stageBonus
}
