package airport

import (
	"math"
)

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

