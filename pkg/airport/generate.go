package airport

import (
	"math"
	"math/rand"
)

// GenerateCfg holds configuration for airport generation.
type GenerateCfg struct {
	Seed int64

	WaypointsZone0 int
	WaypointsZone1 int
	WaypointsZone2 int

	Checkins   int
	Securities int
	Gates      int

	FoodZone0    int
	DrinkZone0   int
	WCZone0      int
	UrinalZone0  int
	BenchZone0   int
	SocialZone0  int
	CalmZone0    int

	FoodZone1    int
	DrinkZone1   int
	WCZone1      int
	UrinalZone1  int
	BenchZone1   int
	SocialZone1  int
	CalmZone1    int

	// KNN connectivity
	KNearest int

	// Zone dimensions
	Z0W, Z0H float32
	Z1W, Z1H float32
	Z2W, Z2H float32
}

// DefaultGenerateCfg returns sensible defaults for airport generation.
func DefaultGenerateCfg() GenerateCfg {
	return GenerateCfg{
		Seed:           42,
		WaypointsZone0: 60,
		WaypointsZone1: 80,
		WaypointsZone2: 30,
		Checkins:       8,
		Securities:     3,
		Gates:          8,
		FoodZone0:      4,
		DrinkZone0:     4,
		WCZone0:        3,
		UrinalZone0:    4,
		BenchZone0:     6,
		SocialZone0:    2,
		CalmZone0:      2,
		FoodZone1:      6,
		DrinkZone1:     6,
		WCZone1:        3,
		UrinalZone1:    4,
		BenchZone1:     8,
		SocialZone1:    2,
		CalmZone1:      2,
		KNearest:       5,
		Z0W:            200,
		Z0H:            120,
		Z1W:            260,
		Z1H:            140,
		Z2W:            120,
		Z2H:            120,
	}
}

// Generate creates a new airport from the given configuration.
func Generate(cfg GenerateCfg) *Airport {
	r := rand.New(rand.NewSource(cfg.Seed))
	nodes := make([]Node, 0, 512)

	// Helper to get random position in zone
	randPos := func(z Zone) (float32, float32) {
		switch z {
		case ZoneLandside:
			return r.Float32() * cfg.Z0W, r.Float32() * cfg.Z0H
		case ZoneAirside:
			return cfg.Z0W + (r.Float32() * cfg.Z1W), r.Float32() * cfg.Z1H
		default:
			return cfg.Z0W + cfg.Z1W + (r.Float32() * cfg.Z2W), r.Float32() * cfg.Z2H
		}
	}

	// Helper to add a node
	addNode := func(z Zone, t NodeType, x, y float32) int {
		id := len(nodes)
		nodes = append(nodes, Node{
			ID:             id,
			Zone:           z,
			Type:           t,
			X:              x,
			Y:              y,
			BaseServiceSec: 0,
			BaseQueueSec:   0,
			Capacity:       1,
		})
		return id
	}

	// Waypoints
	for i := 0; i < cfg.WaypointsZone0; i++ {
		x, y := randPos(ZoneLandside)
		addNode(ZoneLandside, NodeWaypoint, x, y)
	}
	for i := 0; i < cfg.WaypointsZone1; i++ {
		x, y := randPos(ZoneAirside)
		addNode(ZoneAirside, NodeWaypoint, x, y)
	}
	for i := 0; i < cfg.WaypointsZone2; i++ {
		x, y := randPos(ZoneTarmac)
		addNode(ZoneTarmac, NodeWaypoint, x, y)
	}

	// Check-ins (zone0)
	for i := 0; i < cfg.Checkins; i++ {
		x, y := randPos(ZoneLandside)
		id := addNode(ZoneLandside, NodeCheckin, x, y)
		nodes[id].BaseServiceSec = 60
		nodes[id].BaseQueueSec = 30
		nodes[id].Capacity = 2
	}

	// Security: entry in zone0, exit in zone1 (one-way)
	secPairs := make([][2]int, 0, cfg.Securities)
	for i := 0; i < cfg.Securities; i++ {
		// Entry near boundary
		x0 := cfg.Z0W*0.85 + r.Float32()*(cfg.Z0W*0.15)
		y0 := r.Float32() * cfg.Z0H
		entry := addNode(ZoneLandside, NodeSecurityEntry, x0, y0)
		nodes[entry].BaseServiceSec = 120
		nodes[entry].BaseQueueSec = 60
		nodes[entry].Capacity = 3

		// Exit in zone1
		x1 := cfg.Z0W + r.Float32()*(cfg.Z1W*0.15)
		y1 := r.Float32() * cfg.Z1H
		exit := addNode(ZoneAirside, NodeSecurityExit, x1, y1)

		secPairs = append(secPairs, [2]int{entry, exit})
	}

	// Gates and planes
	gatePairs := make([][2]int, 0, cfg.Gates)
	for i := 0; i < cfg.Gates; i++ {
		x1 := cfg.Z0W + cfg.Z1W*0.85 + r.Float32()*(cfg.Z1W*0.15)
		y1 := r.Float32() * cfg.Z1H
		gate := addNode(ZoneAirside, NodeGate, x1, y1)
		nodes[gate].BaseServiceSec = 15
		nodes[gate].BaseQueueSec = 10
		nodes[gate].Capacity = 5

		x2 := cfg.Z0W + cfg.Z1W + r.Float32()*(cfg.Z2W*0.15)
		y2 := r.Float32() * cfg.Z2H
		plane := addNode(ZoneTarmac, NodePlane, x2, y2)
		gatePairs = append(gatePairs, [2]int{gate, plane})
	}

	// POIs helper
	addPOIs := func(z Zone, food, drink, wc, urinal, bench, social, calm int) {
		for i := 0; i < food; i++ {
			x, y := randPos(z)
			id := addNode(z, NodeFood, x, y)
			nodes[id].BaseServiceSec = 120
			nodes[id].BaseQueueSec = 60
			nodes[id].Capacity = 2
		}
		for i := 0; i < drink; i++ {
			x, y := randPos(z)
			id := addNode(z, NodeDrink, x, y)
			nodes[id].BaseServiceSec = 60
			nodes[id].BaseQueueSec = 20
			nodes[id].Capacity = 2
		}
		for i := 0; i < wc; i++ {
			x, y := randPos(z)
			id := addNode(z, NodeWC, x, y)
			nodes[id].BaseServiceSec = 60 // Stall: can do both pee/poo
			nodes[id].BaseQueueSec = 15
			nodes[id].Capacity = 3
		}
		for i := 0; i < urinal; i++ {
			x, y := randPos(z)
			id := addNode(z, NodeUrinal, x, y)
			nodes[id].BaseServiceSec = 20 // Faster, pee only
			nodes[id].BaseQueueSec = 10
			nodes[id].Capacity = 4
		}
		for i := 0; i < bench; i++ {
			x, y := randPos(z)
			id := addNode(z, NodeBench, x, y)
			nodes[id].BaseServiceSec = 180
			nodes[id].BaseQueueSec = 0
			nodes[id].Capacity = 10
		}
		for i := 0; i < social; i++ {
			x, y := randPos(z)
			id := addNode(z, NodeSocialSpot, x, y)
			nodes[id].BaseServiceSec = 120
			nodes[id].BaseQueueSec = 0
			nodes[id].Capacity = 8
		}
		for i := 0; i < calm; i++ {
			x, y := randPos(z)
			id := addNode(z, NodeCalmSpot, x, y)
			nodes[id].BaseServiceSec = 60
			nodes[id].BaseQueueSec = 0
			nodes[id].Capacity = 6
		}
	}

	addPOIs(ZoneLandside, cfg.FoodZone0, cfg.DrinkZone0, cfg.WCZone0, cfg.UrinalZone0, cfg.BenchZone0, cfg.SocialZone0, cfg.CalmZone0)
	addPOIs(ZoneAirside, cfg.FoodZone1, cfg.DrinkZone1, cfg.WCZone1, cfg.UrinalZone1, cfg.BenchZone1, cfg.SocialZone1, cfg.CalmZone1)

	airport := &Airport{
		Nodes: nodes,
		Adj:   make([][]Edge, len(nodes)),
	}

	// Connect within zones using KNN
	buildKNNGraph(airport, ZoneLandside, cfg.KNearest)
	buildKNNGraph(airport, ZoneAirside, cfg.KNearest)
	buildKNNGraph(airport, ZoneTarmac, cfg.KNearest)

	// Add one-way edges for security and gates
	for _, p := range secPairs {
		entry, exit := p[0], p[1]
		airport.Adj[entry] = append(airport.Adj[entry], Edge{
			To:     exit,
			Length: 5,
			OneWay: true,
		})
	}
	for _, p := range gatePairs {
		gate, plane := p[0], p[1]
		airport.Adj[gate] = append(airport.Adj[gate], Edge{
			To:     plane,
			Length: 10,
			OneWay: true,
		})
	}

	airport.buildIndex()
	airport.Dist = AllPairsDijkstra(airport)

	return airport
}

