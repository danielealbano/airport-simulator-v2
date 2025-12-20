package env

import (
	"fmt"
	"math"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
)

// StartWalkingWithPending begins walking to a destination with a pending action to execute on arrival.
// The task (and queue join) is deferred until the agent physically arrives at the destination.
// In grid mode, walks one hop at a time (agent decides at each waypoint).
func (e *Env) StartWalkingWithPending(a *agent.Agent, toNode int, act agent.Action) {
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
	}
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

		// Move to next segment when current is done
		for a.Walking.Progress >= 1.0 && a.Walking.PathIdx < len(a.Walking.Path)-1 {
			// Calculate overflow distance before moving to next segment
			overflowProgress := a.Walking.Progress - 1.0
			oldSegmentLen := a.Walking.SegmentLen
			overflowDist := overflowProgress * oldSegmentLen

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
				e.finishWalking(a, true) // Arrived, trigger pending task
				return
			}

			// Setup next segment
			fromNode := a.Walking.Path[a.Walking.PathIdx]
			toNode := a.Walking.Path[a.Walking.PathIdx+1]
			a.Walking.FromNode = fromNode
			a.Walking.ToNode = toNode
			a.Walking.SegmentLen = e.segmentDist(fromNode, toNode)

			// Convert overflow distance to progress on new segment
			if a.Walking.SegmentLen > 0 {
				a.Walking.Progress = overflowDist / a.Walking.SegmentLen
			} else {
				a.Walking.Progress = 1.0 // Zero-length segment, skip it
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
func (e *Env) finishWalking(a *agent.Agent, triggerPending bool) {
	pendingAction := a.Walking.PendingAction
	pendingTarget := a.Walking.PendingTarget

	// Update the most recent walking event's end time
	if len(a.WalkingEvents) > 0 {
		a.WalkingEvents[len(a.WalkingEvents)-1].EndSec = e.NowSec
	}

	a.Walking = agent.WalkState{}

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
