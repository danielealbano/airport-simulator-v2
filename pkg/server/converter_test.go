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
		{12, "smoking_area"},
		{13, "bus_drop"},
		{14, "car_drop"},
		{15, "taxi_drop"},
		{16, "entrance"},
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
		{0, "progress"},
		{1, "food"},
		{13, "wait"},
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

	dto := ConvertAirportToDTO(ap)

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

func TestBuildStateDTO(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	weather := env.DefaultWeather()
	rewCfg := config.DefaultRewardCfg()
	// Use arrival params that make all agents arrive immediately
	// arriveMinAdv and arriveMaxAdv must be >= max departure time (2700+600=3300)
	simEnv := env.NewEnv(ap, 10, 42, 2700, 10*60, 3600, 3600, weather, false, rewCfg)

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

	// Check weather matches
	if state.Weather.Temperature != weather.Temperature {
		t.Errorf("Temperature = %f, want %f", state.Weather.Temperature, weather.Temperature)
	}
}

func TestBuildStateDTOAgentPositions(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.Seed = 42
	ap := airport.Generate(cfg)

	weather := env.DefaultWeather()
	rewCfg := config.DefaultRewardCfg()
	simEnv := env.NewEnv(ap, 5, 42, 2700, 10*60, 30*60, 45*60, weather, false, rewCfg)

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
