package airport

import (
	"container/heap"
	"math"
)

// pqItem is an item in the priority queue for Dijkstra.
type pqItem struct {
	node int
	dist float32
	i    int
}

type pqueue []*pqItem

func (pq pqueue) Len() int { return len(pq) }

func (pq pqueue) Less(i, j int) bool {
	return pq[i].dist < pq[j].dist
}

func (pq pqueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].i = i
	pq[j].i = j
}

func (pq *pqueue) Push(x any) {
	it := x.(*pqItem)
	it.i = len(*pq)
	*pq = append(*pq, it)
}

func (pq *pqueue) Pop() any {
	old := *pq
	n := len(old)
	it := old[n-1]
	*pq = old[:n-1]
	return it
}

// Dijkstra computes shortest distances from src to all nodes.
func Dijkstra(airport *Airport, src int) []float32 {
	n := len(airport.Nodes)
	inf := float32(math.Inf(1))
	d := make([]float32, n)
	for i := range d {
		d[i] = inf
	}
	d[src] = 0

	pq := &pqueue{}
	heap.Init(pq)
	heap.Push(pq, &pqItem{node: src, dist: 0})

	for pq.Len() > 0 {
		it := heap.Pop(pq).(*pqItem)
		u := it.node
		du := it.dist
		if du != d[u] {
			continue
		}
		for _, e := range airport.Adj[u] {
			v := e.To
			nd := du + e.Length
			if nd < d[v] {
				d[v] = nd
				heap.Push(pq, &pqItem{node: v, dist: nd})
			}
		}
	}
	return d
}

// AllPairsDijkstra computes shortest distances between all pairs of nodes.
func AllPairsDijkstra(airport *Airport) [][]float32 {
	n := len(airport.Nodes)
	out := make([][]float32, n)
	for i := 0; i < n; i++ {
		out[i] = Dijkstra(airport, i)
	}
	return out
}

// Distance returns the distance between two nodes.
// Uses precomputed distances if available, otherwise falls back to Euclidean distance.
// Returns +Inf if invalid node IDs.
func (a *Airport) Distance(from, to int) float32 {
	if from < 0 || from >= len(a.Nodes) || to < 0 || to >= len(a.Nodes) {
		return float32(math.Inf(1))
	}
	// Use precomputed distances if available
	if a.Dist != nil && from < len(a.Dist) && to < len(a.Dist) {
	return a.Dist[from][to]
	}
	// Fallback to Euclidean distance (for grid-based airports)
	return dist(a.Nodes[from], a.Nodes[to])
}

// NearestNodeOfType finds the nearest node of a given type in a zone.
// Returns -1 if no such node exists.
func (a *Airport) NearestNodeOfType(from int, zone Zone, nodeType NodeType) int {
	best := -1
	bestD := float32(math.Inf(1))
	for _, id := range a.GetNodesByTypeZone(zone, nodeType) {
		d := a.Distance(from, id)
		if d < bestD {
			bestD = d
			best = id
		}
	}
	return best
}

// EstimateMaxDist returns an estimate of the maximum distance in the airport.
func (a *Airport) EstimateMaxDist() float32 {
	if len(a.Nodes) < 2 {
		return 1.0
	}
	last := a.Nodes[len(a.Nodes)-1]
	first := a.Nodes[0]
	dx := last.X - first.X
	dy := last.Y - first.Y
	return float32(math.Sqrt(float64(dx*dx+dy*dy))) + 1e-3
}

// ShortestPath returns the node sequence for the shortest path from src to dst.
// Returns nil if unreachable. The path includes both src and dst.
func (a *Airport) ShortestPath(src, dst int) []int {
	if src < 0 || src >= len(a.Nodes) || dst < 0 || dst >= len(a.Nodes) {
		return nil
	}
	if src == dst {
		return []int{src}
	}

	n := len(a.Nodes)
	inf := float32(math.Inf(1))
	d := make([]float32, n)
	pred := make([]int, n)
	for i := range d {
		d[i] = inf
		pred[i] = -1
	}
	d[src] = 0

	pq := &pqueue{}
	heap.Init(pq)
	heap.Push(pq, &pqItem{node: src, dist: 0})

	for pq.Len() > 0 {
		it := heap.Pop(pq).(*pqItem)
		u := it.node
		du := it.dist
		if du != d[u] {
			continue
		}
		if u == dst {
			break // Found shortest path to destination
		}
		for _, e := range a.Adj[u] {
			v := e.To
			nd := du + e.Length
			if nd < d[v] {
				d[v] = nd
				pred[v] = u
				heap.Push(pq, &pqItem{node: v, dist: nd})
			}
		}
	}

	// Check if destination is reachable
	if pred[dst] == -1 && src != dst {
		return nil
	}

	// Reconstruct path by walking backwards from dst
	path := make([]int, 0)
	for cur := dst; cur != -1; cur = pred[cur] {
		path = append(path, cur)
	}

	// Reverse to get src -> dst order
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path
}

