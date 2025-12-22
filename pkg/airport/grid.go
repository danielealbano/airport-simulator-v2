package airport

import (
	"container/heap"
	"math"
	"math/rand"
)

// Grid represents a cell-based airport layout.
type Grid struct {
	Width    int     // Number of cells in X direction
	Height   int     // Number of cells in Y direction
	CellSize float32 // Size of each cell in meters (default 1.0)

	// Cells stores the cell data in row-major order: Cells[y][x]
	Cells [][]Cell

	// Radiators for thermal simulation
	Radiators []Radiator

	// Base temperature (outside temp, no heating)
	BaseTemp float32

	// Zone boundaries in cell coordinates
	OutsideMaxX  int // Outside zone: [0, OutsideMaxX)
	LandsideMaxX int // Landside zone: [OutsideMaxX, LandsideMaxX)
	// Airside zone: [LandsideMaxX, Width)
}

// Cell represents a single cell in the grid.
type Cell struct {
	Zone        Zone
	POIType     NodeType // NodeWaypoint if just walkable, specific type if POI
	NodeID      int      // ID in the Airport.Nodes array (-1 if not a POI)
	Temperature float32  // Current temperature at this cell
	Walkable    bool     // Can agents walk here?
}

// Radiator represents a heat source in the airport.
type Radiator struct {
	CellX, CellY int
	Power        float32 // Heat contribution at center (degrees)
	Radius       float32 // Effect radius in cells
}

// ThermalConfig holds configuration for thermal simulation.
type ThermalConfig struct {
	BaseTemp            float32 // Temperature without heating (e.g., 15°C)
	TargetTemp          float32 // Comfortable target temp (e.g., 21°C)
	SqMetersPerRadiator float32 // One radiator every X square meters (e.g., 16 = 1 radiator per 16m²)
	MinRadiatorPower    float32 // Minimum power per radiator
	MinRadiatorDist     float32 // Minimum distance between radiators in cells
}

// DefaultThermalConfig returns sensible defaults for thermal simulation.
func DefaultThermalConfig() ThermalConfig {
	return ThermalConfig{
		BaseTemp:            15.0,
		TargetTemp:          21.0,
		SqMetersPerRadiator: 16.0, // 1 radiator every 16m² (4x4 area)
		MinRadiatorPower:    10.0, // Minimum 10 degrees - ensures visible heat from every radiator
		MinRadiatorDist:     10.0, // At least 10 cells (10m) between radiators
	}
}

// NewGrid creates a new grid with the given dimensions.
func NewGrid(width, height int, cellSize float32) *Grid {
	cells := make([][]Cell, height)
	for y := 0; y < height; y++ {
		cells[y] = make([]Cell, width)
		for x := 0; x < width; x++ {
			cells[y][x] = Cell{
				Zone:     ZoneOutside,
				POIType:  NodeWaypoint,
				NodeID:   -1,
				Walkable: true,
			}
		}
	}
	return &Grid{
		Width:    width,
		Height:   height,
		CellSize: cellSize,
		Cells:    cells,
	}
}

// CellToID converts cell coordinates to a waypoint ID.
// ID = y * width + x
func (g *Grid) CellToID(x, y int) int {
	return y*g.Width + x
}

// IDToCell converts a waypoint ID to cell coordinates.
func (g *Grid) IDToCell(id int) (x, y int) {
	y = id / g.Width
	x = id % g.Width
	return
}

// CellToWorld converts cell coordinates to world coordinates (cell center).
func (g *Grid) CellToWorld(cellX, cellY int) (worldX, worldY float32) {
	worldX = (float32(cellX) + 0.5) * g.CellSize
	worldY = (float32(cellY) + 0.5) * g.CellSize
	return
}

