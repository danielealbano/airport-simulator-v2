package airport

import (
	"math"
	"math/rand"
)

// GenerateCfg holds configuration for airport generation.
type GenerateCfg struct {
	Seed int64

	// Outside zone (drop-off area)
	ZOutW, ZOutH   float32
	BusDrops       int
	CarDrops       int
	TaxiDrops      int
	Entrances      int
	WaypointsZoneO int

	// Landside zone (zone 0)
	WaypointsZone0 int
	Z0W, Z0H       float32

	// Airside zone (zone 1)
	WaypointsZone1 int
	Z1W, Z1H       float32

	Checkins   int
	Securities int
	Gates      int

	FoodZone0   int
	DrinkZone0  int
	WCZone0     int
	BenchZone0  int
	SocialZone0 int
	CalmZone0   int

	FoodZone1   int
	DrinkZone1  int
	WCZone1     int
	BenchZone1  int
	SocialZone1 int
	CalmZone1   int

	// KNN connectivity
	KNearest int

	// Spacing constraints
	MinNodeDist     float32 // Minimum distance between any two nodes
	MinCriticalDist float32 // Minimum distance from critical nodes (gates, security, checkins)
	MinSameTypeDist float32 // Minimum distance between nodes of the same type

	// Orientation transforms for training variation
	FlipHorizontal bool // Flip left-right
	FlipVertical   bool // Flip top-bottom
	SwapXY         bool // Swap X and Y (rotate 90°)
}

// NodeVisualRadius is the visual radius of POI/critical nodes in map units.
// Used by both generation (for spacing) and UI (for rendering).
const NodeVisualRadius float32 = 4.0

// WaypointVisualRadius is the visual radius of waypoint nodes.
const WaypointVisualRadius float32 = 2.0

// DefaultGenerateCfg returns sensible defaults for airport generation.
func DefaultGenerateCfg() GenerateCfg {
	return GenerateCfg{
		Seed: 42,

		// Outside zone - wider to accommodate drop-off spacing
		ZOutW:          80,
		ZOutH:          240,
		BusDrops:       1,
		CarDrops:       1,
		TaxiDrops:      1,
		Entrances:      3,
		WaypointsZoneO: 10,

		// Landside - large enough for all POIs with proper spacing
		WaypointsZone0: 50,
		Z0W:            350,
		Z0H:            280,

		// Airside - larger for gates and POIs
		WaypointsZone1: 60,
		Z1W:            450,
		Z1H:            320,

		Checkins:   8,
		Securities: 3,
		Gates:      8,

		FoodZone0:   3,
		DrinkZone0:  3,
		WCZone0:     3,
		BenchZone0:  4,
		SocialZone0: 2,
		CalmZone0:   2,

		FoodZone1:   4,
		DrinkZone1:  4,
		WCZone1:     3,
		BenchZone1:  5,
		SocialZone1: 2,
		CalmZone1:   2,

		KNearest: 5,

		// Spacing: 4× visual radius ensures a gap equal to the node diameter
		MinNodeDist:     4 * NodeVisualRadius, // 24 units - gap of 2× radius between edges
		MinCriticalDist: 5 * NodeVisualRadius, // 30 units - extra space around gates/security/checkins
		MinSameTypeDist: 4 * NodeVisualRadius, // 24 units - same-type nodes well separated
	}
}

