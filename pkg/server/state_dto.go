package server

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/env"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// BuildPositionUpdateDTO creates a lightweight position update for frequent broadcasts.
func BuildPositionUpdateDTO(
	simEnv *env.Env,
	ap *airport.Airport,
	episode, totalEpisodes int,
	phase agent.CurriculumPhase,
	epsilon, epReturn float32,
	decisions, replaySize, trainSteps int,
	avgLoss float32,
) PositionUpdateDTO {
	// Only include active agents (arrived but not done)
	positions := make([]AgentPositionDTO, 0, len(simEnv.Agents))
	var pending, active, boarded, missed int

	for _, a := range simEnv.Agents {
		if a.Done {
			if a.Boarded {
				boarded++
			} else if a.Missed {
				missed++
			}
			continue // Skip done agents in position updates
		}
		if !a.Arrived {
			pending++
			continue // Skip pending agents
		}
		active++

		posX, posY := calculateAgentPosition(&a, ap)
		pos := AgentPositionDTO{
			ID:      a.ID,
			PosX:    posX,
			PosY:    posY,
			PosNode: a.PosNode,
			Walking: a.Walking.Active,
		}
		if a.Walking.Active {
			pos.Progress = a.Walking.Progress
		}
		positions = append(positions, pos)
	}

	return PositionUpdateDTO{
		NowSec: simEnv.NowSec,
		Agents: positions,
		AgentCounts: AgentCountsDTO{
			Total:   len(simEnv.Agents),
			Pending: pending,
			Active:  active,
			Boarded: boarded,
			Missed:  missed,
		},
		Metrics: MetricsDTO{
			Episode:          episode,
			TotalEpisodes:    totalEpisodes,
			Phase:            phase.String(),
			Epsilon:          epsilon,
			EpisodeReturn:    epReturn,
			Decisions:        decisions,
			ReplayBufferSize: replaySize,
			TrainSteps:       trainSteps,
			AvgLoss:          avgLoss,
		},
	}
}

// BuildStateDTO creates a StateDTO from the current environment state.
func BuildStateDTO(
	simEnv *env.Env,
	ap *airport.Airport,
	episode, totalEpisodes int,
	phase agent.CurriculumPhase,
	epsilon, epReturn float32,
	decisions, replaySize, trainSteps int,
	maxSimSec, avgLoss float32,
) StateDTO {
	agents := make([]AgentDTO, len(simEnv.Agents))

	var pending, active, boarded, missed int
	for i, a := range simEnv.Agents {
		agentDTO := buildAgentDTO(&a, simEnv, ap)
		agents[i] = agentDTO

		if a.Done {
			if a.Boarded {
				boarded++
			} else if a.Missed {
				missed++
			}
		} else if !a.Arrived {
			pending++
		} else {
			active++
		}
	}

	stats := buildEpisodeStatsDTO(simEnv)

	return StateDTO{
		NowSec:    simEnv.NowSec,
		MaxSimSec: maxSimSec,
		Agents:    agents,
		Metrics: MetricsDTO{
			Episode:          episode,
			TotalEpisodes:    totalEpisodes,
			Phase:            phase.String(),
			Epsilon:          epsilon,
			EpisodeReturn:    epReturn,
			Decisions:        decisions,
			ReplayBufferSize: replaySize,
			TrainSteps:       trainSteps,
			AvgLoss:          avgLoss,
		},
		AgentCounts: AgentCountsDTO{
			Total:   len(simEnv.Agents),
			Pending: pending,
			Active:  active,
			Boarded: boarded,
			Missed:  missed,
		},
		Stats: stats,
	}
}