// WorldToCell converts world coordinates to cell coordinates.
func (g *Grid) WorldToCell(worldX, worldY float32) (cellX, cellY int) {
	cellX = int(worldX / g.CellSize)
	cellY = int(worldY / g.CellSize)
	// Clamp to grid bounds
	if cellX < 0 {
		cellX = 0
	}
	if cellX >= g.Width {
		cellX = g.Width - 1
	}
	if cellY < 0 {
		cellY = 0
	}
	if cellY >= g.Height {
		cellY = g.Height - 1
	}
	return
}

// IsValid returns true if the cell coordinates are within bounds.
func (g *Grid) IsValid(x, y int) bool {
	return x >= 0 && x < g.Width && y >= 0 && y < g.Height
}

// IsWalkable returns true if the cell at (x, y) is walkable.
func (g *Grid) IsWalkable(x, y int) bool {
	if !g.IsValid(x, y) {
		return false
	}
	return g.Cells[y][x].Walkable
}

// GetZone returns the zone for the given cell coordinates.
func (g *Grid) GetZone(x, y int) Zone {
	if !g.IsValid(x, y) {
		return ZoneOutside
	}
	return g.Cells[y][x].Zone
}

// SetZoneBoundaries sets the X boundaries for each zone.
func (g *Grid) SetZoneBoundaries(outsideMaxX, landsideMaxX int) {
	g.OutsideMaxX = outsideMaxX
	g.LandsideMaxX = landsideMaxX

	// Update all cells with their zone
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			if x < outsideMaxX {
				g.Cells[y][x].Zone = ZoneOutside
			} else if x < landsideMaxX {
				g.Cells[y][x].Zone = ZoneLandside
			} else {
				g.Cells[y][x].Zone = ZoneAirside
			}
		}
	}
}

// TotalCells returns the total number of cells in the grid.
func (g *Grid) TotalCells() int {
	return g.Width * g.Height
}

// 8-way direction offsets: N, NE, E, SE, S, SW, W, NW
var directions = [][2]int{
	{0, -1},  // N
	{1, -1},  // NE
	{1, 0},   // E
	{1, 1},   // SE
	{0, 1},   // S
	{-1, 1},  // SW
	{-1, 0},  // W
	{-1, -1}, // NW
}

// Neighbors returns walkable neighbor cell IDs with their distances.
func (g *Grid) Neighbors(id int) []struct {
	ID   int
	Dist float32
} {
	x, y := g.IDToCell(id)
	result := make([]struct {
		ID   int
		Dist float32
	}, 0, 8)

	for _, dir := range directions {
		nx, ny := x+dir[0], y+dir[1]
		if !g.IsWalkable(nx, ny) {
			continue
		}

		// Calculate distance: 1.0 for cardinal, sqrt(2) for diagonal
		dist := g.CellSize
		if dir[0] != 0 && dir[1] != 0 {
			dist = g.CellSize * 1.41421356 // sqrt(2)
		}

		result = append(result, struct {
			ID   int
			Dist float32
		}{
			ID:   g.CellToID(nx, ny),
			Dist: dist,
		})
	}
	return result
}

// ManhattanDistance returns the Manhattan distance between two cells in meters.
func (g *Grid) ManhattanDistance(id1, id2 int) float32 {
	x1, y1 := g.IDToCell(id1)
	x2, y2 := g.IDToCell(id2)
	dx := x1 - x2
	dy := y1 - y2
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return float32(dx+dy) * g.CellSize
}

