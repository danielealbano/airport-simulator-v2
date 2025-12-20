package env

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

// CanAbandonQueue returns true if the agent can abandon their current queue.
// Security queues cannot be abandoned.
// Cannot abandon once service has started (at front of queue).
func (e *Env) CanAbandonQueue(a *agent.Agent) bool {
	if !a.IsInQueue() {
		return false
	}
	// Security queue cannot be abandoned - check by action type
	if a.Task.Action == agent.ActSecurityEntry {
		return false
	}
	// Cannot abandon once at front (being served)
	if q := e.Queues.Get(a.InQueueNode); q != nil {
		if q.IsAtFront(a.ID) {
			return false
		}
	}
	return true
}

// AbandonQueue removes the agent from their current queue and returns the penalty.
func (e *Env) AbandonQueue(a *agent.Agent, rewCfg config.RewardCfg) float32 {
	if !a.IsInQueue() {
		return 0
	}

	// Track queue abandonment
	e.Stats.QueueAbandons++

	nodeID := a.InQueueNode
	node := e.Airport.Nodes[nodeID]

	// Record incomplete event before clearing task
	waitedSec := e.NowSec - a.Task.StartedAtSec
	a.IncompleteEvents = append(a.IncompleteEvents, agent.IncompleteEvent{
		Action:     a.Task.Action,
		TargetNode: nodeID,
		AtSec:      e.NowSec,
		WaitedSec:  waitedSec,
		Reason:     agent.ReasonAbandoned,
	})

	// Remove from queue
	if q := e.Queues.Get(nodeID); q != nil {
		q.Leave(a.ID)
	}

	// Clear task and queue state
	a.Task = agent.Task{}
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	// Return appropriate penalty based on node type
	switch node.Type {
	case airport.NodeCheckin:
		return rewCfg.QueueAbandonCheckin
	case airport.NodeGate:
		return rewCfg.QueueAbandonGate
	default:
		return rewCfg.QueueAbandonPOI
	}
}

// QueueWaitedSec returns how long the agent has been waiting in their current queue.
func (e *Env) QueueWaitedSec(a *agent.Agent) float32 {
	if !a.IsInQueue() {
		return 0
	}
	return e.NowSec - a.Task.StartedAtSec
}

// QueuePosition returns the agent's position in their current queue (0 = front).
// Returns -1 if not in a queue.
func (e *Env) QueuePosition(a *agent.Agent) int {
	if !a.IsInQueue() {
		return -1
	}
	if q := e.Queues.Get(a.InQueueNode); q != nil {
		return q.Position(a.ID)
	}
	return -1
}

