package airport

import (
	"math"
	"math/rand"
)

// GenerateCfg holds configuration for airport generation.
type GenerateCfg struct {
	Seed int64

	// Grid dimensions in meters (cells are 1m x 1m)
	// Outside zone (drop-off area)
	ZOutW int // Outside zone width in cells/meters
	ZOutH int // Outside zone height in cells/meters

	// Landside zone (zone 0)
	Z0W int // Landside width in cells/meters

	// Airside zone (zone 1)
	Z1W int // Airside width in cells/meters

	// Height is shared across all zones
	Height int // Total height in cells/meters

	// Drop-off points
	BusDrops  int
	CarDrops  int
	TaxiDrops int
	Entrances int

	// Critical infrastructure
	Checkins   int
	Securities int
	Gates      int

	// POIs per zone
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

	// Spacing constraints (in cells)
	MinPOIDist int // Minimum distance between POIs of same type

	// Thermal configuration
	Thermal ThermalConfig

	// Orientation transforms for training variation
	FlipHorizontal bool // Flip left-right
	FlipVertical   bool // Flip top-bottom
	SwapXY         bool // Swap X and Y (rotate 90°)
}

// NodeVisualRadius is the visual radius of POI/critical nodes in map units.
// Used by both generation (for spacing) and UI (for rendering).
const NodeVisualRadius float32 = 0.4

// WaypointVisualRadius is the visual radius of waypoint nodes.
const WaypointVisualRadius float32 = 0.2

// DefaultGenerateCfg returns sensible defaults for airport generation.
func DefaultGenerateCfg() GenerateCfg {
	return GenerateCfg{
		Seed: 42,

		// Grid dimensions: 100m x 30m total
		// Outside: 15m x 30m (450 cells)
		ZOutW: 15,
		ZOutH: 30,
		// Landside: 35m x 30m (1,050 cells)
		Z0W: 35,
		// Airside: 50m x 30m (1,500 cells)
		Z1W: 50,
		// Total height
		Height: 30,

		// Drop-off points
		BusDrops:  1,
		CarDrops:  1,
		TaxiDrops: 1,
		Entrances: 3,

		// Critical infrastructure
		Checkins:   4,
		Securities: 3,
		Gates:      6,

		// POIs
		FoodZone0:   3,
		DrinkZone0:  3,
		WCZone0:     2,
		BenchZone0:  3,
		SocialZone0: 1,
		CalmZone0:   1,

		FoodZone1:   4,
		DrinkZone1:  4,
		WCZone1:     2,
		BenchZone1:  4,
		SocialZone1: 1,
		CalmZone1:   1,

		// Spacing: minimum 5 cells between same-type POIs
		MinPOIDist: 5,

		// Thermal defaults
		Thermal: DefaultThermalConfig(),
	}
}

// GridGenerateResult contains the generated airport and grid.
type GridGenerateResult struct {
	Airport *Airport
	Grid    *Grid
}

// Generate creates a new airport from the given configuration.
// This is the new grid-based generation.
func Generate(cfg GenerateCfg) *Airport {
	result := GenerateWithGrid(cfg)
	return result.Airport
}

