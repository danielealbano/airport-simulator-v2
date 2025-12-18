package server

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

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
		Weather: WeatherDTO{
			Temperature: simEnv.Weather.Temperature,
			Rain:        simEnv.Weather.Rain,
			Snow:        simEnv.Weather.Snow,
			Humidity:    simEnv.Weather.Humidity,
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
) EpisodeSummaryDTO {
	stats := buildEpisodeStatsDTO(simEnv)

	finalAgents := make([]AgentDTO, len(simEnv.Agents))
	for i, a := range simEnv.Agents {
		posX, posY := ap.Nodes[a.PosNode].X, ap.Nodes[a.PosNode].Y

		finalAgents[i] = AgentDTO{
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
			Needs:        buildNeedsDTO(&a),
			Walking:      WalkStateDTO{},
			Task:         TaskDTO{},
			Done:         a.Done,
			Missed:       a.Missed,
			Boarded:      a.Boarded,
			Score:        a.Score,
			PosX:         posX,
			PosY:         posY,
		}
	}

	return EpisodeSummaryDTO{
		Episode:     episode,
		Return:      episodeReturn,
		Phase:       phase,
		Stats:       stats,
		FinalAgents: finalAgents,
	}
}

// buildAgentDTO creates an AgentDTO from an agent.
func buildAgentDTO(a *agent.Agent, simEnv *env.Env, ap *airport.Airport) AgentDTO {
	posX, posY := calculateAgentPosition(a, ap)
	taskDTO := buildTaskDTO(a, simEnv, ap)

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
			Active:    a.Walking.Active,
			Path:      a.Walking.Path,
			PathIdx:   a.Walking.PathIdx,
			FromNode:  a.Walking.FromNode,
			ToNode:    a.Walking.ToNode,
			Progress:  a.Walking.Progress,
			TotalDist: a.Walking.TotalDist,
		},
		Task:    taskDTO,
		Done:    a.Done,
		Missed:  a.Missed,
		Boarded: a.Boarded,
		Score:   a.Score,
		PosX:    posX,
		PosY:    posY,
	}
}

// calculateAgentPosition computes interpolated position for smooth rendering.
func calculateAgentPosition(a *agent.Agent, ap *airport.Airport) (float32, float32) {
	posX, posY := ap.Nodes[a.PosNode].X, ap.Nodes[a.PosNode].Y

	if a.Walking.Active &&
		a.Walking.FromNode >= 0 && a.Walking.FromNode < len(ap.Nodes) &&
		a.Walking.ToNode >= 0 && a.Walking.ToNode < len(ap.Nodes) {
		fromNode := ap.Nodes[a.Walking.FromNode]
		toNode := ap.Nodes[a.Walking.ToNode]
		progress := clampProgress(a.Walking.Progress)
		posX = fromNode.X + (toNode.X-fromNode.X)*progress
		posY = fromNode.Y + (toNode.Y-fromNode.Y)*progress
	} else if a.Task.Active && a.Task.TargetNode >= 0 && a.Task.TargetNode < len(ap.Nodes) {
		posX = ap.Nodes[a.Task.TargetNode].X
		posY = ap.Nodes[a.Task.TargetNode].Y
	}

	return posX, posY
}

// clampProgress clamps progress to [0, 1].
func clampProgress(p float32) float32 {
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}

// buildNeedsDTO creates a NeedsDTO from an agent.
func buildNeedsDTO(a *agent.Agent) NeedsDTO {
	return NeedsDTO{
		Hunger: a.Needs.Hunger,
		Thirst: a.Needs.Thirst,
		Pee:    a.Needs.Pee,
		Poo:    a.Needs.Poo,
		Tired:  a.Needs.Tired,
		Social: a.Needs.Social,
		Panic:  a.Needs.Panic,
		Smoke:  a.Needs.Smoke,
	}
}

// buildTaskDTO creates a TaskDTO with queue information.
func buildTaskDTO(a *agent.Agent, simEnv *env.Env, ap *airport.Airport) TaskDTO {
	dto := TaskDTO{
		Active:     a.Task.Active,
		Action:     GetActionString(int(a.Task.Action)),
		TargetNode: a.Task.TargetNode,
		RemainSec:  a.Task.RemainSec,
	}

	if !a.Task.Active {
		return dto
	}

	dto.ServiceSec = a.Task.Action.ServiceTimeSec()

	if a.Task.Action.RequiresPOI() && a.Task.TargetNode >= 0 {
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