// BuildEpisodeSummary creates an EpisodeSummaryDTO from the environment at episode end.
func BuildEpisodeSummary(
	simEnv *env.Env,
	ap *airport.Airport,
	episode int,
	episodeReturn float32,
	phase string,
	isEval bool,
) EpisodeSummaryDTO {
	stats := buildEpisodeStatsDTO(simEnv)

	finalAgents := make([]AgentDTO, len(simEnv.Agents))
	for i, a := range simEnv.Agents {
		posX, posY := ap.Nodes[a.PosNode].X, ap.Nodes[a.PosNode].Y

		finalAgents[i] = AgentDTO{
			ID:               a.ID,
			PosNode:          a.PosNode,
			Zone:             int(a.Zone),
			Stage:            GetStageString(int(a.Stage)),
			EntranceNode:     a.EntranceNode,
			CheckinNode:      a.CheckinNode,
			SecEntry:         a.SecEntry,
			GateNode:         a.GateNode,
			FlightID:         a.FlightID,
			DepartAtSec:      a.DepartAtSec,
			ArrivesAtSec:     a.ArrivesAtSec,
			Arrived:          a.Arrived,
			Needs:            buildNeedsDTO(&a),
			Walking:          WalkStateDTO{},
			Task:             TaskDTO{},
			Done:             a.Done,
			Missed:           a.Missed,
			Boarded:          a.Boarded,
			BoardedAtSec:     a.BoardedAtSec,
			Score:            a.Score,
			PosX:             posX,
			PosY:             posY,
			Timeline:         buildTimelineDTO(&a),
			WalkingEvents:    buildWalkingEventsDTO(&a),
			IncompleteEvents: buildIncompleteEventsDTO(&a),
			DebugLog:         buildFullDebugLogDTO(&a), // Full log for history
		}
	}

	return EpisodeSummaryDTO{
		Episode:     episode,
		Return:      episodeReturn,
		Phase:       phase,
		IsEval:      isEval,
		Stats:       stats,
		FinalAgents: finalAgents,
	}
}

// buildAgentDTO creates an AgentDTO from an agent.
func buildAgentDTO(a *agent.Agent, simEnv *env.Env, ap *airport.Airport) AgentDTO {
	posX, posY := calculateAgentPosition(a, ap)
	taskDTO := buildTaskDTO(a, simEnv, ap)
	walkSpeed := calculateWalkSpeed(a)
	timeline := buildTimelineDTO(a)
	walkingEvents := buildWalkingEventsDTO(a)
	incompleteEvents := buildIncompleteEventsDTO(a)
	debugLog := buildDebugLogDTO(a)

	return AgentDTO{
		ID:           a.ID,
		PosNode:      a.PosNode,
		Zone:         int(a.Zone),
		Stage:        GetStageString(int(a.Stage)),
		EntranceNode: a.EntranceNode,
		CheckinNode:  a.CheckinNode,
		SecEntry:     a.SecEntry,
		GateNode:     a.GateNode,
		FlightID:     a.FlightID,
		DepartAtSec:  a.DepartAtSec,
		ArrivesAtSec: a.ArrivesAtSec,
		Arrived:      a.Arrived,
		Needs:        buildNeedsDTO(a),
		Walking: WalkStateDTO{
			Active:        a.Walking.Active,
			Path:          a.Walking.Path,
			PathIdx:       a.Walking.PathIdx,
			FromNode:      a.Walking.FromNode,
			ToNode:        a.Walking.ToNode,
			Progress:      a.Walking.Progress,
			TotalDist:     a.Walking.TotalDist,
			WalkSpeed:     walkSpeed,
			SegmentLen:    a.Walking.SegmentLen,
			PendingAction: a.Walking.PendingAction.String(),
			PendingTarget: a.Walking.PendingTarget,
		},
		Task:             taskDTO,
		Done:             a.Done,
		Missed:           a.Missed,
		Boarded:          a.Boarded,
		BoardedAtSec:     a.BoardedAtSec,
		Score:            a.Score,
		PosX:             posX,
		PosY:             posY,
		Timeline:         timeline,
		WalkingEvents:    walkingEvents,
		IncompleteEvents: incompleteEvents,
		DebugLog:         debugLog,
	}
}

// calculateWalkSpeed returns the agent's current walk speed in m/s.
func calculateWalkSpeed(a *agent.Agent) float32 {
	baseSpeed := env.WalkingSpeedMps * a.AgeModifierWalkSpeed()
	return baseSpeed * (1 - a.Needs.Tired*0.3)
}

