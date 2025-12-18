package server

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

// NodeTypeStrings maps internal node type int to string.
// Must match order in airport.NodeType constants.
var NodeTypeStrings = []string{
	"waypoint",
	"checkin",
	"security_entry",
	"security_exit",
	"gate",
	"food",
	"drink",
	"wc",
	"urinal",
	"bench",
	"social_spot",
	"calm_spot",
	"smoking_area",
	"bus_drop",
	"car_drop",
	"taxi_drop",
	"entrance",
}

// ZoneStrings maps zone int to string.
// Note: Zone -1 (outside) needs special handling.
var ZoneStrings = []string{
	"landside", // 0
	"airside",  // 1
}

// StageStrings maps stage int to string.
var StageStrings = []string{
	"to_entrance",
	"to_checkin",
	"to_security",
	"to_gate",
	"done",
}

// ActionStrings maps action int to string.
var ActionStrings = []string{
	"progress",
	"food",
	"drink",
	"pee",
	"poo",
	"pee_on_ground",
	"poo_on_ground",
	"bench",
	"social",
	"calm",
	"smoke",
	"sleep_on_ground",
	"talk_to_passenger",
	"wait",
}

// GetNodeTypeString safely gets the node type string.
func GetNodeTypeString(t int) string {
	if t >= 0 && t < len(NodeTypeStrings) {
		return NodeTypeStrings[t]
	}
	return "unknown"
}

// GetZoneString safely gets the zone string.
func GetZoneString(z int) string {
	if z == -1 {
		return "outside"
	}
	if z >= 0 && z < len(ZoneStrings) {
		return ZoneStrings[z]
	}
	return "unknown"
}

// GetStageString safely gets the stage string.
func GetStageString(s int) string {
	if s >= 0 && s < len(StageStrings) {
		return StageStrings[s]
	}
	return "unknown"
}

// GetActionString safely gets the action string.
func GetActionString(a int) string {
	if a >= 0 && a < len(ActionStrings) {
		return ActionStrings[a]
	}
	return "unknown"
}

