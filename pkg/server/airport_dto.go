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

	// Calculate total height from max of all zones for consistent rendering
	totalH := cfg.ZOutH
	if cfg.Z0H > totalH {
		totalH = cfg.Z0H
	}
	if cfg.Z1H > totalH {
		totalH = cfg.Z1H
	}

	// Use configured zone dimensions - zones share exact borders, no overlap
	// Apply orientation transforms if they were used in generation
	outsideMinX := float32(0)
	outsideMaxX := cfg.ZOutW
	landsideMinX := cfg.ZOutW
	landsideMaxX := cfg.ZOutW + cfg.Z0W
	airsideMinX := cfg.ZOutW + cfg.Z0W
	airsideMaxX := cfg.ZOutW + cfg.Z0W + cfg.Z1W
	totalW := airsideMaxX

	// Apply transforms to zone bounds
	if cfg.FlipHorizontal {
		outsideMinX, outsideMaxX = totalW-outsideMaxX, totalW-outsideMinX
		landsideMinX, landsideMaxX = totalW-landsideMaxX, totalW-landsideMinX
		airsideMinX, airsideMaxX = totalW-airsideMaxX, totalW-airsideMinX
	}

	minY := float32(0)
	maxY := totalH
	if cfg.FlipVertical {
		minY, maxY = totalH-maxY, totalH-minY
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

