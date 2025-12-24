package server

import (
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

func TestGetNodeTypeString(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "waypoint"},
		{1, "checkin"},
		{2, "security_entry"},
		{4, "gate"},
		{5, "food"},
		{8, "bench"},
		{11, "smoking_area"},
		{12, "bus_drop"},
		{13, "car_drop"},
		{14, "taxi_drop"},
		{15, "entrance"},
		{-1, "unknown"},
		{100, "unknown"},
	}

	for _, tt := range tests {
		result := GetNodeTypeString(tt.input)
		if result != tt.expected {
			t.Errorf("GetNodeTypeString(%d) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGetStageString(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "to_entrance"},
		{1, "to_checkin"},
		{2, "to_security"},
		{3, "to_gate"},
		{4, "done"},
		{-1, "unknown"},
		{10, "unknown"},
	}

	for _, tt := range tests {
		result := GetStageString(tt.input)
		if result != tt.expected {
			t.Errorf("GetStageString(%d) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGetActionString(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "food_0"},
		{1, "food_1"},
		{2, "food_2"},
		{3, "drink_0"},
		{24, "wait"},
		{25, "talk_to_passenger"},
		{29, "board"},
		{-1, "unknown"},
		{100, "unknown"},
	}

	for _, tt := range tests {
		result := GetActionString(tt.input)
		if result != tt.expected {
			t.Errorf("GetActionString(%d) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestConvertAirportToDTO(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	dto := ConvertAirportToDTO(ap, cfg)

	if dto == nil {
		t.Fatal("ConvertAirportToDTO returned nil")
	}

	if len(dto.Nodes) != len(ap.Nodes) {
		t.Errorf("Node count mismatch: DTO has %d, airport has %d", len(dto.Nodes), len(ap.Nodes))
	}

	if len(dto.Zones) != 3 {
		t.Errorf("Expected 3 zones, got %d", len(dto.Zones))
	}

	// Check zone names (order: outside, landside, airside)
	expectedZoneNames := []string{"outside", "landside", "airside"}
	for i, z := range dto.Zones {
		if z.Name != expectedZoneNames[i] {
			t.Errorf("Zone %d name = %q, want %q", i, z.Name, expectedZoneNames[i])
		}
	}

	// Check node types are strings
	for _, n := range dto.Nodes {
		if n.Type == "" || n.Type == "unknown" {
			t.Errorf("Node %d has invalid type %q", n.ID, n.Type)
		}
	}

	// Should have edges
	if len(dto.Edges) == 0 {
		t.Error("No edges in DTO")
	}
}

func TestZonesShareExactBordersNoOverlap(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	dto := ConvertAirportToDTO(ap, cfg)

	// Zone order: outside(0), landside(1), airside(2)
	outside := dto.Zones[0]
	landside := dto.Zones[1]
	airside := dto.Zones[2]

	// Outside and landside should share exact X border
	if outside.MaxX != landside.MinX {
		t.Errorf("Outside maxX (%f) != landside minX (%f), borders should touch exactly",
			outside.MaxX, landside.MinX)
	}

	// Landside and airside should share exact X border
	if landside.MaxX != airside.MinX {
		t.Errorf("Landside maxX (%f) != airside minX (%f), borders should touch exactly",
			landside.MaxX, airside.MinX)
	}

	// All zones should have the same Y range (consistent height)
	if outside.MinY != landside.MinY || landside.MinY != airside.MinY {
		t.Errorf("Zones have different minY: outside=%f, landside=%f, airside=%f",
			outside.MinY, landside.MinY, airside.MinY)
	}
	if outside.MaxY != landside.MaxY || landside.MaxY != airside.MaxY {
		t.Errorf("Zones have different maxY: outside=%f, landside=%f, airside=%f",
			outside.MaxY, landside.MaxY, airside.MaxY)
	}

	// Verify zones match config dimensions
	outsideW := outside.MaxX - outside.MinX
	landsideW := landside.MaxX - landside.MinX
	airsideW := airside.MaxX - airside.MinX

	if outsideW != float32(cfg.ZOutW) {
		t.Errorf("Outside width = %f, want %d (from config)", outsideW, cfg.ZOutW)
	}
	if landsideW != float32(cfg.Z0W) {
		t.Errorf("Landside width = %f, want %d (from config)", landsideW, cfg.Z0W)
	}
	if airsideW != float32(cfg.Z1W) {
		t.Errorf("Airside width = %f, want %d (from config)", airsideW, cfg.Z1W)
	}
}

func TestZonesWithTransformsNoOverlap(t *testing.T) {
	testCases := []struct {
		name           string
		flipHorizontal bool
		flipVertical   bool
		swapXY         bool
	}{
		{"no transforms", false, false, false},
		{"flip horizontal", true, false, false},
		{"flip vertical", false, true, false},
		{"flip both", true, true, false},
		{"swap XY", false, false, true},
		{"all transforms", true, true, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := airport.DefaultGenerateCfg()
			cfg.Seed = 42
			cfg.FlipHorizontal = tc.flipHorizontal
			cfg.FlipVertical = tc.flipVertical
			cfg.SwapXY = tc.swapXY
			ap := airport.Generate(cfg)

			dto := ConvertAirportToDTO(ap, cfg)

			// Check zones don't overlap (regardless of transforms)
			for i := 0; i < len(dto.Zones); i++ {
				for j := i + 1; j < len(dto.Zones); j++ {
					z1 := dto.Zones[i]
					z2 := dto.Zones[j]

					// Check X overlap: zones overlap if neither is completely to the left/right of the other
					xOverlap := z1.MaxX > z2.MinX && z2.MaxX > z1.MinX
					yOverlap := z1.MaxY > z2.MinY && z2.MaxY > z1.MinY

					// Only overlaps if both X and Y overlap (touching is ok, overlapping is not)
					if xOverlap && yOverlap {
						t.Errorf("Zones %s and %s overlap: z1=[%f,%f]x[%f,%f], z2=[%f,%f]x[%f,%f]",
							z1.Name, z2.Name,
							z1.MinX, z1.MaxX, z1.MinY, z1.MaxY,
							z2.MinX, z2.MaxX, z2.MinY, z2.MaxY)
					}
				}
			}
		})
	}
}

func TestBuildStateDTO(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	rewCfg := config.DefaultRewardCfg()
	simEnv := env.NewEnv(ap, 10, 42, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	state := BuildStateDTO(
		simEnv, ap,
		5, 100,
		agent.PhaseFull,
		0.5, 10.5,
		50, 1000, 100,
		3600, 0.001,
	)

	// Check metrics
	if state.Metrics.Episode != 5 {
		t.Errorf("Episode = %d, want 5", state.Metrics.Episode)
	}
	if state.Metrics.TotalEpisodes != 100 {
		t.Errorf("TotalEpisodes = %d, want 100", state.Metrics.TotalEpisodes)
	}
	if state.Metrics.Phase != "full" {
		t.Errorf("Phase = %q, want 'full'", state.Metrics.Phase)
	}

	// Check agent count
	if len(state.Agents) != 10 {
		t.Errorf("Agent count = %d, want 10", len(state.Agents))
	}

	// Check agent counts
	if state.AgentCounts.Total != 10 {
		t.Errorf("Total agent count = %d, want 10", state.AgentCounts.Total)
	}

	// All agents should be active at start (since they all arrive at time 0)
	if state.AgentCounts.Active != 10 {
		t.Errorf("Active agent count = %d, want 10", state.AgentCounts.Active)
	}

}

func TestBuildStateDTOAgentPositions(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	rewCfg := config.DefaultRewardCfg()
	simEnv := env.NewEnv(ap, 5, 42, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	state := BuildStateDTO(
		simEnv, ap,
		1, 10,
		agent.PhaseFull,
		0.5, 0,
		0, 0, 0,
		3600, 0,
	)

	// Check that positions are set
	for i, a := range state.Agents {
		if a.PosX == 0 && a.PosY == 0 {
			// Position might legitimately be 0,0 but unlikely
			node := ap.Nodes[a.PosNode]
			if node.X != 0 || node.Y != 0 {
				t.Errorf("Agent %d has zero position but node position is (%f, %f)",
					i, node.X, node.Y)
			}
		}

		// Stage should be a valid string
		if a.Stage == "" || a.Stage == "unknown" {
			t.Errorf("Agent %d has invalid stage %q", i, a.Stage)
		}
	}
}

func TestGetZoneString(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{-1, "outside"},
		{0, "landside"},
		{1, "airside"},
		{5, "unknown"},
	}

	for _, tt := range tests {
		result := GetZoneString(tt.input)
		if result != tt.expected {
			t.Errorf("GetZoneString(%d) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestBuildTaskDTO_SecurityEntryQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	rewCfg := config.DefaultRewardCfg()
	simEnv := env.NewEnv(ap, 5, 42, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	// Find a security entry node
	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)
	if len(secEntries) == 0 {
		t.Skip("No security entry nodes in test airport")
	}
	secEntry := secEntries[0]

	// Set up an agent with a security entry task
	a := &simEnv.Agents[0]
	a.Task = agent.Task{
		Active:       true,
		Action:       agent.ActSecurityEntry,
		TargetNode:   secEntry,
		RemainSec:    60,
		StartedAtSec: 0,
	}

	// Add agent to queue
	q := simEnv.Queues.GetOrCreate(secEntry, ap.Nodes[secEntry].Capacity)
	q.Join(a.ID, 0)

	// Add another agent to queue to test position
	q.Join(simEnv.Agents[1].ID, 1)

	dto := buildTaskDTO(a, simEnv, ap)

	if dto.QueueLen != 2 {
		t.Errorf("QueueLen = %d, want 2", dto.QueueLen)
	}
	if dto.QueuePos != 0 {
		t.Errorf("QueuePos = %d, want 0 (front of queue)", dto.QueuePos)
	}
}

func TestBuildTaskDTO_CheckinQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	rewCfg := config.DefaultRewardCfg()
	simEnv := env.NewEnv(ap, 5, 42, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	// Find a checkin node
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	if len(checkins) == 0 {
		t.Skip("No checkin nodes in test airport")
	}
	checkin := checkins[0]

	// Set up an agent with a checkin task
	a := &simEnv.Agents[0]
	a.Task = agent.Task{
		Active:       true,
		Action:       agent.ActCheckin,
		TargetNode:   checkin,
		RemainSec:    60,
		StartedAtSec: 0,
	}

	// Add agents to queue
	q := simEnv.Queues.GetOrCreate(checkin, ap.Nodes[checkin].Capacity)
	q.Join(simEnv.Agents[1].ID, 0) // First in queue
	q.Join(a.ID, 1)                // Second in queue

	dto := buildTaskDTO(a, simEnv, ap)

	if dto.QueueLen != 2 {
		t.Errorf("QueueLen = %d, want 2", dto.QueueLen)
	}
	if dto.QueuePos != 1 {
		t.Errorf("QueuePos = %d, want 1 (second in queue)", dto.QueuePos)
	}
}

func TestBuildTaskDTO_GateQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	rewCfg := config.DefaultRewardCfg()
	simEnv := env.NewEnv(ap, 5, 42, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	// Find a gate node
	gates := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)
	if len(gates) == 0 {
		t.Skip("No gate nodes in test airport")
	}
	gate := gates[0]

	// Set up an agent with a board task at gate
	a := &simEnv.Agents[0]
	a.Task = agent.Task{
		Active:       true,
		Action:       agent.ActBoard,
		TargetNode:   gate,
		RemainSec:    60,
		StartedAtSec: 0,
	}

	// Add agent to queue
	q := simEnv.Queues.GetOrCreate(gate, ap.Nodes[gate].Capacity)
	q.Join(a.ID, 0)

	dto := buildTaskDTO(a, simEnv, ap)

	if dto.QueueLen != 1 {
		t.Errorf("QueueLen = %d, want 1", dto.QueueLen)
	}
	if dto.QueuePos != 0 {
		t.Errorf("QueuePos = %d, want 0", dto.QueuePos)
	}
}

func TestBuildTaskDTO_NoQueueForWaypoint(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	rewCfg := config.DefaultRewardCfg()
	simEnv := env.NewEnv(ap, 5, 42, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	// Find a waypoint node
	var waypoint int
	for i, n := range ap.Nodes {
		if n.Type == airport.NodeWaypoint {
			waypoint = i
			break
		}
	}

	// Set up an agent with a wait task at waypoint
	a := &simEnv.Agents[0]
	a.Task = agent.Task{
		Active:       true,
		Action:       agent.ActWait,
		TargetNode:   waypoint,
		RemainSec:    10,
		StartedAtSec: 0,
	}

	dto := buildTaskDTO(a, simEnv, ap)

	// Waypoints should not have queue info
	if dto.QueueLen != 0 {
		t.Errorf("QueueLen = %d, want 0 (waypoints have no queue)", dto.QueueLen)
	}
}

func TestTransformThermalGrid(t *testing.T) {
	// Create a 3x2 grid (width=3, height=2) with distinct values
	// Row 0: [1, 2, 3]
	// Row 1: [4, 5, 6]
	original := [][]float32{
		{1, 2, 3},
		{4, 5, 6},
	}

	copyGrid := func(g [][]float32) [][]float32 {
		c := make([][]float32, len(g))
		for i := range g {
			c[i] = make([]float32, len(g[i]))
			copy(c[i], g[i])
		}
		return c
	}

	t.Run("no transforms", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, false, false, false)
		expected := [][]float32{{1, 2, 3}, {4, 5, 6}}
		assertGridEqual(t, result, expected)
	})

	t.Run("flip horizontal", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, true, false, false)
		// Each row reversed: [1,2,3]->[3,2,1], [4,5,6]->[6,5,4]
		expected := [][]float32{{3, 2, 1}, {6, 5, 4}}
		assertGridEqual(t, result, expected)
	})

	t.Run("flip vertical", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, false, true, false)
		// Rows reversed: row0<->row1
		expected := [][]float32{{4, 5, 6}, {1, 2, 3}}
		assertGridEqual(t, result, expected)
	})

	t.Run("flip both", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, true, true, false)
		// H then V: [[3,2,1],[6,5,4]] -> [[6,5,4],[3,2,1]]
		expected := [][]float32{{6, 5, 4}, {3, 2, 1}}
		assertGridEqual(t, result, expected)
	})

	t.Run("swap XY", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, false, false, true)
		// Transpose: 3x2 becomes 2x3
		// [1,2,3]    [1,4]
		// [4,5,6] -> [2,5]
		//            [3,6]
		expected := [][]float32{{1, 4}, {2, 5}, {3, 6}}
		assertGridEqual(t, result, expected)
	})

	t.Run("flip horizontal then swap XY", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, true, false, true)
		// H: [[3,2,1],[6,5,4]]
		// SwapXY:
		// [3,6]
		// [2,5]
		// [1,4]
		expected := [][]float32{{3, 6}, {2, 5}, {1, 4}}
		assertGridEqual(t, result, expected)
	})

	t.Run("flip vertical then swap XY", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, false, true, true)
		// V: [[4,5,6],[1,2,3]]
		// SwapXY:
		// [4,1]
		// [5,2]
		// [6,3]
		expected := [][]float32{{4, 1}, {5, 2}, {6, 3}}
		assertGridEqual(t, result, expected)
	})

	t.Run("all transforms", func(t *testing.T) {
		grid := copyGrid(original)
		result := transformThermalGrid(grid, true, true, true)
		// H: [[3,2,1],[6,5,4]]
		// V: [[6,5,4],[3,2,1]]
		// SwapXY:
		// [6,3]
		// [5,2]
		// [4,1]
		expected := [][]float32{{6, 3}, {5, 2}, {4, 1}}
		assertGridEqual(t, result, expected)
	})

	t.Run("empty grid", func(t *testing.T) {
		result := transformThermalGrid([][]float32{}, true, true, true)
		if len(result) != 0 {
			t.Errorf("Expected empty grid, got %v", result)
		}
	})
}

func assertGridEqual(t *testing.T, got, want [][]float32) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("Grid height mismatch: got %d, want %d", len(got), len(want))
		return
	}
	for y := range got {
		if len(got[y]) != len(want[y]) {
			t.Errorf("Row %d width mismatch: got %d, want %d", y, len(got[y]), len(want[y]))
			return
		}
		for x := range got[y] {
			if got[y][x] != want[y][x] {
				t.Errorf("Grid[%d][%d] = %f, want %f", y, x, got[y][x], want[y][x])
			}
		}
	}
}