// HopsDistance returns the number of hops (cells) between two cells using Manhattan.
func (g *Grid) HopsDistance(id1, id2 int) int {
	x1, y1 := g.IDToCell(id1)
	x2, y2 := g.IDToCell(id2)
	dx := x1 - x2
	dy := y1 - y2
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

// A* pathfinding types
type astarItem struct {
	id       int
	priority float32 // f = g + h
	g        float32 // cost from start
	index    int     // heap index
}

type astarHeap []*astarItem

func (h astarHeap) Len() int           { return len(h) }
func (h astarHeap) Less(i, j int) bool { return h[i].priority < h[j].priority }
func (h astarHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *astarHeap) Push(x any) {
	item := x.(*astarItem)
	item.index = len(*h)
	*h = append(*h, item)
}

func (h *astarHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return item
}

// AStar finds the shortest path from start to goal using A* algorithm.
// Returns the path as a slice of cell IDs (including start and goal), or nil if no path exists.
func (g *Grid) AStar(start, goal int) []int {
	if start == goal {
		return []int{start}
	}

	// Check bounds
	sx, sy := g.IDToCell(start)
	gx, gy := g.IDToCell(goal)
	if !g.IsValid(sx, sy) || !g.IsValid(gx, gy) {
		return nil
	}
	if !g.IsWalkable(sx, sy) || !g.IsWalkable(gx, gy) {
		return nil
	}

	// Heuristic: Chebyshev distance (max of dx, dy) works well for 8-way movement
	heuristic := func(id int) float32 {
		x, y := g.IDToCell(id)
		dx := float32(x - gx)
		dy := float32(y - gy)
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		// Chebyshev with diagonal cost adjustment
		if dx > dy {
			return g.CellSize * (dx + (1.41421356-1)*dy)
		}
		return g.CellSize * (dy + (1.41421356-1)*dx)
	}

	totalCells := g.TotalCells()
	gScore := make([]float32, totalCells)
	cameFrom := make([]int, totalCells)
	inOpen := make([]bool, totalCells)

	for i := range gScore {
		gScore[i] = float32(math.Inf(1))
		cameFrom[i] = -1
	}
	gScore[start] = 0

	openSet := &astarHeap{}
	heap.Init(openSet)
	heap.Push(openSet, &astarItem{
		id:       start,
		priority: heuristic(start),
		g:        0,
	})
	inOpen[start] = true

	for openSet.Len() > 0 {
		current := heap.Pop(openSet).(*astarItem)
		inOpen[current.id] = false

		if current.id == goal {
			// Reconstruct path
			path := []int{}
			for id := goal; id != -1; id = cameFrom[id] {
				path = append(path, id)
			}
			// Reverse
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}
			return path
		}

		// Skip if we've found a better path already
		if current.g > gScore[current.id] {
			continue
		}

		for _, neighbor := range g.Neighbors(current.id) {
			tentativeG := gScore[current.id] + neighbor.Dist
			if tentativeG < gScore[neighbor.ID] {
				cameFrom[neighbor.ID] = current.id
				gScore[neighbor.ID] = tentativeG
				f := tentativeG + heuristic(neighbor.ID)
				heap.Push(openSet, &astarItem{
					id:       neighbor.ID,
					priority: f,
					g:        tentativeG,
				})
				inOpen[neighbor.ID] = true
			}
		}
	}

	return nil // No path found
}

