package airport

import (
	"math"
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

	entrances := a.GetNodesByTypeZone(ZoneLandside, NodeEntrance)
	if len(entrances) != cfg.Entrances {
		t.Errorf("expected %d entrances, got %d", cfg.Entrances, len(entrances))
	}
}

func TestDijkstra_SameNode(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	d := Dijkstra(a, 0)
	if d[0] != 0 {
		t.Errorf("distance to self should be 0, got %f", d[0])
	}
}

func TestDijkstra_ConnectedNodes(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	// Find two nodes in same zone that should be connected
	z0nodes := a.GetNodesByTypeZone(ZoneLandside, NodeWaypoint)
	if len(z0nodes) < 2 {
		t.Skip("not enough waypoints")
	}

	from, to := z0nodes[0], z0nodes[1]
	d := a.Distance(from, to)

	if math.IsInf(float64(d), 1) {
		t.Error("nodes in same zone should be connected")
	}
}

func TestNearestNodeOfType(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	waypoints := a.GetNodesByTypeZone(ZoneLandside, NodeWaypoint)
	if len(waypoints) == 0 {
		t.Skip("no waypoints")
	}

	from := waypoints[0]
	nearest := a.NearestNodeOfType(from, ZoneLandside, NodeCheckin)

	if nearest == -1 {
		t.Error("should find nearest checkin")
	}

	// Verify it's actually in landside
	if a.Nodes[nearest].Zone != ZoneLandside {
		t.Error("nearest node should be in same zone")
	}
	if a.Nodes[nearest].Type != NodeCheckin {
		t.Error("nearest node should be checkin type")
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

	// Entry -> Exit should be reachable
	d := a.Distance(entry, exit)
	if math.IsInf(float64(d), 1) {
		t.Error("should be able to go entry -> exit")
	}

	// Exit -> Entry should NOT be directly connected (one-way)
	// But may be reachable via long path, so just check edge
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

func TestShortestPath_SameNode(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	path := a.ShortestPath(0, 0)
	if len(path) != 1 || path[0] != 0 {
		t.Errorf("path to self should be [0], got %v", path)
	}
}

func TestShortestPath_Connected(t *testing.T) {
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	// Find two connected nodes in same zone
	z0nodes := a.GetNodesByTypeZone(ZoneLandside, NodeWaypoint)
	if len(z0nodes) < 2 {
		t.Skip("not enough waypoints")
	}

	from, to := z0nodes[0], z0nodes[1]
	path := a.ShortestPath(from, to)

	if path == nil {
		t.Error("should find path between nodes in same zone")
	}

	// Path should start at from and end at to
	if path[0] != from {
		t.Errorf("path should start at %d, got %d", from, path[0])
	}
	if path[len(path)-1] != to {
		t.Errorf("path should end at %d, got %d", to, path[len(path)-1])
	}

	// Verify path is valid (each consecutive pair has an edge)
	for i := 0; i < len(path)-1; i++ {
		hasEdge := false
		for _, e := range a.Adj[path[i]] {
			if e.To == path[i+1] {
				hasEdge = true
				break
			}
		}
		if !hasEdge {
			t.Errorf("path segment %d->%d has no edge", path[i], path[i+1])
		}
	}
}

func TestShortestPath_Unreachable(t *testing.T) {
	// Create a simple airport and test unreachable node
	cfg := DefaultGenerateCfg()
	a := Generate(cfg)

	// Test with invalid node indices
	path := a.ShortestPath(-1, 0)
	if path != nil {
		t.Error("path with invalid from should be nil")
	}

	path = a.ShortestPath(0, len(a.Nodes)+100)
	if path != nil {
		t.Error("path with invalid to should be nil")
	}
}