// calculateAgentPosition computes interpolated position for smooth rendering.
func calculateAgentPosition(a *agent.Agent, ap *airport.Airport) (float32, float32) {
	posX, posY := ap.Nodes[a.PosNode].X, ap.Nodes[a.PosNode].Y

	if a.Walking.Active &&
		a.Walking.FromNode >= 0 && a.Walking.FromNode < len(ap.Nodes) &&
		a.Walking.ToNode >= 0 && a.Walking.ToNode < len(ap.Nodes) {
		fromNode := ap.Nodes[a.Walking.FromNode]
		toNode := ap.Nodes[a.Walking.ToNode]
		progress := util.Clamp01(a.Walking.Progress)
		posX = fromNode.X + (toNode.X-fromNode.X)*progress
		posY = fromNode.Y + (toNode.Y-fromNode.Y)*progress
	} else if a.Task.Active && a.Task.TargetNode >= 0 && a.Task.TargetNode < len(ap.Nodes) {
		posX = ap.Nodes[a.Task.TargetNode].X
		posY = ap.Nodes[a.Task.TargetNode].Y
	}

	return posX, posY
}

// buildNeedsDTO creates a NeedsDTO from an agent.
func buildNeedsDTO(a *agent.Agent) NeedsDTO {
	return convertNeedsDTO(a.Needs)
}

// convertNeedsDTO converts an agent.Needs to NeedsDTO.
func convertNeedsDTO(n agent.Needs) NeedsDTO {
	return NeedsDTO{
		Hunger:       n.Hunger,
		Thirst:       n.Thirst,
		Pee:          n.Pee,
		Poo:          n.Poo,
		Tired:        n.Tired,
		Social:       n.Social,
		Panic:        n.Panic,
		Smoke:        n.Smoke,
		PeeUrgency:   n.PeeUrgency,
		PooUrgency:   n.PooUrgency,
		TiredUrgency: n.TiredUrgency,
	}
}

// buildTaskDTO creates a TaskDTO with queue information.
func buildTaskDTO(a *agent.Agent, simEnv *env.Env, ap *airport.Airport) TaskDTO {
	dto := TaskDTO{
		Active:       a.Task.Active,
		Action:       GetActionString(int(a.Task.Action)),
		TargetNode:   a.Task.TargetNode,
		RemainSec:    a.Task.RemainSec,
		StartedAtSec: a.Task.StartedAtSec,
	}

	if !a.Task.Active {
		return dto
	}

	dto.ServiceSec = a.Task.Action.ServiceTimeSec()

	// Check if task has queue info using node type
	hasQueue := false
	if a.Task.TargetNode >= 0 && a.Task.TargetNode < len(ap.Nodes) {
		hasQueue = ap.Nodes[a.Task.TargetNode].Type.HasQueue()
	}

	if hasQueue && a.Task.TargetNode >= 0 {
		if q := simEnv.Queues.Get(a.Task.TargetNode); q != nil {
			dto.QueueLen = q.Len()
			dto.QueuePos = q.Position(a.ID)
			if dto.QueuePos < 0 {
				dto.QueuePos = 0
			}

			if a.Task.TargetNode < len(ap.Nodes) {
				baseServiceSec := ap.Nodes[a.Task.TargetNode].BaseServiceSec
				dto.QueueWaitSec = float32(dto.QueuePos) * baseServiceSec
			}
		}
	}

	return dto
}

// buildEpisodeStatsDTO creates an EpisodeStatsDTO from environment stats.
func buildEpisodeStatsDTO(simEnv *env.Env) EpisodeStatsDTO {
	stats := EpisodeStatsDTO{
		POIUsage:      make(map[string]int),
		ActionCounts:  make(map[string]int),
		QueueAbandons: simEnv.Stats.QueueAbandons,
	}
	for k, v := range simEnv.Stats.POIUsage {
		stats.POIUsage[k] = v
	}
	for k, v := range simEnv.Stats.ActionCounts {
		stats.ActionCounts[k] = v
	}
	return stats
}