// PlaceRadiators places radiators randomly in landside and airside zones.
// Each zone gets radiators based on SqMetersPerRadiator (1 radiator per X m²).
// Outside zone has no radiators (it's outside!).
func (g *Grid) PlaceRadiators(cfg ThermalConfig, rng *rand.Rand) {
	g.BaseTemp = cfg.BaseTemp

	// Calculate total heat needed to raise indoor temp from base to target
	tempDiff := cfg.TargetTemp - cfg.BaseTemp
	if tempDiff < 0 {
		tempDiff = 0
	}

	// Average power per radiator - needs to be high for visible hot spots (+8°C at center)
	avgPower := tempDiff + 8.0

	// Collect cells separately for each zone
	landsideCells := make([][2]int, 0)
	airsideCells := make([][2]int, 0)

	for y := 0; y < g.Height; y++ {
		for x := g.OutsideMaxX; x < g.Width; x++ {
			if !g.Cells[y][x].Walkable {
				continue
			}
			if x < g.LandsideMaxX {
				landsideCells = append(landsideCells, [2]int{x, y})
			} else {
				airsideCells = append(airsideCells, [2]int{x, y})
			}
		}
	}

	// Calculate radiators per zone: 1 radiator every SqMetersPerRadiator cells
	sqPerRad := cfg.SqMetersPerRadiator
	if sqPerRad <= 0 {
		sqPerRad = 16.0 // Default: 1 radiator per 16m²
	}
	landsideRadiators := int(float32(len(landsideCells)) / sqPerRad)
	airsideRadiators := int(float32(len(airsideCells)) / sqPerRad)

	g.Radiators = make([]Radiator, 0, landsideRadiators+airsideRadiators)

	// Helper to check if a position is far enough from all existing radiators
	isFarEnough := func(x, y int) bool {
		minDist := cfg.MinRadiatorDist
		if minDist <= 0 {
			minDist = 10.0 // Default minimum distance
		}
		for _, rad := range g.Radiators {
			dx := float32(x - rad.CellX)
			dy := float32(y - rad.CellY)
			dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
			if dist < minDist {
				return false
			}
		}
		return true
	}

	// Helper to place radiators in a zone
	placeInZone := func(cells [][2]int, count int) {
		if len(cells) == 0 {
			return
		}
		maxAttempts := 100
		for i := 0; i < count; i++ {
			var pos [2]int
			found := false

			for attempt := 0; attempt < maxAttempts; attempt++ {
				idx := rng.Intn(len(cells))
				candidate := cells[idx]
				if isFarEnough(candidate[0], candidate[1]) {
					pos = candidate
					found = true
					break
				}
			}

			if !found {
				continue
			}

			// Random power: between min and 2× average
			power := cfg.MinRadiatorPower + rng.Float32()*(avgPower*2-cfg.MinRadiatorPower)
			if power < cfg.MinRadiatorPower {
				power = cfg.MinRadiatorPower
			}

			// Radius proportional to power (5-15 cells)
			radius := 5.0 + power*0.5
			if radius > 15.0 {
				radius = 15.0
			}

			g.Radiators = append(g.Radiators, Radiator{
				CellX:  pos[0],
				CellY:  pos[1],
				Power:  power,
				Radius: float32(radius),
			})
		}
	}

	// Place radiators in each zone
	placeInZone(landsideCells, landsideRadiators)
	placeInZone(airsideCells, airsideRadiators)
}

// CalculateTemperatures calculates the temperature at each cell based on radiators.
// Outside zone always has base temperature (no heating).
func (g *Grid) CalculateTemperatures() {
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			cell := &g.Cells[y][x]

			// Outside zone: no heating
			if cell.Zone == ZoneOutside {
				cell.Temperature = g.BaseTemp
				continue
			}

			// Indoor zones: base temp + radiator contributions
			temp := g.BaseTemp
			for _, rad := range g.Radiators {
				dx := float32(x - rad.CellX)
				dy := float32(y - rad.CellY)
				dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))

				if dist <= rad.Radius {
					// Quadratic falloff
					factor := 1.0 - dist/rad.Radius
					temp += rad.Power * factor * factor
				}
			}
			cell.Temperature = temp
		}
	}
}

// GetTemperature returns the temperature at the given cell.
func (g *Grid) GetTemperature(x, y int) float32 {
	if !g.IsValid(x, y) {
		return g.BaseTemp
	}
	return g.Cells[y][x].Temperature
}

// GetTemperatureByID returns the temperature at the given cell ID.
func (g *Grid) GetTemperatureByID(id int) float32 {
	x, y := g.IDToCell(id)
	return g.GetTemperature(x, y)
}

// GetTemperatureAtWorld returns the temperature at world coordinates.
// This converts world coordinates to the nearest cell and returns its temperature.
// Used by KNN mode where node IDs don't correspond to cell IDs.
func (g *Grid) GetTemperatureAtWorld(worldX, worldY float32) float32 {
	cellX, cellY := g.WorldToCell(worldX, worldY)
	return g.GetTemperature(cellX, cellY)
}
