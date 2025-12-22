package server

import (
	"github.com/danielealbano/airport-simulator/pkg/airport"
)

// NodeTypeStrings maps internal node type int to string.
// Must match order in airport.NodeType constants.
var NodeTypeStrings = []string{
	"waypoint",       // 0: NodeWaypoint
	"checkin",        // 1: NodeCheckin
	"security_entry", // 2: NodeSecurityEntry
	"security_exit",  // 3: NodeSecurityExit
	"gate",           // 4: NodeGate
	"food",           // 5: NodeFood
	"drink",          // 6: NodeDrink
	"wc",             // 7: NodeWC
	"bench",          // 8: NodeBench
	"social_spot",    // 9: NodeSocialSpot
	"calm_spot",      // 10: NodeCalmSpot
	"smoking_area",   // 11: NodeSmokingArea
	"bus_drop",       // 12: NodeBusDrop
	"car_drop",       // 13: NodeCarDrop
	"taxi_drop",      // 14: NodeTaxiDrop
	"entrance",       // 15: NodeEntrance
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
	// Choice actions (8 types × 3 variants = 24)
	"food_0", "food_1", "food_2",
	"drink_0", "drink_1", "drink_2",
	"pee_0", "pee_1", "pee_2",
	"poo_0", "poo_1", "poo_2",
	"bench_0", "bench_1", "bench_2",
	"social_0", "social_1", "social_2",
	"calm_0", "calm_1", "calm_2",
	"smoke_0", "smoke_1", "smoke_2",
	// Fixed actions (6)
	"wait",
	"talk_to_passenger",
	"enter_airport",
	"checkin",
	"security_entry",
	"board",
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
// Uses configured zone dimensions to ensure zones share exact borders without overlap.
func ConvertAirportToDTO(ap *airport.Airport, cfg airport.GenerateCfg) *AirportDTO {
	dto := &AirportDTO{
		Nodes: make([]NodeDTO, len(ap.Nodes)),
		Edges: make([]EdgeDTO, 0),
		Zones: make([]ZoneDTO, 3), // outside, landside, airside
	}

	// Convert nodes
	for i, n := range ap.Nodes {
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

	// Convert int dimensions to float32 for zone bounds
	zOutW := float32(cfg.ZOutW)
	z0W := float32(cfg.Z0W)
	z1W := float32(cfg.Z1W)
	height := float32(cfg.Height)

	// Use configured zone dimensions - zones share exact borders, no overlap
	outsideMinX := float32(0)
	outsideMaxX := zOutW
	landsideMinX := zOutW
	landsideMaxX := zOutW + z0W
	airsideMinX := zOutW + z0W
	airsideMaxX := zOutW + z0W + z1W
	totalW := airsideMaxX

	// Apply transforms to zone bounds
	if cfg.FlipHorizontal {
		outsideMinX, outsideMaxX = totalW-outsideMaxX, totalW-outsideMinX
		landsideMinX, landsideMaxX = totalW-landsideMaxX, totalW-landsideMinX
		airsideMinX, airsideMaxX = totalW-airsideMaxX, totalW-airsideMinX
	}

	minY := float32(0)
	maxY := height
	if cfg.FlipVertical {
		minY, maxY = height-maxY, height-minY
	}

	// Handle SwapXY by swapping dimensions
	if cfg.SwapXY {
		dto.Zones[0] = ZoneDTO{
			ID: -1, Name: "outside",
			MinX: minY, MinY: outsideMinX, MaxX: maxY, MaxY: outsideMaxX,
		}
		dto.Zones[1] = ZoneDTO{
			ID: 0, Name: "landside",
			MinX: minY, MinY: landsideMinX, MaxX: maxY, MaxY: landsideMaxX,
		}
		dto.Zones[2] = ZoneDTO{
			ID: 1, Name: "airside",
			MinX: minY, MinY: airsideMinX, MaxX: maxY, MaxY: airsideMaxX,
		}
	} else {
		dto.Zones[0] = ZoneDTO{
			ID: -1, Name: "outside",
			MinX: outsideMinX, MinY: minY, MaxX: outsideMaxX, MaxY: maxY,
		}
		dto.Zones[1] = ZoneDTO{
			ID: 0, Name: "landside",
			MinX: landsideMinX, MinY: minY, MaxX: landsideMaxX, MaxY: maxY,
		}
		dto.Zones[2] = ZoneDTO{
			ID: 1, Name: "airside",
			MinX: airsideMinX, MinY: minY, MaxX: airsideMaxX, MaxY: maxY,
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

// ConvertAirportWithGridToDTO converts an airport and grid to AirportDTO including thermal data.
func ConvertAirportWithGridToDTO(ap *airport.Airport, grid *airport.Grid, cfg airport.GenerateCfg) *AirportDTO {
	dto := ConvertAirportToDTO(ap, cfg)

	// Add thermal data if grid is available
	if grid != nil {
		// Build temperature grid from original grid
		temps := make([][]float32, grid.Height)
		for y := 0; y < grid.Height; y++ {
			temps[y] = make([]float32, grid.Width)
			for x := 0; x < grid.Width; x++ {
				temps[y][x] = grid.Cells[y][x].Temperature
			}
		}

		// Apply same orientation transforms as nodes
		temps = transformThermalGrid(temps, cfg.FlipHorizontal, cfg.FlipVertical, cfg.SwapXY)

		// Get transformed dimensions
		gridWidth := grid.Width
		gridHeight := grid.Height
		if cfg.SwapXY {
			gridWidth, gridHeight = gridHeight, gridWidth
		}

		// Convert radiators with transforms
		radiators := make([]RadiatorDTO, len(grid.Radiators))
		for i, r := range grid.Radiators {
			cx, cy := r.CellX, r.CellY
			if cfg.FlipHorizontal {
				cx = grid.Width - 1 - cx
			}
			if cfg.FlipVertical {
				cy = grid.Height - 1 - cy
			}
			if cfg.SwapXY {
				cx, cy = cy, cx
			}
			radiators[i] = RadiatorDTO{
				CellX:  cx,
				CellY:  cy,
				Power:  r.Power,
				Radius: r.Radius,
			}
		}

		dto.ThermalData = &ThermalDataDTO{
			CellSize:     grid.CellSize,
			GridWidth:    gridWidth,
			GridHeight:   gridHeight,
			Temperatures: temps,
			Radiators:    radiators,
		}
	}

	return dto
}

// transformThermalGrid applies orientation transforms to the temperature grid.
// Applies the same transforms as nodes: FlipHorizontal, FlipVertical, SwapXY.
func transformThermalGrid(temps [][]float32, flipH, flipV, swapXY bool) [][]float32 {
	if len(temps) == 0 {
		return temps
	}

	height := len(temps)
	width := len(temps[0])

	// FlipHorizontal: reverse each row
	if flipH {
		for y := 0; y < height; y++ {
			for i, j := 0, width-1; i < j; i, j = i+1, j-1 {
				temps[y][i], temps[y][j] = temps[y][j], temps[y][i]
			}
		}
	}

	// FlipVertical: reverse the rows
	if flipV {
		for i, j := 0, height-1; i < j; i, j = i+1, j-1 {
			temps[i], temps[j] = temps[j], temps[i]
		}
	}

	// SwapXY: transpose the matrix
	if swapXY {
		transposed := make([][]float32, width)
		for x := 0; x < width; x++ {
			transposed[x] = make([]float32, height)
			for y := 0; y < height; y++ {
				transposed[x][y] = temps[y][x]
			}
		}
		temps = transposed
	}

	return temps
}
