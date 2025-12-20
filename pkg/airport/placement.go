package airport

import (
	"math"
	"math/rand"

	"github.com/danielealbano/airport-simulator/pkg/util"
)

// isCriticalType returns true if the node type is a critical infrastructure type.
func isCriticalType(t NodeType) bool {
	return t == NodeCheckin || t == NodeSecurityEntry || t == NodeSecurityExit || t == NodeGate
}

// isBorderNode returns true if the node type is placed on zone borders.
func isBorderNode(t NodeType) bool {
	return t == NodeEntrance || t == NodeGate
}

// placementHelper manages spaced node placement (legacy, for old generation).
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

// zoneEdgeMargin is the minimum margin from zone edges to prevent nodes from being on exact boundaries.
const zoneEdgeMargin float32 = 2.0

// randPosInZone returns a random position within a zone.
// Keeps a small margin from zone edges to prevent nodes from being on exact boundaries,
// ensuring zone visualizations don't overlap when nodes are near borders.
func (p *placementHelper) randPosInZone(z Zone) (float32, float32) {
	m := zoneEdgeMargin
	zOutW := float32(p.cfg.ZOutW)
	zOutH := float32(p.cfg.ZOutH)
	z0W := float32(p.cfg.Z0W)
	z1W := float32(p.cfg.Z1W)
	height := float32(p.cfg.Height)

	switch z {
	case ZoneOutside:
		w := zOutW - 2*m
		h := zOutH - 2*m
		return m + p.rng.Float32()*w, m + p.rng.Float32()*h
	case ZoneLandside:
		w := z0W - 2*m
		h := height - 2*m
		return zOutW + m + p.rng.Float32()*w, m + p.rng.Float32()*h
	case ZoneAirside:
		w := z1W - 2*m
		h := height - 2*m
		return zOutW + z0W + m + p.rng.Float32()*w, m + p.rng.Float32()*h
	default:
		return 0, 0
	}
}

// isValidPosition checks if a position satisfies all spacing constraints.
func (p *placementHelper) isValidPosition(x, y float32, nodeType NodeType) bool {
	minPOIDist := float32(p.cfg.MinPOIDist)

	for _, n := range p.nodes {
		d := distXY(x, y, n.X, n.Y)

		// Security exit is allowed to be close to security entry (they're a pair)
		if nodeType == NodeSecurityExit && n.Type == NodeSecurityEntry {
			continue
		}

		// Border nodes (entrances, gates) can be closer to nodes in adjacent zones
		// since they're intentionally placed on zone boundaries
		if isBorderNode(nodeType) && n.Zone != p.nodeZone(nodeType, x) {
			// Allow half the minimum distance for cross-zone proximity
			if d < minPOIDist/2 {
				return false
			}
			continue
		}

		// Check minimum global distance
		if d < minPOIDist {
			return false
		}

		// Check distance from critical nodes (for non-critical POI placement)
		if !isCriticalType(nodeType) && isCriticalType(n.Type) {
			if d < minPOIDist*1.5 {
				return false
			}
		}

		// Check same-type distance
		if nodeType == n.Type && d < minPOIDist {
			return false
		}
	}
	return true
}

// nodeZone determines which zone a node at position x would belong to based on its type.
func (p *placementHelper) nodeZone(nodeType NodeType, x float32) Zone {
	zOutW := float32(p.cfg.ZOutW)
	z0W := float32(p.cfg.Z0W)

	// Entrances are in landside even when on the border
	if nodeType == NodeEntrance {
		return ZoneLandside
	}
	// Gates are in airside
	if nodeType == NodeGate {
		return ZoneAirside
	}
	// Default zone detection by X position
	if x < zOutW {
		return ZoneOutside
	}
	if x < zOutW+z0W {
		return ZoneLandside
	}
	return ZoneAirside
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
		testX := util.Clamp32(x+(rng.Float32()-0.5)*20, minX, maxX)
		testY := util.Clamp32(y+(rng.Float32()-0.5)*10, minY, maxY)
		if placer.isValidPosition(testX, testY, NodeGate) {
			return testX, testY, true
		}
	}

	// Could not find valid position - skip this gate
	return 0, 0, false
}
