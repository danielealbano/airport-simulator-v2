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
	"progress",
	"food",
	"drink",
	"pee",
	"poo",
	"pee_on_ground",
	"poo_on_ground",
	"bench",
	"social",
	"calm",
	"smoke",
	"sleep_on_ground",
	"talk_to_passenger",
	"wait",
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
func ConvertAirportToDTO(ap *airport.Airport) *AirportDTO {
	dto := &AirportDTO{
		Nodes: make([]NodeDTO, len(ap.Nodes)),
		Edges: make([]EdgeDTO, 0),
		Zones: make([]ZoneDTO, 3), // outside, landside, airside
	}

	// Calculate zone bounds from actual node positions (post-transform)
	// Index: 0=outside, 1=landside, 2=airside
	zoneMinX := [3]float32{1e9, 1e9, 1e9}
	zoneMaxX := [3]float32{-1e9, -1e9, -1e9}
	zoneMinY := [3]float32{1e9, 1e9, 1e9}
	zoneMaxY := [3]float32{-1e9, -1e9, -1e9}

	for i, n := range ap.Nodes {
		// Map zone to array index: outside(-1)->0, landside(0)->1, airside(1)->2
		zIdx := int(n.Zone) + 1
		if zIdx < 0 || zIdx >= 3 {
			zIdx = 0
		}

		if n.X < zoneMinX[zIdx] {
			zoneMinX[zIdx] = n.X
		}
		if n.X > zoneMaxX[zIdx] {
			zoneMaxX[zIdx] = n.X
		}
		if n.Y < zoneMinY[zIdx] {
			zoneMinY[zIdx] = n.Y
		}
		if n.Y > zoneMaxY[zIdx] {
			zoneMaxY[zIdx] = n.Y
		}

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

	// Set zone bounds with padding
	zoneNames := []string{"outside", "landside", "airside"}
	zoneIDs := []int{-1, 0, 1}
	for z := 0; z < 3; z++ {
		padding := float32(5)
		dto.Zones[z] = ZoneDTO{
			ID:   zoneIDs[z],
			Name: zoneNames[z],
			MinX: zoneMinX[z] - padding,
			MinY: zoneMinY[z] - padding,
			MaxX: zoneMaxX[z] + padding,
			MaxY: zoneMaxY[z] + padding,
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