// GenerateWithGrid creates a new airport and returns both Airport and Grid.
func GenerateWithGrid(cfg GenerateCfg) *GridGenerateResult {
	rng := rand.New(rand.NewSource(cfg.Seed))

	// Create grid
	totalWidth := cfg.ZOutW + cfg.Z0W + cfg.Z1W
	grid := NewGrid(totalWidth, cfg.Height, 1.0) // 1m cells

	// Set zone boundaries
	grid.SetZoneBoundaries(cfg.ZOutW, cfg.ZOutW+cfg.Z0W)

	// Initialize nodes slice - one node per cell (all are waypoints initially)
	nodes := make([]Node, grid.TotalCells())
	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			id := grid.CellToID(x, y)
			worldX, worldY := grid.CellToWorld(x, y)
			nodes[id] = Node{
				ID:   id,
				Zone: grid.Cells[y][x].Zone,
				Type: NodeWaypoint,
				X:    worldX,
				Y:    worldY,
			}
			grid.Cells[y][x].NodeID = id
			grid.Cells[y][x].POIType = NodeWaypoint
		}
	}

	// Helper to place a POI at a specific cell
	placePOI := func(x, y int, nodeType NodeType, serviceSec float32, capacity int) int {
		if !grid.IsValid(x, y) || !grid.Cells[y][x].Walkable {
			return -1
		}
		id := grid.CellToID(x, y)
		nodes[id].Type = nodeType
		nodes[id].BaseServiceSec = serviceSec
		nodes[id].Capacity = capacity
		grid.Cells[y][x].POIType = nodeType
		return id
	}

	// Helper to find a random valid position in a zone
	findRandomCell := func(zone Zone, margin int) (int, int, bool) {
		var minX, maxX int
		switch zone {
		case ZoneOutside:
			minX, maxX = margin, cfg.ZOutW-margin
		case ZoneLandside:
			minX, maxX = cfg.ZOutW+margin, cfg.ZOutW+cfg.Z0W-margin
		case ZoneAirside:
			minX, maxX = cfg.ZOutW+cfg.Z0W+margin, totalWidth-margin
		}

		if minX >= maxX || margin >= cfg.Height/2 {
			return 0, 0, false
		}

		for attempt := 0; attempt < 100; attempt++ {
			x := minX + rng.Intn(maxX-minX)
			y := margin + rng.Intn(cfg.Height-2*margin)
			if grid.IsWalkable(x, y) && grid.Cells[y][x].POIType == NodeWaypoint {
				return x, y, true
			}
		}
		return 0, 0, false
	}

	// Helper to check minimum distance from same-type POIs
	isFarEnough := func(x, y int, nodeType NodeType, minDist int) bool {
		for dy := -minDist; dy <= minDist; dy++ {
			for dx := -minDist; dx <= minDist; dx++ {
				nx, ny := x+dx, y+dy
				if !grid.IsValid(nx, ny) {
					continue
				}
				if grid.Cells[ny][nx].POIType == nodeType {
					return false
				}
			}
		}
		return true
	}

	// Helper to place POI with spacing constraint
	placePOIWithSpacing := func(zone Zone, nodeType NodeType, serviceSec float32, capacity int) int {
		for attempt := 0; attempt < 200; attempt++ {
			x, y, ok := findRandomCell(zone, 2)
			if !ok {
				continue
			}
			if !isFarEnough(x, y, nodeType, cfg.MinPOIDist) {
				continue
			}
			return placePOI(x, y, nodeType, serviceSec, capacity)
		}
		return -1
	}

	// === OUTSIDE ZONE ===
	// Drop spots on the left edge
	dropNodes := make([]int, 0, cfg.BusDrops+cfg.CarDrops+cfg.TaxiDrops)

	placeDropSpots := func(count int, nodeType NodeType) {
		for i := 0; i < count; i++ {
			x := 1 + rng.Intn(cfg.ZOutW/2)
			yBase := (i + 1) * cfg.Height / (count + 1)
			y := clampInt(yBase+rng.Intn(3)-1, 1, cfg.Height-2)
			if id := placePOI(x, y, nodeType, 0, 0); id >= 0 {
				dropNodes = append(dropNodes, id)
			}
		}
	}

	placeDropSpots(cfg.BusDrops, NodeBusDrop)
	placeDropSpots(cfg.CarDrops, NodeCarDrop)
	placeDropSpots(cfg.TaxiDrops, NodeTaxiDrop)

	// Entrances at the boundary between outside and landside (in landside zone)
	entranceNodes := make([]int, 0, cfg.Entrances)
	for i := 0; i < cfg.Entrances; i++ {
		x := cfg.ZOutW // First cell of landside zone
		y := (i + 1) * cfg.Height / (cfg.Entrances + 1)
		y = clampInt(y, 1, cfg.Height-2)
		if id := placePOI(x, y, NodeEntrance, 0, 0); id >= 0 {
			entranceNodes = append(entranceNodes, id)
		}
	}

	// === LANDSIDE ZONE ===
	// Check-ins near the entrance (left side of landside)
	for i := 0; i < cfg.Checkins; i++ {
		x := cfg.ZOutW + 3 + rng.Intn(cfg.Z0W/4)
		y := (i + 1) * cfg.Height / (cfg.Checkins + 1)
		y = clampInt(y+rng.Intn(3)-1, 2, cfg.Height-3)
		placePOI(x, y, NodeCheckin, 60, 0)
	}

	// Security entries at the boundary between landside and airside
	secPairs := make([][2]int, 0, cfg.Securities)
	for i := 0; i < cfg.Securities; i++ {
		// Entry on landside
		x0 := cfg.ZOutW + cfg.Z0W - 2
		y0 := (i + 1) * cfg.Height / (cfg.Securities + 1)
		y0 = clampInt(y0, 2, cfg.Height-3)
		entry := placePOI(x0, y0, NodeSecurityEntry, 120, 0)

		// Exit on airside
		x1 := cfg.ZOutW + cfg.Z0W + 1
		y1 := y0
		exit := placePOI(x1, y1, NodeSecurityExit, 0, 0)

		if entry >= 0 && exit >= 0 {
			secPairs = append(secPairs, [2]int{entry, exit})
		}
	}

	// === AIRSIDE ZONE ===
	// Gates on the walls (top, right, bottom - not left where security is)
	gateNodes := make([]int, 0, cfg.Gates)

	// Distribute gates
	topGates := cfg.Gates / 3
	rightGates := cfg.Gates / 3
	bottomGates := cfg.Gates - topGates - rightGates

	// Top wall gates
	airsideStart := cfg.ZOutW + cfg.Z0W
	for i := 0; i < topGates; i++ {
		x := airsideStart + 10 + (i * (cfg.Z1W - 15) / (topGates + 1))
		y := 1
		if id := placePOI(x, y, NodeGate, 15, 0); id >= 0 {
			gateNodes = append(gateNodes, id)
		}
	}

	// Right wall gates
	for i := 0; i < rightGates; i++ {
		x := totalWidth - 2
		y := 3 + (i * (cfg.Height - 6) / (rightGates + 1))
		if id := placePOI(x, y, NodeGate, 15, 0); id >= 0 {
			gateNodes = append(gateNodes, id)
		}
	}

	// Bottom wall gates
	for i := 0; i < bottomGates; i++ {
		x := airsideStart + 10 + (i * (cfg.Z1W - 15) / (bottomGates + 1))
		y := cfg.Height - 2
		if id := placePOI(x, y, NodeGate, 15, 0); id >= 0 {
			gateNodes = append(gateNodes, id)
		}
	}

	// === POIs ===
	// Landside POIs
	for i := 0; i < cfg.FoodZone0; i++ {
		placePOIWithSpacing(ZoneLandside, NodeFood, 0, 5)
	}
	for i := 0; i < cfg.DrinkZone0; i++ {
		placePOIWithSpacing(ZoneLandside, NodeDrink, 0, 5)
	}
	for i := 0; i < cfg.WCZone0; i++ {
		placePOIWithSpacing(ZoneLandside, NodeWC, 0, 3)
	}
	for i := 0; i < cfg.BenchZone0; i++ {
		placePOIWithSpacing(ZoneLandside, NodeBench, 0, 10)
	}
	for i := 0; i < cfg.SocialZone0; i++ {
		placePOIWithSpacing(ZoneLandside, NodeSocialSpot, 0, 8)
	}
	for i := 0; i < cfg.CalmZone0; i++ {
		placePOIWithSpacing(ZoneLandside, NodeCalmSpot, 0, 6)
	}
	// Smoking area in landside
	placePOIWithSpacing(ZoneLandside, NodeSmokingArea, 0, 8)

	// Airside POIs
	for i := 0; i < cfg.FoodZone1; i++ {
		placePOIWithSpacing(ZoneAirside, NodeFood, 0, 5)
	}
	for i := 0; i < cfg.DrinkZone1; i++ {
		placePOIWithSpacing(ZoneAirside, NodeDrink, 0, 5)
	}
	for i := 0; i < cfg.WCZone1; i++ {
		placePOIWithSpacing(ZoneAirside, NodeWC, 0, 3)
	}
	for i := 0; i < cfg.BenchZone1; i++ {
		placePOIWithSpacing(ZoneAirside, NodeBench, 0, 10)
	}
	for i := 0; i < cfg.SocialZone1; i++ {
		placePOIWithSpacing(ZoneAirside, NodeSocialSpot, 0, 8)
	}
	for i := 0; i < cfg.CalmZone1; i++ {
		placePOIWithSpacing(ZoneAirside, NodeCalmSpot, 0, 6)
	}
	// Smoking area in airside
	placePOIWithSpacing(ZoneAirside, NodeSmokingArea, 0, 8)

	// Build adjacency from grid (8-way connections)
	adj := make([][]Edge, len(nodes))
	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			if !grid.Cells[y][x].Walkable {
				continue
			}
			id := grid.CellToID(x, y)
			neighbors := grid.Neighbors(id)
			for _, n := range neighbors {
				adj[id] = append(adj[id], Edge{
					To:     n.ID,
					Length: n.Dist,
					OneWay: false,
				})
			}
		}
	}

	// Add one-way edges: drop → entrance
	for _, dropID := range dropNodes {
		for _, entranceID := range entranceNodes {
			dx, dy := grid.IDToCell(dropID)
			ex, ey := grid.IDToCell(entranceID)
			worldDX, worldDY := grid.CellToWorld(dx, dy)
			worldEX, worldEY := grid.CellToWorld(ex, ey)
			ddx := worldEX - worldDX
			ddy := worldEY - worldDY
			dist := float32(ddx*ddx + ddy*ddy)
			if dist > 0 {
				dist = float32(math.Sqrt(float64(dist)))
			}
			adj[dropID] = append(adj[dropID], Edge{
				To:     entranceID,
				Length: dist,
				OneWay: true,
			})
		}
	}

	// Add one-way edges: security entry → exit
	for _, pair := range secPairs {
		entry, exit := pair[0], pair[1]
		adj[entry] = append(adj[entry], Edge{
			To:     exit,
			Length: grid.CellSize * 3, // ~3m through security
			OneWay: true,
		})
	}

	// Apply orientation transforms
	if cfg.FlipHorizontal || cfg.FlipVertical || cfg.SwapXY {
		totalW := float32(totalWidth) * grid.CellSize
		totalH := float32(cfg.Height) * grid.CellSize

		for i := range nodes {
			n := &nodes[i]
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

	// Create airport
	airport := &Airport{
		Nodes: nodes,
		Adj:   adj,
	}
	airport.buildIndex()

	// Place radiators and calculate temperatures
	grid.PlaceRadiators(cfg.Thermal, rng)
	grid.CalculateTemperatures()

	// Note: We don't precompute all-pairs distances anymore.
	// The PathCache will handle this on-demand with parallel computation.
	airport.Dist = nil

	return &GridGenerateResult{
		Airport: airport,
		Grid:    grid,
	}
}

// clampInt constrains x to the range [min, max].
func clampInt(x, min, max int) int {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}
