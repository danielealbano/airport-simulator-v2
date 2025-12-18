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

	if !zones[ZoneLandside] {
		t.Error("missing ZoneLandside nodes")
	}
	if !zones[ZoneAirside] {
		t.Error("missing ZoneAirside nodes")
	}
	if !zones[ZoneTarmac] {
		t.Error("missing ZoneTarmac nodes")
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
		NodePlane,
		NodeFood,
		NodeDrink,
		NodeWC,
		NodeUrinal,
		NodeBench,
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
		{NodeUrinal, "urinal"},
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
		{ZoneLandside, "landside"},
		{ZoneAirside, "airside"},
		{ZoneTarmac, "tarmac"},
	}

	for _, tt := range tests {
		if got := tt.z.String(); got != tt.want {
			t.Errorf("Zone(%d).String() = %s, want %s", tt.z, got, tt.want)
		}
	}
}