// buildTimelineDTO creates a TimelineEntryDTO slice from agent timeline.
func buildTimelineDTO(a *agent.Agent) []TimelineEntryDTO {
	if len(a.Timeline) == 0 {
		return nil
	}
	timeline := make([]TimelineEntryDTO, len(a.Timeline))
	for i, entry := range a.Timeline {
		timeline[i] = TimelineEntryDTO{
			Action:       entry.Action.String(),
			StartSec:     entry.StartSec,
			DurationSec:  entry.DurationSec,
			QueueWaitSec: entry.QueueWaitSec,
			TargetNode:   entry.TargetNode,
			NeedsBefore: NeedsDTO{
				Hunger:       entry.NeedsBefore.Hunger,
				Thirst:       entry.NeedsBefore.Thirst,
				Pee:          entry.NeedsBefore.Pee,
				Poo:          entry.NeedsBefore.Poo,
				Tired:        entry.NeedsBefore.Tired,
				Social:       entry.NeedsBefore.Social,
				Panic:        entry.NeedsBefore.Panic,
				Smoke:        entry.NeedsBefore.Smoke,
				PeeUrgency:   entry.NeedsBefore.PeeUrgency,
				PooUrgency:   entry.NeedsBefore.PooUrgency,
				TiredUrgency: entry.NeedsBefore.TiredUrgency,
			},
			NeedsAfter: NeedsDTO{
				Hunger:       entry.NeedsAfter.Hunger,
				Thirst:       entry.NeedsAfter.Thirst,
				Pee:          entry.NeedsAfter.Pee,
				Poo:          entry.NeedsAfter.Poo,
				Tired:        entry.NeedsAfter.Tired,
				Social:       entry.NeedsAfter.Social,
				Panic:        entry.NeedsAfter.Panic,
				Smoke:        entry.NeedsAfter.Smoke,
				PeeUrgency:   entry.NeedsAfter.PeeUrgency,
				PooUrgency:   entry.NeedsAfter.PooUrgency,
				TiredUrgency: entry.NeedsAfter.TiredUrgency,
			},
			ScoreBefore: entry.ScoreBefore,
			ScoreAfter:  entry.ScoreAfter,
			StageAfter:  entry.StageAfter.String(),
			IsIncident:  entry.IsIncident,
		}
	}
	return timeline
}

// buildDebugLogDTO creates a DebugEntryDTO slice from unsent agent debug log entries.
// Only returns entries that haven't been sent yet (incremental updates for live state).
func buildDebugLogDTO(a *agent.Agent) []DebugEntryDTO {
	unsent := a.UnsentDebugLogs()
	if len(unsent) == 0 {
		return nil
	}
	debugLog := make([]DebugEntryDTO, len(unsent))
	for i, entry := range unsent {
		debugLog[i] = DebugEntryDTO{
			Sec: entry.Sec,
			Msg: entry.Msg,
		}
	}
	return debugLog
}

// buildFullDebugLogDTO creates a DebugEntryDTO slice from ALL agent debug log entries.
// Used for episode summaries where we need the complete history.
func buildFullDebugLogDTO(a *agent.Agent) []DebugEntryDTO {
	if len(a.DebugLog) == 0 {
		return nil
	}
	debugLog := make([]DebugEntryDTO, len(a.DebugLog))
	for i, entry := range a.DebugLog {
		debugLog[i] = DebugEntryDTO{
			Sec: entry.Sec,
			Msg: entry.Msg,
		}
	}
	return debugLog
}

// buildIncompleteEventsDTO creates an IncompleteEventDTO slice from agent incomplete events.
func buildIncompleteEventsDTO(a *agent.Agent) []IncompleteEventDTO {
	if len(a.IncompleteEvents) == 0 {
		return nil
	}
	events := make([]IncompleteEventDTO, len(a.IncompleteEvents))
	for i, ev := range a.IncompleteEvents {
		events[i] = IncompleteEventDTO{
			Action:     ev.Action.String(),
			TargetNode: ev.TargetNode,
			AtSec:      ev.AtSec,
			WaitedSec:  ev.WaitedSec,
			Reason:     string(ev.Reason),
			NeedsAt:    convertNeedsDTO(ev.NeedsAt),
			ScoreAfter: ev.ScoreAfter,
		}
	}
	return events
}

// buildWalkingEventsDTO creates a WalkingEventDTO slice from agent walking events.
func buildWalkingEventsDTO(a *agent.Agent) []WalkingEventDTO {
	if len(a.WalkingEvents) == 0 {
		return nil
	}
	events := make([]WalkingEventDTO, len(a.WalkingEvents))
	for i, ev := range a.WalkingEvents {
		events[i] = WalkingEventDTO{
			Action:     ev.Action.String(),
			TargetNode: ev.TargetNode,
			StartSec:   ev.StartSec,
			EndSec:     ev.EndSec,
			NeedsAt:    convertNeedsDTO(ev.NeedsAt),
		}
	}
	return events
}