// buildIndex creates the ByTypeZone lookup map.
func (a *Airport) buildIndex() {
	a.ByTypeZone = map[Zone]map[NodeType][]int{
		ZoneLandside: {},
		ZoneAirside:  {},
		ZoneTarmac:   {},
	}
	for i := range a.Nodes {
		n := a.Nodes[i]
		if a.ByTypeZone[n.Zone] == nil {
			a.ByTypeZone[n.Zone] = map[NodeType][]int{}
		}
		a.ByTypeZone[n.Zone][n.Type] = append(a.ByTypeZone[n.Zone][n.Type], n.ID)
	}
}

// buildKNNGraph connects nodes within a zone using k-nearest neighbors.
func buildKNNGraph(airport *Airport, zone Zone, k int) {
	var ids []int
	for i := range airport.Nodes {
		if airport.Nodes[i].Zone == zone {
			ids = append(ids, airport.Nodes[i].ID)
		}
	}

	for _, u := range ids {
		type candidate struct {
			v  int
			d2 float32
		}
		cands := make([]candidate, 0, len(ids)-1)
		for _, v := range ids {
			if v == u {
				continue
			}
			cands = append(cands, candidate{v: v, d2: dist2(airport.Nodes[u], airport.Nodes[v])})
		}

		// Sort by distance (insertion sort for small lists)
		for i := 1; i < len(cands); i++ {
			j := i
			for j > 0 && cands[j-1].d2 > cands[j].d2 {
				cands[j-1], cands[j] = cands[j], cands[j-1]
				j--
			}
		}

		if len(cands) > k {
			cands = cands[:k]
		}

		for _, c := range cands {
			l := dist(airport.Nodes[u], airport.Nodes[c.v])
			airport.Adj[u] = append(airport.Adj[u], Edge{To: c.v, Length: l, OneWay: false})
			airport.Adj[c.v] = append(airport.Adj[c.v], Edge{To: u, Length: l, OneWay: false})
		}
	}
}

// dist2 returns squared distance between two nodes.
func dist2(a, b Node) float32 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}

// dist returns distance between two nodes.
func dist(a, b Node) float32 {
	return float32(math.Sqrt(float64(dist2(a, b))))
}

