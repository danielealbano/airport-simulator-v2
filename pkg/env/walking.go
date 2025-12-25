package env

import (
	"fmt"
	"math"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// StartWalkingWithPending begins walking to a destination with a pending action to execute on arrival.
// The task (and queue join) is deferred until the agent physically arrives at the destination.
// In grid mode, walks one cell at a time (agent can reconsider at each waypoint).
func (e *Env) StartWalkingWithPending(a *agent.Agent, toNode int, act agent.Action) {
	// Check if continuing to same destination (agent chose same action again)
	if a.IntendedDestination == toNode && toNode != -1 && toNode != a.PosNode {
		// Same destination - continue walking without re-pathfinding
		e.continueWalking(a, toNode, act)
		return
	}

	// New destination - compute fresh path
	a.IntendedDestination = toNode
	a.IntendedAction = act

	// Capture intent context: distance and queue length when decision was made
	d := e.distance(a.PosNode, toNode)
	if math.IsInf(float64(d), 1) {
		d = e.MaxDist
	}
	a.IntendedDistance = util.Clamp01(d / e.MaxDist)

	queueLen := float32(0)
	if toNode >= 0 {
		queueLen = float32(e.Queues.Occupancy(toNode))
	}
	a.IntendedQueueLen = util.Clamp01(queueLen / MaxQueueLenNorm)

	e.StartWalking(a, toNode)
	if a.Walking.Active {
		a.Walking.PendingAction = act
		a.Walking.PendingTarget = toNode
		// Record walking event for timeline visualization
		a.WalkingEvents = append(a.WalkingEvents, agent.WalkingEvent{
			Action:     act,
			TargetNode: toNode,
			StartSec:   e.NowSec,
			EndSec:     0, // Will be set when walk ends
			NeedsAt:    a.Needs,
		})
		a.LogDebug(e.NowSec, fmt.Sprintf("walk started: %s → node %d (dist %.1fm)", act.String(), toNode, a.Walking.TotalDist))
	} else {
		a.LogDebug(e.NowSec, fmt.Sprintf("walk FAILED to start: %s → node %d (unreachable/no path)", act.String(), toNode))
		// Clear intended destination and context on failure
		a.IntendedDestination = -1
		a.IntendedAction = agent.ActNone
		a.IntendedDistance = 0
		a.IntendedQueueLen = 0
	}
}

// continueWalking resumes walking to the same destination from current position.
// Used when agent chooses the same action/destination at a waypoint decision point.
func (e *Env) continueWalking(a *agent.Agent, toNode int, act agent.Action) {
	// Already at destination?
	if a.PosNode == toNode {
		return
	}

	// Get path from current position to destination
	var path []int
	var totalDist float32

	if e.PathCache != nil {
		path = e.PathCache.GetOrCompute(a.PosNode, toNode)
		if path == nil || len(path) < 1 {
			a.LogDebug(e.NowSec, fmt.Sprintf("continue walk FAILED: no path from %d to %d", a.PosNode, toNode))
			a.IntendedDestination = -1
			a.IntendedAction = agent.ActNone
			a.IntendedDistance = 0
			a.IntendedQueueLen = 0
			return
		}
		totalDist = e.PathCache.Distance(a.PosNode, toNode)
	} else if e.Airport.Dist != nil {
		// KNN mode: use precomputed distances and compute path via Dijkstra
		totalDist = e.Airport.Distance(a.PosNode, toNode)
		if math.IsInf(float64(totalDist), 1) {
			a.LogDebug(e.NowSec, fmt.Sprintf("continue walk FAILED: unreachable from %d to %d", a.PosNode, toNode))
			a.IntendedDestination = -1
			a.IntendedAction = agent.ActNone
			a.IntendedDistance = 0
			a.IntendedQueueLen = 0
			return
		}
		if e.WalkPath {
			path = e.Airport.ShortestPath(a.PosNode, toNode)
			if path == nil || len(path) < 2 {
				a.LogDebug(e.NowSec, fmt.Sprintf("continue walk FAILED: no path from %d to %d", a.PosNode, toNode))
				a.IntendedDestination = -1
				a.IntendedAction = agent.ActNone
				a.IntendedDistance = 0
				a.IntendedQueueLen = 0
				return
			}
		}
	} else if e.Grid != nil {
		totalDist = e.Grid.ManhattanDistance(a.PosNode, toNode)
		path = nil // Will use direct mode
	} else {
		totalDist = e.Airport.Distance(a.PosNode, toNode)
		if math.IsInf(float64(totalDist), 1) {
			return
		}
	}

	if path != nil && len(path) > 1 {
		// Path mode: walk one segment at a time
		segLen := e.segmentDist(path[0], path[1])
		a.Walking = agent.WalkState{
			Active:        true,
			Path:          path,
			PathIdx:       0,
			FromNode:      path[0],
			ToNode:        path[1],
			Progress:      0,
			TotalDist:     totalDist,
			SegmentLen:    segLen,
			PendingAction: act,
			PendingTarget: toNode,
		}
	} else {
		// Direct mode
		a.Walking = agent.WalkState{
			Active:        true,
			FromNode:      a.PosNode,
			ToNode:        toNode,
			Progress:      0,
			TotalDist:     totalDist,
			PendingAction: act,
			PendingTarget: toNode,
		}
	}

	a.LogDebug(e.NowSec, fmt.Sprintf("walk continued: %s → node %d (remaining %.1fm)", act.String(), toNode, totalDist))
}

// StartWalking begins walking to a destination.
// In grid mode with PathCache, walks segment by segment for waypoint-by-waypoint decisions.
func (e *Env) StartWalking(a *agent.Agent, toNode int) {
	// Get path using PathCache if available
	var path []int
	var totalDist float32

	if e.PathCache != nil {
		path = e.PathCache.GetOrCompute(a.PosNode, toNode)
		if path == nil || len(path) < 1 {
			return // Unreachable
		}
		totalDist = e.PathCache.Distance(a.PosNode, toNode)
	} else if e.Airport.Dist != nil {
		// Legacy: use precomputed distances
		totalDist = e.Airport.Distance(a.PosNode, toNode)
		if math.IsInf(float64(totalDist), 1) {
		return // Unreachable
	}

	if e.WalkPath {
			path = e.Airport.ShortestPath(a.PosNode, toNode)
		if path == nil || len(path) < 2 {
			return // No valid path
		}
		}
	} else if e.Grid != nil {
		// Estimate distance from grid
		totalDist = e.Grid.ManhattanDistance(a.PosNode, toNode)
	} else {
		// Fallback: use Euclidean distance between node coordinates
		totalDist = e.Airport.Distance(a.PosNode, toNode)
		if math.IsInf(float64(totalDist), 1) {
			return // Unreachable
		}
	}

	// Already at destination
	if a.PosNode == toNode {
		return
	}

	if path != nil && len(path) > 1 {
		// Path mode: walk segment-by-segment through waypoints
		segLen := e.segmentDist(path[0], path[1])

		a.Walking = agent.WalkState{
			Active:        true,
			Path:          path,
			PathIdx:       0,
			FromNode:      path[0],
			ToNode:        path[1],
			Progress:      0,
			TotalDist:     totalDist,
			SegmentLen:    segLen,
			PendingAction: agent.ActNone,
		}
	} else {
		// Direct mode: single segment from start to end
		a.Walking = agent.WalkState{
			Active:        true,
			FromNode:      a.PosNode,
			ToNode:        toNode,
			Progress:      0,
			TotalDist:     totalDist,
			PendingAction: agent.ActNone,
		}
	}
}

func (e *Env) updateWalking(a *agent.Agent, dt float32) {
	if !a.Walking.Active {
		return
	}

	speed := WalkingSpeedMps * a.AgeModifierWalkSpeed() // m/s base walking speed adjusted for age
	speed *= 1 - a.Needs.Tired*0.3

	a.Walking.ElapsedSec += dt
	traveled := speed * dt

	// Path mode: walk segment-by-segment through waypoints
	if len(a.Walking.Path) > 1 {
		// Progress on current segment
		if a.Walking.SegmentLen > 0 {
			a.Walking.Progress += traveled / a.Walking.SegmentLen
		} else {
			a.Walking.Progress = 1.0
		}

		// Check if we've completed the current segment
		if a.Walking.Progress >= 1.0 {
			// Arrived at next node in path
			nextNode := a.Walking.Path[a.Walking.PathIdx+1]
			destZone := e.Airport.Nodes[nextNode].Zone

			// GUARD: Post-security agents cannot walk to landside
			if a.Stage >= agent.StageToGate && destZone == airport.ZoneLandside {
				e.finishWalking(a, false) // Aborted, don't trigger pending task
				return
			}

			a.PosNode = nextNode
			a.Zone = destZone
			a.Walking.PathIdx++

			// Check if we've reached the final destination
			if a.Walking.PathIdx >= len(a.Walking.Path)-1 {
				e.finishWalking(a, true) // Arrived at final destination, trigger pending task
				return
			}

			// Intermediate waypoint behavior
			if e.WaypointDecisions {
				// STOP at waypoint - let agent reconsider at next decision point
				a.Walking = agent.WalkState{}
				a.LogDebug(e.NowSec, fmt.Sprintf("waypoint reached: node %d (decision point) | score=%.2f | H=%.0f%% T=%.0f%% P=%.0f%% Po=%.0f%% Ti=%.0f%% S=%.0f%% Pa=%.0f%%",
					nextNode, a.Score,
					a.Needs.Hunger*100, a.Needs.Thirst*100, a.Needs.Pee*100,
					a.Needs.Poo*100, a.Needs.Tired*100, a.Needs.Social*100, a.Needs.Panic*100))
			} else {
				// Continue walking to next segment without stopping
				nextNextNode := a.Walking.Path[a.Walking.PathIdx+1]
				a.Walking.FromNode = nextNode
				a.Walking.ToNode = nextNextNode
				a.Walking.Progress = 0
				a.Walking.SegmentLen = e.segmentDist(nextNode, nextNextNode)
			}
		}
	} else {
		// Direct mode: single segment from start to end
		if a.Walking.TotalDist > 0 {
			a.Walking.Progress += traveled / a.Walking.TotalDist
		} else {
			a.Walking.Progress = 1.0
		}

		if a.Walking.Progress >= 1.0 {
			destZone := e.Airport.Nodes[a.Walking.ToNode].Zone

			// GUARD: Post-security agents cannot walk to landside
			if a.Stage >= agent.StageToGate && destZone == airport.ZoneLandside {
				e.finishWalking(a, false) // Aborted, don't trigger pending task
				return
			}

			a.PosNode = a.Walking.ToNode
			a.Zone = destZone
			e.finishWalking(a, true) // Arrived, trigger pending task
		}
	}
}

// finishWalking clears walking state and triggers pending task if arrived successfully.
// Called when agent reaches final destination OR when walk is aborted.
func (e *Env) finishWalking(a *agent.Agent, triggerPending bool) {
	// Reset destination change counter - agent reached waypoint (or was blocked)
	a.ConsecutiveDestChange = 0

	pendingAction := a.Walking.PendingAction
	pendingTarget := a.Walking.PendingTarget

	// Update the most recent walking event's end time
	if len(a.WalkingEvents) > 0 {
		a.WalkingEvents[len(a.WalkingEvents)-1].EndSec = e.NowSec
	}

	a.Walking = agent.WalkState{}

	// Clear intended destination and context - agent has arrived or aborted
	a.IntendedDestination = -1
	a.IntendedAction = agent.ActNone
	a.IntendedDistance = 0
	a.IntendedQueueLen = 0

	// Start pending task now that agent has arrived
	if triggerPending && pendingAction != agent.ActNone {
		a.LogDebug(e.NowSec, fmt.Sprintf("walk done: arrived at node %d for %s", pendingTarget, pendingAction.String()))
		// If task fails (e.g., queue became full while walking), fall back to waiting
		if !e.StartTask(a, pendingAction, pendingTarget) {
			a.LogDebug(e.NowSec, fmt.Sprintf("⚠ %s@%d FAILED (queue full?) → fallback to WAIT", pendingAction.String(), pendingTarget))
			// Record incomplete event for queue full
			a.IncompleteEvents = append(a.IncompleteEvents, agent.IncompleteEvent{
				Action:     pendingAction,
				TargetNode: pendingTarget,
				AtSec:      e.NowSec,
				WaitedSec:  0, // Didn't wait at all
				Reason:     agent.ReasonQueueFull,
				NeedsAt:    a.Needs,
				ScoreAfter: a.Score,
			})
			e.StartTask(a, agent.ActWait, a.PosNode)
		} else {
			a.LogDebug(e.NowSec, fmt.Sprintf("task started: %s@%d", pendingAction.String(), pendingTarget))
		}
	} else if !triggerPending {
		a.LogDebug(e.NowSec, "walk ABORTED (zone guard)")
	} else {
		a.LogDebug(e.NowSec, "walk done but NO pending action!")
	}
}

// segmentDist returns the distance between two adjacent nodes.
func (e *Env) segmentDist(from, to int) float32 {
	// Check adjacency list first
	for _, edge := range e.Airport.Adj[from] {
		if edge.To == to {
			return edge.Length
		}
	}
	// Fallback to euclidean if edge not found
	n1, n2 := e.Airport.Nodes[from], e.Airport.Nodes[to]
	dx, dy := n2.X-n1.X, n2.Y-n1.Y
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}
