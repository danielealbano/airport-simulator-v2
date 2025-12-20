// Package airport provides types and functions for airport map generation and pathfinding.
package airport

// NodeType represents the type of a node in the airport graph.
type NodeType int

const (
	NodeWaypoint NodeType = iota
	NodeCheckin
	NodeSecurityEntry
	NodeSecurityExit
	NodeGate // Handles both gate check and boarding
	NodeFood
	NodeDrink
	NodeWC
	NodeBench
	NodeSocialSpot
	NodeCalmSpot
	NodeSmokingArea
	NodeBusDrop
	NodeCarDrop
	NodeTaxiDrop
	NodeEntrance
)

// String returns the string representation of a NodeType.
func (t NodeType) String() string {
	switch t {
	case NodeWaypoint:
		return "waypoint"
	case NodeCheckin:
		return "checkin"
	case NodeSecurityEntry:
		return "security_entry"
	case NodeSecurityExit:
		return "security_exit"
	case NodeGate:
		return "gate"
	case NodeFood:
		return "food"
	case NodeDrink:
		return "drink"
	case NodeWC:
		return "wc"
	case NodeBench:
		return "bench"
	case NodeSocialSpot:
		return "social_spot"
	case NodeCalmSpot:
		return "calm_spot"
	case NodeSmokingArea:
		return "smoking_area"
	case NodeBusDrop:
		return "bus_drop"
	case NodeCarDrop:
		return "car_drop"
	case NodeTaxiDrop:
		return "taxi_drop"
	case NodeEntrance:
		return "entrance"
	default:
		return "unknown"
	}
}

// HasQueue returns true if this node type has a service queue.
func (t NodeType) HasQueue() bool {
	switch t {
	case NodeCheckin, NodeSecurityEntry, NodeGate,
		NodeFood, NodeDrink, NodeWC, NodeBench,
		NodeSocialSpot, NodeCalmSpot, NodeSmokingArea:
		return true
	default:
		return false
	}
}

// HasCapacityLimit returns true if this node type has a queue capacity limit.
// Mandatory checkpoints (Checkin, Security, Gate) have no limit.
func (t NodeType) HasCapacityLimit() bool {
	switch t {
	case NodeFood, NodeDrink, NodeWC, NodeBench,
		NodeSocialSpot, NodeCalmSpot, NodeSmokingArea:
		return true
	default:
		return false
	}
}

// Zone represents the airport zone.
type Zone int

const (
	ZoneOutside  Zone = -1 // Drop-off area outside airport
	ZoneLandside Zone = 0  // Check-in area, pre-security
	ZoneAirside  Zone = 1  // Post-security, gates area
)

// String returns the string representation of a Zone.
func (z Zone) String() string {
	switch z {
	case ZoneOutside:
		return "outside"
	case ZoneLandside:
		return "landside"
	case ZoneAirside:
		return "airside"
	default:
		return "unknown"
	}
}

// Node represents a location in the airport graph.
type Node struct {
	ID   int
	Zone Zone
	Type NodeType
	X, Y float32

	// Service timing
	BaseServiceSec float32
	// Capacity is the max queue length for POIs (0 = no limit, used for mandatory checkpoints)
	Capacity int
}

// Edge represents a connection between two nodes.
type Edge struct {
	To     int
	Length float32
	OneWay bool
}

// Airport represents the airport graph with precomputed distances.
type Airport struct {
	Nodes []Node
	Adj   [][]Edge

	// Precomputed shortest path distances: Dist[u][v] = distance or +Inf
	Dist [][]float32

	// Index by type and zone for fast lookup
	ByTypeZone map[Zone]map[NodeType][]int
}

// GetNodesByTypeZone returns all node IDs of a given type in a given zone.
func (a *Airport) GetNodesByTypeZone(zone Zone, nodeType NodeType) []int {
	if a.ByTypeZone == nil {
		return nil
	}
	if a.ByTypeZone[zone] == nil {
		return nil
	}
	return a.ByTypeZone[zone][nodeType]
}

// NodeCount returns the number of nodes in the airport.
func (a *Airport) NodeCount() int {
	return len(a.Nodes)
}