// Generate creates a new airport from the given configuration.
func Generate(cfg GenerateCfg) *Airport {
	r := rand.New(rand.NewSource(cfg.Seed))
	nodes := make([]Node, 0, 512)

	placer := newPlacementHelper(cfg, nodes, r)
	const maxPlacementAttempts = 500 // High number to handle tight spacing constraints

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
			Cuisine:        -1, // Default: not a food node
		})
		placer.update(nodes)
		return id
	}

	// Helper to add a spaced node, returns -1 if placement failed
	addSpacedNode := func(z Zone, t NodeType) int {
		x, y, ok := placer.findSpacedPosition(z, t, maxPlacementAttempts)
		if !ok {
			return -1
		}
		return addNode(z, t, x, y)
	}

	// === OUTSIDE ZONE ===
	// Drop spots placed with spacing constraints
	dropNodes := make([]int, 0, cfg.BusDrops+cfg.CarDrops+cfg.TaxiDrops)

	for i := 0; i < cfg.BusDrops; i++ {
		if id := addSpacedNode(ZoneOutside, NodeBusDrop); id >= 0 {
			dropNodes = append(dropNodes, id)
		}
	}
	for i := 0; i < cfg.CarDrops; i++ {
		if id := addSpacedNode(ZoneOutside, NodeCarDrop); id >= 0 {
			dropNodes = append(dropNodes, id)
		}
	}
	for i := 0; i < cfg.TaxiDrops; i++ {
		if id := addSpacedNode(ZoneOutside, NodeTaxiDrop); id >= 0 {
			dropNodes = append(dropNodes, id)
		}
	}

	// Waypoints in outside zone
	for i := 0; i < cfg.WaypointsZoneO; i++ {
		addSpacedNode(ZoneOutside, NodeWaypoint)
	}

	// Entrances on left wall of landside (connecting outside to landside)
	// Positioned with enough margin from outside zone nodes
	entranceNodes := make([]int, 0, cfg.Entrances)
	entranceMargin := cfg.MinNodeDist + NodeVisualRadius // Extra buffer from zone edge
	for i := 0; i < cfg.Entrances; i++ {
		x := cfg.ZOutW + entranceMargin
		yBase := (float32(i)+0.5)/float32(cfg.Entrances)*cfg.Z0H + (r.Float32()-0.5)*10
		y := clamp32(yBase, entranceMargin, cfg.Z0H-entranceMargin)
		// Try to find valid Y with small adjustments if needed
		found := false
		for attempt := 0; attempt < maxPlacementAttempts; attempt++ {
			if placer.isValidPosition(x, y, NodeEntrance) {
				found = true
				break
			}
			y = clamp32(yBase+(r.Float32()-0.5)*cfg.MinNodeDist, entranceMargin, cfg.Z0H-entranceMargin)
		}
		if found {
			id := addNode(ZoneLandside, NodeEntrance, x, y)
			entranceNodes = append(entranceNodes, id)
		}
	}

	// === CRITICAL INFRASTRUCTURE FIRST ===
	// Security: entry in landside, exit in airside (one-way)
	// Placed first so waypoints respect their positions
	secPairs := make([][2]int, 0, cfg.Securities)
	securityBuffer := cfg.MinNodeDist // Buffer from zone edge for security nodes
	margin := cfg.MinNodeDist
	for i := 0; i < cfg.Securities; i++ {
		// Security entries at right edge of landside
		x0 := cfg.ZOutW + cfg.Z0W - securityBuffer
		yBase := (float32(i)+0.5)/float32(cfg.Securities)*cfg.Z0H + (r.Float32()-0.5)*10
		y0 := clamp32(yBase, margin, cfg.Z0H-margin)
		// Try to find valid Y with small adjustments
		foundEntry := false
		for attempt := 0; attempt < maxPlacementAttempts; attempt++ {
			if placer.isValidPosition(x0, y0, NodeSecurityEntry) {
				foundEntry = true
				break
			}
			y0 = clamp32(yBase+(r.Float32()-0.5)*cfg.MinNodeDist, margin, cfg.Z0H-margin)
		}
		if !foundEntry {
			continue
		}
		entry := addNode(ZoneLandside, NodeSecurityEntry, x0, y0)
		nodes[entry].BaseServiceSec = 120
		nodes[entry].BaseQueueSec = 60
		nodes[entry].Capacity = 3

		// Security exits at left edge of airside
		x1 := cfg.ZOutW + cfg.Z0W + securityBuffer
		y1 := y0
		if y1 > cfg.Z1H-margin {
			y1 = cfg.Z1H - margin
		}
		// Validate exit position
		foundExit := false
		for attempt := 0; attempt < maxPlacementAttempts; attempt++ {
			if placer.isValidPosition(x1, y1, NodeSecurityExit) {
				foundExit = true
				break
			}
			y1 = clamp32(y0+(r.Float32()-0.5)*cfg.MinNodeDist, margin, cfg.Z1H-margin)
		}
		if !foundExit {
			continue
		}
		exit := addNode(ZoneAirside, NodeSecurityExit, x1, y1)

		secPairs = append(secPairs, [2]int{entry, exit})
	}

	// Check-ins - placed near the entrance side (left of landside)
	checkinMargin := cfg.MinNodeDist
	for i := 0; i < cfg.Checkins; i++ {
		xBase := cfg.ZOutW + checkinMargin + r.Float32()*cfg.Z0W*0.25 // Near entrance
		yBase := (float32(i)+0.5)/float32(cfg.Checkins)*cfg.Z0H + (r.Float32()-0.5)*10
		x, y := xBase, clamp32(yBase, checkinMargin, cfg.Z0H-checkinMargin)
		// Try to find valid position with small adjustments
		found := false
		for attempt := 0; attempt < maxPlacementAttempts; attempt++ {
			if placer.isValidPosition(x, y, NodeCheckin) {
				found = true
				break
			}
			x = cfg.ZOutW + checkinMargin + r.Float32()*cfg.Z0W*0.25
			y = clamp32(yBase+(r.Float32()-0.5)*cfg.MinNodeDist, checkinMargin, cfg.Z0H-checkinMargin)
		}
		if found {
			id := addNode(ZoneLandside, NodeCheckin, x, y)
			nodes[id].BaseServiceSec = 60
			nodes[id].BaseQueueSec = 30
			nodes[id].Capacity = 2
		}
	}

	// === LANDSIDE ZONE ===
	// Waypoints (placed after critical infrastructure)
	for i := 0; i < cfg.WaypointsZone0; i++ {
		addSpacedNode(ZoneLandside, NodeWaypoint)
	}

	// === AIRSIDE ZONE ===
	// Gates distributed strictly on 3 walls (top, right, bottom) of airside
	// Not on left wall where security exits are
	// Gates are placed FIRST (before waypoints) as critical infrastructure
	gateNodes := make([]int, 0, cfg.Gates)

	// Distribute gates across walls: divide evenly, extras to top/right
	gatesPerWall := cfg.Gates / 3
	extraGates := cfg.Gates % 3
	topGates := gatesPerWall
	rightGates := gatesPerWall
	bottomGates := gatesPerWall
	if extraGates > 0 {
		topGates++
		extraGates--
	}
	if extraGates > 0 {
		rightGates++
	}

	// Airside coordinates
	airsideLeft := cfg.ZOutW + cfg.Z0W
	airsideRight := airsideLeft + cfg.Z1W
	// Minimum X offset from landside border to keep gates away from security exits
	minXFromLeft := float32(50)
	wallMargin := float32(8)
	// How far from the wall edge a gate can be placed (flexibility for finding valid spot)
	wallFlex := float32(15)

	// Place gates on top wall (Y near top edge, X varies)
	for i := 0; i < topGates; i++ {
		posRatio := (float32(i) + 0.5) / float32(topGates)
		// X ranges from minXFromLeft to wall end, evenly distributed
		xRange := cfg.Z1W - minXFromLeft - wallMargin
		x := airsideLeft + minXFromLeft + posRatio*xRange
		y := wallMargin // Start at top edge

		if gx, gy, ok := placeGateWithRetry(placer, x, y, airsideLeft+minXFromLeft, airsideRight-wallMargin, wallMargin, wallMargin+wallFlex, maxPlacementAttempts, r); ok {
			id := addNode(ZoneAirside, NodeGate, gx, gy)
			nodes[id].BaseServiceSec = 15
			nodes[id].BaseQueueSec = 10
			nodes[id].Capacity = 5
			gateNodes = append(gateNodes, id)
		}
	}

	// Place gates on right wall (X near right edge, Y varies)
	for i := 0; i < rightGates; i++ {
		posRatio := (float32(i) + 0.5) / float32(rightGates)
		x := airsideRight - wallMargin // Start at right edge
		// Y ranges from margin to height-margin, evenly distributed
		yRange := cfg.Z1H - 2*wallMargin
		y := wallMargin + posRatio*yRange

		if gx, gy, ok := placeGateWithRetry(placer, x, y, airsideRight-wallMargin-wallFlex, airsideRight-wallMargin, wallMargin, cfg.Z1H-wallMargin, maxPlacementAttempts, r); ok {
			id := addNode(ZoneAirside, NodeGate, gx, gy)
			nodes[id].BaseServiceSec = 15
			nodes[id].BaseQueueSec = 10
			nodes[id].Capacity = 5
			gateNodes = append(gateNodes, id)
		}
	}

	// Place gates on bottom wall (Y near bottom edge, X varies)
	for i := 0; i < bottomGates; i++ {
		posRatio := (float32(i) + 0.5) / float32(bottomGates)
		// X ranges from minXFromLeft to wall end, evenly distributed
		xRange := cfg.Z1W - minXFromLeft - wallMargin
		x := airsideLeft + minXFromLeft + posRatio*xRange
		y := cfg.Z1H - wallMargin // Start at bottom edge

		if gx, gy, ok := placeGateWithRetry(placer, x, y, airsideLeft+minXFromLeft, airsideRight-wallMargin, cfg.Z1H-wallMargin-wallFlex, cfg.Z1H-wallMargin, maxPlacementAttempts, r); ok {
			id := addNode(ZoneAirside, NodeGate, gx, gy)
			nodes[id].BaseServiceSec = 15
			nodes[id].BaseQueueSec = 10
			nodes[id].Capacity = 5
			gateNodes = append(gateNodes, id)
		}
	}

	// Waypoints (placed after gates so they respect gate positions)
	for i := 0; i < cfg.WaypointsZone1; i++ {
		addSpacedNode(ZoneAirside, NodeWaypoint)
	}

	// POIs helper - places POIs with spacing constraints
	addPOIs := func(z Zone, food, drink, wc, bench, social, calm int) {
		addSpacedPOI := func(t NodeType, serviceSec, queueSec float32, cap int) int {
			id := addSpacedNode(z, t)
			if id >= 0 {
				nodes[id].BaseServiceSec = serviceSec
				nodes[id].BaseQueueSec = queueSec
				nodes[id].Capacity = cap
			}
			return id
		}
		for i := 0; i < food; i++ {
			id := addSpacedPOI(NodeFood, 120, 60, 2)
			if id >= 0 {
				nodes[id].Cuisine = int8(r.Intn(CuisineCount)) // Random cuisine type
			}
		}
		for i := 0; i < drink; i++ {
			addSpacedPOI(NodeDrink, 60, 20, 2)
		}
		for i := 0; i < wc; i++ {
			addSpacedPOI(NodeWC, 60, 15, 3)
		}
		for i := 0; i < bench; i++ {
			addSpacedPOI(NodeBench, 180, 0, 10)
		}
		for i := 0; i < social; i++ {
			addSpacedPOI(NodeSocialSpot, 120, 0, 8)
		}
		for i := 0; i < calm; i++ {
			addSpacedPOI(NodeCalmSpot, 60, 0, 6)
		}
	}

	addPOIs(ZoneLandside, cfg.FoodZone0, cfg.DrinkZone0, cfg.WCZone0, cfg.BenchZone0, cfg.SocialZone0, cfg.CalmZone0)
	addPOIs(ZoneAirside, cfg.FoodZone1, cfg.DrinkZone1, cfg.WCZone1, cfg.BenchZone1, cfg.SocialZone1, cfg.CalmZone1)

	// Smoking areas (1 per zone, landside and airside only)
	addSmokingArea := func(z Zone) {
		id := addSpacedNode(z, NodeSmokingArea)
		if id >= 0 {
			nodes[id].BaseServiceSec = 90
			nodes[id].BaseQueueSec = 0
			nodes[id].Capacity = 8
		}
	}
	addSmokingArea(ZoneLandside)
	addSmokingArea(ZoneAirside)

	airport := &Airport{
		Nodes: nodes,
		Adj:   make([][]Edge, len(nodes)),
	}

	// Connect within zones using KNN
	buildKNNGraph(airport, ZoneOutside, cfg.KNearest)
	buildKNNGraph(airport, ZoneLandside, cfg.KNearest)
	buildKNNGraph(airport, ZoneAirside, cfg.KNearest)

	// One-way edges: drops → nearest entrance
	for _, dropID := range dropNodes {
		nearest := findNearestNode(airport, dropID, entranceNodes)
		if nearest >= 0 {
			d := dist(airport.Nodes[dropID], airport.Nodes[nearest])
			airport.Adj[dropID] = append(airport.Adj[dropID], Edge{
				To:     nearest,
				Length: d,
				OneWay: true,
			})
		}
	}

	// One-way edges: security entry → exit
	for _, p := range secPairs {
		entry, exit := p[0], p[1]
		airport.Adj[entry] = append(airport.Adj[entry], Edge{
			To:     exit,
			Length: 5,
			OneWay: true,
		})
	}

	// Apply orientation transforms for training variation
	if cfg.FlipHorizontal || cfg.FlipVertical || cfg.SwapXY {
		totalW := cfg.ZOutW + cfg.Z0W + cfg.Z1W
		totalH := maxf(cfg.ZOutH, maxf(cfg.Z0H, cfg.Z1H))

		for i := range airport.Nodes {
			n := &airport.Nodes[i]

			if cfg.FlipHorizontal {
				n.X = totalW - n.X
			}
			if cfg.FlipVertical {
				n.Y = totalH - n.Y
			}
			if cfg.SwapXY {
				n.X, n.Y = n.Y, n.X
			}
		}
	}

	airport.buildIndex()
	airport.Dist = AllPairsDijkstra(airport)

	return airport
}

