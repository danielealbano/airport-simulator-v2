package airport

import (
	"testing"
)

func TestGenerate_Deterministic(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 12345

	a1 := Generate(cfg)
	a2 := Generate(cfg)

	if len(a1.Nodes) != len(a2.Nodes) {
		t.Errorf("expected same node count, got %d vs %d", len(a1.Nodes), len(a2.Nodes))
	}

	for i := range a1.Nodes {
		if a1.Nodes[i].X != a2.Nodes[i].X || a1.Nodes[i].Y != a2.Nodes[i].Y {
			t.Errorf("node %d position differs", i)
		}
	}
}

func TestGenerate_HasAllZones(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	zones := map[Zone]bool{}
	for _, n := range a.Nodes {
		zones[n.Zone] = true
	}

	if !zones[ZoneOutside] {
		t.Error("missing ZoneOutside nodes")
	}
	if !zones[ZoneLandside] {
		t.Error("missing ZoneLandside nodes")
	}
	if !zones[ZoneAirside] {
		t.Error("missing ZoneAirside nodes")
	}
}

func TestGenerate_HasRequiredNodeTypes(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	requiredTypes := []NodeType{
		NodeCheckin,
		NodeSecurityEntry,
		NodeSecurityExit,
		NodeGate,
		NodeFood,
		NodeDrink,
		NodeWC,
		NodeBench,
		NodeBusDrop,
		NodeCarDrop,
		NodeTaxiDrop,
		NodeEntrance,
	}

	typeCounts := map[NodeType]int{}
	for _, n := range a.Nodes {
		typeCounts[n.Type]++
	}

	for _, nt := range requiredTypes {
		if typeCounts[nt] == 0 {
			t.Errorf("missing node type: %s", nt.String())
		}
	}
}

func TestGenerate_ByTypeZoneIndex(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	checkins := a.GetNodesByTypeZone(ZoneLandside, NodeCheckin)
	if len(checkins) != cfg.Checkins {
		t.Errorf("expected %d checkins, got %d", cfg.Checkins, len(checkins))
	}

	gates := a.GetNodesByTypeZone(ZoneAirside, NodeGate)
	if len(gates) != cfg.Gates {
		t.Errorf("expected %d gates, got %d", cfg.Gates, len(gates))
	}

	// Entrances are at the boundary, may be in outside zone in grid system
	entrancesOutside := a.GetNodesByTypeZone(ZoneOutside, NodeEntrance)
	entrancesLandside := a.GetNodesByTypeZone(ZoneLandside, NodeEntrance)
	totalEntrances := len(entrancesOutside) + len(entrancesLandside)
	if totalEntrances != cfg.Entrances {
		t.Errorf("expected %d entrances, got %d", cfg.Entrances, totalEntrances)
	}
}

func TestSecurityOneWay(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	entries := a.GetNodesByTypeZone(ZoneLandside, NodeSecurityEntry)
	exits := a.GetNodesByTypeZone(ZoneAirside, NodeSecurityExit)

	if len(entries) == 0 || len(exits) == 0 {
		t.Skip("no security nodes")
	}

	entry := entries[0]
	exit := exits[0]

	// Exit -> Entry should NOT be directly connected (one-way)
	hasDirectEdge := false
	for _, e := range a.Adj[exit] {
		if e.To == entry {
			hasDirectEdge = true
			break
		}
	}
	if hasDirectEdge {
		t.Error("security should be one-way: exit should not connect back to entry")
	}
}

func TestEstimateMaxDist(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	maxD := a.EstimateMaxDist()
	if maxD <= 0 {
		t.Error("max distance should be positive")
	}
}

func TestNodeTypeString(t *testing.T) {
	tests := []struct {
		nt   NodeType
		want string
	}{
		{NodeWaypoint, "waypoint"},
		{NodeCheckin, "checkin"},
		{NodeWC, "wc"},
		{NodeBusDrop, "bus_drop"},
		{NodeCarDrop, "car_drop"},
		{NodeTaxiDrop, "taxi_drop"},
		{NodeEntrance, "entrance"},
	}

	for _, tt := range tests {
		if got := tt.nt.String(); got != tt.want {
			t.Errorf("NodeType(%d).String() = %s, want %s", tt.nt, got, tt.want)
		}
	}
}

func TestZoneString(t *testing.T) {
	tests := []struct {
		z    Zone
		want string
	}{
		{ZoneOutside, "outside"},
		{ZoneLandside, "landside"},
		{ZoneAirside, "airside"},
	}

	for _, tt := range tests {
		if got := tt.z.String(); got != tt.want {
			t.Errorf("Zone(%d).String() = %s, want %s", tt.z, got, tt.want)
		}
	}
}

func TestNodeType_HasQueue(t *testing.T) {
	// Types with queues
	withQueue := []NodeType{
		NodeCheckin, NodeSecurityEntry, NodeGate,
		NodeFood, NodeDrink, NodeWC, NodeBench,
		NodeSocialSpot, NodeCalmSpot, NodeSmokingArea,
	}
	for _, nt := range withQueue {
		if !nt.HasQueue() {
			t.Errorf("%s should have queue", nt.String())
		}
	}

	// Types without queues
	withoutQueue := []NodeType{
		NodeWaypoint, NodeSecurityExit,
		NodeBusDrop, NodeCarDrop, NodeTaxiDrop, NodeEntrance,
	}
	for _, nt := range withoutQueue {
		if nt.HasQueue() {
			t.Errorf("%s should not have queue", nt.String())
		}
	}
}

func TestNodeType_HasCapacityLimit(t *testing.T) {
	// POIs have capacity limit
	withLimit := []NodeType{
		NodeFood, NodeDrink, NodeWC, NodeBench,
		NodeSocialSpot, NodeCalmSpot, NodeSmokingArea,
	}
	for _, nt := range withLimit {
		if !nt.HasCapacityLimit() {
			t.Errorf("%s should have capacity limit", nt.String())
		}
	}

	// Mandatory checkpoints have no limit
	withoutLimit := []NodeType{
		NodeCheckin, NodeSecurityEntry, NodeGate,
		NodeWaypoint, NodeSecurityExit,
		NodeBusDrop, NodeCarDrop, NodeTaxiDrop, NodeEntrance,
	}
	for _, nt := range withoutLimit {
		if nt.HasCapacityLimit() {
			t.Errorf("%s should not have capacity limit", nt.String())
		}
	}
}

func TestAdjacencyExists(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	// Check that adjacency list is populated
	totalEdges := 0
	for _, edges := range a.Adj {
		totalEdges += len(edges)
	}

	if totalEdges == 0 {
		t.Error("adjacency list should have edges")
	}

	// Grid-based: should have many edges (8-way connections)
	minExpectedEdges := len(a.Nodes) * 4 // At least 4 edges per node on average
	if totalEdges < minExpectedEdges {
		t.Errorf("expected at least %d edges, got %d", minExpectedEdges, totalEdges)
	}
}

func TestNodeCountMatchesExpected(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	// Grid-based: one node per cell
	expectedNodes := (cfg.ZOutW + cfg.Z0W + cfg.Z1W) * cfg.Height
	if len(a.Nodes) != expectedNodes {
		t.Errorf("expected %d nodes, got %d", expectedNodes, len(a.Nodes))
	}
}
