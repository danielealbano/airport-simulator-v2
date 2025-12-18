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
		testX := util.Clamp32(x+(rng.Float32()-0.5)*20, minX, maxX)
		testY := util.Clamp32(y+(rng.Float32()-0.5)*10, minY, maxY)
		if placer.isValidPosition(testX, testY, NodeGate) {
			return testX, testY, true
		}
	}

	// Could not find valid position - skip this gate
	return 0, 0, false
}