// findNearestNode finds the nearest node from targets to the given node.
func findNearestNode(airport *Airport, fromID int, targets []int) int {
	if len(targets) == 0 {
		return -1
	}
	minD := float32(math.MaxFloat32)
	nearest := -1
	from := airport.Nodes[fromID]
	for _, t := range targets {
		d := dist(from, airport.Nodes[t])
		if d < minD {
			minD = d
			nearest = t
		}
	}
	return nearest
}

// buildIndex creates the ByTypeZone lookup map.
func (a *Airport) buildIndex() {
	a.ByTypeZone = map[Zone]map[NodeType][]int{
		ZoneOutside:  {},
		ZoneLandside: {},
		ZoneAirside:  {},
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

// clamp32 clamps a value between min and max.
func clamp32(x, minV, maxV float32) float32 {
	if x < minV {
		return minV
	}
	if x > maxV {
		return maxV
	}
	return x
}

// maxf returns the larger of two float32 values.
func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// isCriticalType returns true if the node type is a critical infrastructure type.
func isCriticalType(t NodeType) bool {
	return t == NodeCheckin || t == NodeSecurityEntry || t == NodeSecurityExit || t == NodeGate
}

// placementHelper manages spaced node placement.
type placementHelper struct {
	cfg   GenerateCfg
	nodes []Node
	rng   *rand.Rand
}

// newPlacementHelper creates a placement helper.
func newPlacementHelper(cfg GenerateCfg, nodes []Node, rng *rand.Rand) *placementHelper {
	return &placementHelper{cfg: cfg, nodes: nodes, rng: rng}
}

// update updates the helper's node slice reference.
func (p *placementHelper) update(nodes []Node) {
	p.nodes = nodes
}

// findSpacedPosition finds a position respecting spacing constraints.
// Returns x, y and ok=true if found within maxAttempts.
func (p *placementHelper) findSpacedPosition(z Zone, t NodeType, maxAttempts int) (float32, float32, bool) {
	for attempt := 0; attempt < maxAttempts; attempt++ {
		x, y := p.randPosInZone(z)
		if p.isValidPosition(x, y, t) {
			return x, y, true
		}
	}
	return 0, 0, false
}

// randPosInZone returns a random position within a zone.
func (p *placementHelper) randPosInZone(z Zone) (float32, float32) {
	switch z {
	case ZoneOutside:
		return p.rng.Float32() * p.cfg.ZOutW, p.rng.Float32() * p.cfg.ZOutH
	case ZoneLandside:
		return p.cfg.ZOutW + (p.rng.Float32() * p.cfg.Z0W), p.rng.Float32() * p.cfg.Z0H
	case ZoneAirside:
		return p.cfg.ZOutW + p.cfg.Z0W + (p.rng.Float32() * p.cfg.Z1W), p.rng.Float32() * p.cfg.Z1H
	default:
		return 0, 0
	}
}

// isValidPosition checks if a position satisfies all spacing constraints.
func (p *placementHelper) isValidPosition(x, y float32, nodeType NodeType) bool {
	for _, n := range p.nodes {
		d := distXY(x, y, n.X, n.Y)

		// Security exit is allowed to be close to security entry (they're a pair)
		if nodeType == NodeSecurityExit && n.Type == NodeSecurityEntry {
			continue
		}

		// Check minimum global distance
		if d < p.cfg.MinNodeDist {
			return false
		}

		// Check distance from critical nodes (for non-critical POI placement)
		if !isCriticalType(nodeType) && isCriticalType(n.Type) {
			if d < p.cfg.MinCriticalDist {
				return false
			}
		}

		// Check same-type distance
		if nodeType == n.Type && d < p.cfg.MinSameTypeDist {
			return false
		}
	}
	return true
}

// distXY returns distance between two points.
func distXY(x1, y1, x2, y2 float32) float32 {
	dx := x1 - x2
	dy := y1 - y2
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

// placeGateWithRetry tries to find a valid position for a gate within the specified bounds.
// Returns (x, y, true) if a valid position was found, (0, 0, false) otherwise.
func placeGateWithRetry(placer *placementHelper, x, y, minX, maxX, minY, maxY float32, maxAttempts int, rng *rand.Rand) (float32, float32, bool) {
	// First check if the initial position is valid
	if placer.isValidPosition(x, y, NodeGate) {
		return x, y, true
	}

	// Try small adjustments within bounds
	for attempt := 0; attempt < maxAttempts; attempt++ {
		testX := clamp32(x+(rng.Float32()-0.5)*20, minX, maxX)
		testY := clamp32(y+(rng.Float32()-0.5)*10, minY, maxY)
		if placer.isValidPosition(testX, testY, NodeGate) {
			return testX, testY, true
		}
	}

	// Could not find valid position - skip this gate
	return 0, 0, false
}