// ConvertAirportToDTO converts an airport.Airport to AirportDTO for visualization.
func ConvertAirportToDTO(ap *airport.Airport) *AirportDTO {
	dto := &AirportDTO{
		Nodes: make([]NodeDTO, len(ap.Nodes)),
		Edges: make([]EdgeDTO, 0),
		Zones: make([]ZoneDTO, 3), // outside, landside, airside
	}

	// Calculate zone bounds from actual node positions (post-transform)
	// Index: 0=outside, 1=landside, 2=airside
	zoneMinX := [3]float32{1e9, 1e9, 1e9}
	zoneMaxX := [3]float32{-1e9, -1e9, -1e9}
	zoneMinY := [3]float32{1e9, 1e9, 1e9}
	zoneMaxY := [3]float32{-1e9, -1e9, -1e9}

	for i, n := range ap.Nodes {
		// Map zone to array index: outside(-1)->0, landside(0)->1, airside(1)->2
		zIdx := int(n.Zone) + 1
		if zIdx < 0 || zIdx >= 3 {
			zIdx = 0
		}

		if n.X < zoneMinX[zIdx] {
			zoneMinX[zIdx] = n.X
		}
		if n.X > zoneMaxX[zIdx] {
			zoneMaxX[zIdx] = n.X
		}
		if n.Y < zoneMinY[zIdx] {
			zoneMinY[zIdx] = n.Y
		}
		if n.Y > zoneMaxY[zIdx] {
			zoneMaxY[zIdx] = n.Y
		}

		dto.Nodes[i] = NodeDTO{
			ID:             n.ID,
			Zone:           int(n.Zone),
			Type:           GetNodeTypeString(int(n.Type)),
			X:              n.X,
			Y:              n.Y,
			BaseServiceSec: n.BaseServiceSec,
			Capacity:       n.Capacity,
		}
	}

	// Set zone bounds with padding
	zoneNames := []string{"outside", "landside", "airside"}
	zoneIDs := []int{-1, 0, 1}
	for z := 0; z < 3; z++ {
		padding := float32(5)
		dto.Zones[z] = ZoneDTO{
			ID:   zoneIDs[z],
			Name: zoneNames[z],
			MinX: zoneMinX[z] - padding,
			MinY: zoneMinY[z] - padding,
			MaxX: zoneMaxX[z] + padding,
			MaxY: zoneMaxY[z] + padding,
		}
	}

	// Collect edges (avoiding duplicates for bidirectional edges)
	seen := make(map[[2]int]bool)
	for from, edges := range ap.Adj {
		for _, e := range edges {
			key := [2]int{from, e.To}
			if from > e.To {
				key = [2]int{e.To, from}
			}
			if !e.OneWay && seen[key] {
				continue
			}
			seen[key] = true
			dto.Edges = append(dto.Edges, EdgeDTO{
				From:   from,
				To:     e.To,
				Length: e.Length,
				OneWay: e.OneWay,
			})
		}
	}

	return dto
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
		// Calculate interpolated position for smooth rendering
		posX, posY := ap.Nodes[a.PosNode].X, ap.Nodes[a.PosNode].Y

		// Interpolate position during walking
		if a.Walking.Active &&
			a.Walking.FromNode >= 0 && a.Walking.FromNode < len(ap.Nodes) &&
			a.Walking.ToNode >= 0 && a.Walking.ToNode < len(ap.Nodes) {
			fromNode := ap.Nodes[a.Walking.FromNode]
			toNode := ap.Nodes[a.Walking.ToNode]
			progress := a.Walking.Progress
			if progress < 0 {
				progress = 0
			} else if progress > 1 {
				progress = 1
			}
			posX = fromNode.X + (toNode.X-fromNode.X)*progress
			posY = fromNode.Y + (toNode.Y-fromNode.Y)*progress
		} else if a.Task.Active && a.Task.TargetNode >= 0 && a.Task.TargetNode < len(ap.Nodes) {
			posX = ap.Nodes[a.Task.TargetNode].X
			posY = ap.Nodes[a.Task.TargetNode].Y
		}

		// Build task DTO with queue info
		taskDTO := buildTaskDTO(&a, simEnv, ap)

		agents[i] = AgentDTO{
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
			Needs: NeedsDTO{
				Hunger: a.Needs.Hunger,
				Thirst: a.Needs.Thirst,
				Pee:    a.Needs.Pee,
				Poo:    a.Needs.Poo,
				Tired:  a.Needs.Tired,
				Social: a.Needs.Social,
				Panic:  a.Needs.Panic,
				Smoke:  a.Needs.Smoke,
			},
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

	// Build stats DTO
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
	// Convert stats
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

	// Convert final agent states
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
			Needs: NeedsDTO{
				Hunger: a.Needs.Hunger,
				Thirst: a.Needs.Thirst,
				Pee:    a.Needs.Pee,
				Poo:    a.Needs.Poo,
				Tired:  a.Needs.Tired,
				Social: a.Needs.Social,
				Panic:  a.Needs.Panic,
				Smoke:  a.Needs.Smoke,
			},
			Walking: WalkStateDTO{},
			Task:    TaskDTO{},
			Done:    a.Done,
			Missed:  a.Missed,
			Boarded: a.Boarded,
			Score:   a.Score,
			PosX:    posX,
			PosY:    posY,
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

	// Get base service time for the action
	dto.ServiceSec = a.Task.Action.ServiceTimeSec()

	// Get queue info if this task uses a POI
	if a.Task.Action.RequiresPOI() && a.Task.TargetNode >= 0 {
		if q := simEnv.Queues.Get(a.Task.TargetNode); q != nil {
			dto.QueueLen = q.Len()
			dto.QueuePos = q.Position(a.ID)
			if dto.QueuePos < 0 {
				dto.QueuePos = 0 // Being served or just joined
			}

			// Calculate wait time based on position and node's base service time
			if a.Task.TargetNode < len(ap.Nodes) {
				baseServiceSec := ap.Nodes[a.Task.TargetNode].BaseServiceSec
				dto.QueueWaitSec = float32(dto.QueuePos) * baseServiceSec
			}
		}
	}

	return dto
}
