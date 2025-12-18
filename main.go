// main.go
package main

import (
	"container/heap"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/danielealbano/airport-simulator/pkg/server"
	"github.com/openfluke/loom/nn"
)

type NodeType int

const (
	NodeWaypoint NodeType = iota
	NodeCheckin
	NodeSecurityEntry
	NodeSecurityExit
	NodeGate
	NodePlane

	NodeFood
	NodeDrink
	NodeWC
	NodeBench
	NodeSocialSpot
	NodeCalmSpot
	NodeSmokingArea
)

type Zone int

const (
	ZoneLandside Zone = 0 // check-in area
	ZoneAirside  Zone = 1 // after security
	ZoneTarmac   Zone = 2 // plane area
)

type Node struct {
	ID   int
	Zone Zone
	Type NodeType
	X, Y float32

	// Simple crowd/queue modeling knobs (used by sim)
	BaseServiceSec float32
	BaseQueueSec   float32
	Capacity       int
}

type Edge struct {
	To     int
	Length float32
	OneWay bool
}

type Airport struct {
	Nodes []Node
	Adj   [][]Edge

	// Precomputed shortest path distances
	// dist[u][v] = shortest distance (meters-ish) or +Inf
	Dist [][]float32

	// For cheap lookup by type/zone
	ByTypeZone map[Zone]map[NodeType][]int
}

type AirportGenCfg struct {
	Seed int64

	WaypointsZone0 int
	WaypointsZone1 int
	WaypointsZone2 int

	Checkins   int
	Securities int
	Gates      int

	FoodZone0  int
	DrinkZone0 int
	WCZone0    int
	BenchZone0 int

	FoodZone1  int
	DrinkZone1 int
	WCZone1    int
	BenchZone1 int

	SocialZone0 int
	CalmZone0   int
	SocialZone1 int
	CalmZone1   int

	// Connectivity
	KNearest int

	// Coordinate ranges per zone (simple rectangles)
	Z0W, Z0H float32
	Z1W, Z1H float32
	Z2W, Z2H float32

	// Random orientation transforms (for training variation)
	FlipHorizontal bool // Flip left-right
	FlipVertical   bool // Flip top-bottom
	SwapXY         bool // Swap X and Y (rotate 90°)
}

func (a *Airport) index() {
	a.ByTypeZone = map[Zone]map[NodeType][]int{
		ZoneLandside: {},
		ZoneAirside:  {},
		ZoneTarmac:   {},
	}
	for i := range a.Nodes {
		n := a.Nodes[i]
		if a.ByTypeZone[n.Zone] == nil {
			a.ByTypeZone[n.Zone] = map[NodeType][]int{}
		}
		a.ByTypeZone[n.Zone][n.Type] = append(a.ByTypeZone[n.Zone][n.Type], n.ID)
	}
}

func randPos(r *rand.Rand, z Zone, cfg AirportGenCfg) (float32, float32) {
	switch z {
	case ZoneLandside:
		return r.Float32() * cfg.Z0W, r.Float32() * cfg.Z0H
	case ZoneAirside:
		return cfg.Z0W + (r.Float32() * cfg.Z1W), r.Float32() * cfg.Z1H
	default:
		return cfg.Z0W + cfg.Z1W + (r.Float32() * cfg.Z2W), r.Float32() * cfg.Z2H
	}
}

func addNode(nodes *[]Node, z Zone, t NodeType, x, y float32) int {
	id := len(*nodes)
	n := Node{
		ID:   id,
		Zone: z,
		Type: t,
		X:    x,
		Y:    y,

		BaseServiceSec: 0,
		BaseQueueSec:   0,
		Capacity:       1,
	}
	*nodes = append(*nodes, n)
	return id
}

func dist2(a, b Node) float32 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}

func dist(a, b Node) float32 {
	return float32(math.Sqrt(float64(dist2(a, b))))
}

type distCandidate struct {
	v  int
	d2 float32
}

func buildKNNGraph(airport *Airport, zone Zone, k int) {
	// naive O(n^2) in-zone; fine for training sizes
	var ids []int
	for i := range airport.Nodes {
		if airport.Nodes[i].Zone == zone {
			ids = append(ids, airport.Nodes[i].ID)
		}
	}
	for _, u := range ids {
		cands := make([]distCandidate, 0, len(ids)-1)
		for _, v := range ids {
			if v == u {
				continue
			}
			cands = append(cands, distCandidate{v: v, d2: dist2(airport.Nodes[u], airport.Nodes[v])})
		}
		// partial select k nearest (simple sort for simplicity)
		sortByD2(cands)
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

func sortByD2(c []distCandidate) {
	// insertion sort: ok for small lists
	for i := 1; i < len(c); i++ {
		j := i
		for j > 0 && c[j-1].d2 > c[j].d2 {
			c[j-1], c[j] = c[j], c[j-1]
			j--
		}
	}
}

func GenerateRandomAirport(cfg AirportGenCfg) *Airport {
	r := rand.New(rand.NewSource(cfg.Seed))
	nodes := make([]Node, 0, 512)

	// Waypoints
	for i := 0; i < cfg.WaypointsZone0; i++ {
		x, y := randPos(r, ZoneLandside, cfg)
		addNode(&nodes, ZoneLandside, NodeWaypoint, x, y)
	}
	for i := 0; i < cfg.WaypointsZone1; i++ {
		x, y := randPos(r, ZoneAirside, cfg)
		addNode(&nodes, ZoneAirside, NodeWaypoint, x, y)
	}
	for i := 0; i < cfg.WaypointsZone2; i++ {
		x, y := randPos(r, ZoneTarmac, cfg)
		addNode(&nodes, ZoneTarmac, NodeWaypoint, x, y)
	}

	// Check-ins (zone0) - placed at the left/entrance side of landside
	for i := 0; i < cfg.Checkins; i++ {
		x := float32(5) + r.Float32()*cfg.Z0W*0.2 // Near entrance (left side)
		// Distribute evenly along the wall with small random offset
		yBase := (float32(i)+0.5)/float32(cfg.Checkins)*cfg.Z0H + (r.Float32()-0.5)*10
		y := clamp32(yBase, 5, cfg.Z0H-5)
		id := addNode(&nodes, ZoneLandside, NodeCheckin, x, y)
		nodes[id].BaseServiceSec = 60
		nodes[id].BaseQueueSec = 30
		nodes[id].Capacity = 2
	}

	// Security: entry in zone0, exit in zone1 (one-way)
	// Place on the "wall" between zones - evenly distributed vertically
	secPairs := make([][2]int, 0, cfg.Securities)
	for i := 0; i < cfg.Securities; i++ {
		// Security entries at right edge of zone0 (the "wall")
		x0 := cfg.Z0W - 2 // At boundary with small offset
		// Distribute evenly along the wall with small random offset
		yBase := (float32(i)+0.5)/float32(cfg.Securities)*cfg.Z0H + (r.Float32()-0.5)*10
		y0 := clamp32(yBase, 5, cfg.Z0H-5)
		entry := addNode(&nodes, ZoneLandside, NodeSecurityEntry, x0, y0)
		nodes[entry].BaseServiceSec = 120
		nodes[entry].BaseQueueSec = 60
		nodes[entry].Capacity = 3

		// Security exits at left edge of zone1
		x1 := cfg.Z0W + 2
		y1 := y0 // Same vertical position for visual alignment
		if y1 > cfg.Z1H-5 {
			y1 = cfg.Z1H - 5
		}
		exit := addNode(&nodes, ZoneAirside, NodeSecurityExit, x1, y1)

		secPairs = append(secPairs, [2]int{entry, exit})
	}

	// Gates (zone1) and plane nodes (zone2) connected one-way gate->plane
	// Place gates on the "wall" between zone1 and zone2
	gatePairs := make([][2]int, 0, cfg.Gates)
	for i := 0; i < cfg.Gates; i++ {
		// Gates at right edge of zone1 (the "wall")
		x1 := cfg.Z0W + cfg.Z1W - 2 // At boundary with small offset
		// Distribute evenly along the wall with small random offset
		yBase := (float32(i)+0.5)/float32(cfg.Gates)*cfg.Z1H + (r.Float32()-0.5)*10
		y1 := clamp32(yBase, 5, cfg.Z1H-5)
		gate := addNode(&nodes, ZoneAirside, NodeGate, x1, y1)
		nodes[gate].BaseServiceSec = 15
		nodes[gate].BaseQueueSec = 10
		nodes[gate].Capacity = 5

		// Planes at left edge of zone2 (tarmac)
		x2 := cfg.Z0W + cfg.Z1W + 2
		y2 := y1 // Same vertical position for visual alignment
		if y2 > cfg.Z2H-5 {
			y2 = cfg.Z2H - 5
		}
		plane := addNode(&nodes, ZoneTarmac, NodePlane, x2, y2)
		gatePairs = append(gatePairs, [2]int{gate, plane})
	}

	// POIs in zone0 and zone1 only (none in zone2)
	addPOIs := func(z Zone, food, drink, wc, bench, social, calm int) {
		r2 := r
		for i := 0; i < food; i++ {
			x, y := randPos(r2, z, cfg)
			id := addNode(&nodes, z, NodeFood, x, y)
			nodes[id].BaseServiceSec = 120
			nodes[id].BaseQueueSec = 60
			nodes[id].Capacity = 2
		}
		for i := 0; i < drink; i++ {
			x, y := randPos(r2, z, cfg)
			id := addNode(&nodes, z, NodeDrink, x, y)
			nodes[id].BaseServiceSec = 60
			nodes[id].BaseQueueSec = 20
			nodes[id].Capacity = 2
		}
		for i := 0; i < wc; i++ {
			x, y := randPos(r2, z, cfg)
			id := addNode(&nodes, z, NodeWC, x, y)
			nodes[id].BaseServiceSec = 45
			nodes[id].BaseQueueSec = 15
			nodes[id].Capacity = 3
		}
		for i := 0; i < bench; i++ {
			x, y := randPos(r2, z, cfg)
			id := addNode(&nodes, z, NodeBench, x, y)
			nodes[id].BaseServiceSec = 180
			nodes[id].BaseQueueSec = 0
			nodes[id].Capacity = 10
		}
		for i := 0; i < social; i++ {
			x, y := randPos(r2, z, cfg)
			id := addNode(&nodes, z, NodeSocialSpot, x, y)
			nodes[id].BaseServiceSec = 120
			nodes[id].BaseQueueSec = 0
			nodes[id].Capacity = 8
		}
		for i := 0; i < calm; i++ {
			x, y := randPos(r2, z, cfg)
			id := addNode(&nodes, z, NodeCalmSpot, x, y)
			nodes[id].BaseServiceSec = 60
			nodes[id].BaseQueueSec = 0
			nodes[id].Capacity = 6
		}
	}

	addPOIs(ZoneLandside, cfg.FoodZone0, cfg.DrinkZone0, cfg.WCZone0, cfg.BenchZone0, cfg.SocialZone0, cfg.CalmZone0)
	addPOIs(ZoneAirside, cfg.FoodZone1, cfg.DrinkZone1, cfg.WCZone1, cfg.BenchZone1, cfg.SocialZone1, cfg.CalmZone1)

	// Always add 1 smoking area per zone (landside and airside only, not tarmac)
	addSmokingArea := func(z Zone) {
		r2 := rand.New(rand.NewSource(cfg.Seed + int64(z) + 999))
		x, y := randPos(r2, z, cfg)
		id := addNode(&nodes, z, NodeSmokingArea, x, y)
		nodes[id].BaseServiceSec = 90 // One cigarette
		nodes[id].BaseQueueSec = 0
		nodes[id].Capacity = 8
	}
	addSmokingArea(ZoneLandside)
	addSmokingArea(ZoneAirside)

	airport := &Airport{
		Nodes: nodes,
		Adj:   make([][]Edge, len(nodes)),
	}

	// Connect within zones
	buildKNNGraph(airport, ZoneLandside, cfg.KNearest)
	buildKNNGraph(airport, ZoneAirside, cfg.KNearest)
	buildKNNGraph(airport, ZoneTarmac, cfg.KNearest)

	// Add one-way edges for security and gates
	for _, p := range secPairs {
		entry, exit := p[0], p[1]
		airport.Adj[entry] = append(airport.Adj[entry], Edge{
			To:     exit,
			Length: 5,
			OneWay: true,
		})
	}
	for _, p := range gatePairs {
		gate, plane := p[0], p[1]
		airport.Adj[gate] = append(airport.Adj[gate], Edge{
			To:     plane,
			Length: 10,
			OneWay: true,
		})
	}

	// Apply orientation transforms for training variation
	if cfg.FlipHorizontal || cfg.FlipVertical || cfg.SwapXY {
		totalW := cfg.Z0W + cfg.Z1W + cfg.Z2W
		totalH := maxf(cfg.Z0H, maxf(cfg.Z1H, cfg.Z2H))

		for i := range airport.Nodes {
			n := &airport.Nodes[i]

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

	airport.index()
	airport.Dist = allPairsDijkstra(airport)

	return airport
}

// ---------- Dijkstra (precompute dist matrix) ----------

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

func dijkstra(airport *Airport, src int) []float32 {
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

func allPairsDijkstra(airport *Airport) [][]float32 {
	n := len(airport.Nodes)
	out := make([][]float32, n)
	for i := 0; i < n; i++ {
		out[i] = dijkstra(airport, i)
	}
	return out
}

// ---------- Agent / Env ----------

type Stage int

const (
	StageToCheckin Stage = iota
	StageToSecurity
	StageToGate
	StageToPlane
	StageDone
)

type Action int

const (
	ActProgress Action = iota // go to next stage
	ActFood
	ActDrink
	ActWC
	ActBench
	ActSocial
	ActCalm
	ActSmoke
	ActWait
)

var actionNames = []string{
	"progress",
	"food",
	"drink",
	"wc",
	"bench",
	"social",
	"calm",
	"smoke",
	"wait",
}

const ActionCount = 9

// NeedIndex constants for indexing into blocked needs.
const (
	NeedIdxHunger = iota
	NeedIdxThirst
	NeedIdxWC
	NeedIdxTired
	NeedIdxSocial
	NeedIdxPanic
	NeedIdxSmoke
	NeedIdxNone = -1
)

// blockedNeed returns the need index that should stop increasing while
// performing this action, or NeedIdxNone if none.
func (a Action) blockedNeed() int {
	switch a {
	case ActFood:
		return NeedIdxHunger
	case ActDrink:
		return NeedIdxThirst
	case ActWC:
		return NeedIdxWC
	case ActBench:
		return NeedIdxTired
	case ActSocial:
		return NeedIdxSocial
	case ActCalm:
		return NeedIdxPanic
	case ActSmoke:
		return NeedIdxSmoke
	default:
		return NeedIdxNone
	}
}

// requiresPOI returns true if action requires going to a specific POI node.
func (a Action) requiresPOI() bool {
	switch a {
	case ActFood, ActDrink, ActWC, ActBench, ActSocial, ActCalm, ActSmoke:
		return true
	default:
		return false
	}
}

type Needs struct {
	Hunger float32
	Thirst float32
	WC     float32
	Tired  float32
	Social float32
	Panic  float32
	Smoke  float32
}

type Task struct {
	Active       bool
	Action       Action
	TargetNode   int
	RemainSec    float32
	StartedAtSec float32
}

// WalkState tracks agent walking progress for animation
type WalkState struct {
	Active    bool
	FromNode  int
	ToNode    int
	Progress  float32 // 0-1, how far along the path
	TotalDist float32
	TotalSec  float32
}

type Agent struct {
	ID int

	PosNode int
	Zone    Zone
	Stage   Stage

	CheckinNode int
	SecEntry    int
	GateNode    int
	PlaneNode   int

	DepartAtSec float32

	// Per-agent characteristics
	BaseSpeed   float32 // Walking speed in m/s (1.2 - 2.0)
	SmokerLevel float32 // 0=non, 0.3=light, 0.6=medium, 1.0=heavy

	Needs   Needs
	Task    Task
	Walking WalkState // For animation

	Done       bool
	Missed     bool
	Boarded    bool
	Score      float32
	LastObs    []float32
	LastAct    Action
	LastLegal  []bool
	PendingR   float32
	PendingT   float32
	HasPending bool
}

type Env struct {
	Airport *Airport
	Agents  []Agent

	NowSec float32

	// occupancy[targetNode] = how many agents currently consuming service there
	Occupancy []int
}

type RewardCfg struct {
	TimePenaltyPerSec float32

	NeedPenaltyHunger float32
	NeedPenaltyThirst float32
	NeedPenaltyWC     float32
	NeedPenaltyTired  float32
	NeedPenaltySocial float32
	NeedPenaltyPanic  float32

	StageBonusCheckin  float32
	StageBonusSecurity float32
	StageBonusGate     float32
	StageBonusPlane    float32
	MissFlightPenalty  float32
}

type NeedsCfg struct {
	HungerRatePerSec float32
	ThirstRatePerSec float32
	WCRatePerSec     float32
	TiredRatePerSec  float32
	SocialRatePerSec float32
	PanicRatePerSec  float32
	SmokeRatePerSec  float32 // Base rate for heavy smoker, scaled by SmokerLevel

	// satisfaction amounts when action completes
	EatGain    float32
	DrinkGain  float32
	WCGain     float32
	RestGain   float32
	SocialGain float32
	CalmGain   float32
	SmokeGain  float32
}

type CurriculumPhase int

const (
	PhaseCheckin CurriculumPhase = iota
	PhaseSecurity
	PhaseGate
	PhaseFull
)

func (p CurriculumPhase) String() string {
	switch p {
	case PhaseCheckin:
		return "checkin"
	case PhaseSecurity:
		return "security"
	case PhaseGate:
		return "gate"
	default:
		return "full"
	}
}

func parsePhase(s string) CurriculumPhase {
	switch s {
	case "checkin":
		return PhaseCheckin
	case "security":
		return PhaseSecurity
	case "gate":
		return PhaseGate
	case "full":
		return PhaseFull
	default:
		return PhaseFull
	}
}

func clamp01(x float32) float32 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func clamp32(x, minV, maxV float32) float32 {
	if x < minV {
		return minV
	}
	if x > maxV {
		return maxV
	}
	return x
}

func NewEnv(airport *Airport, numAgents int, seed int64, departAfterSec float32) *Env {
	r := rand.New(rand.NewSource(seed))
	env := &Env{
		Airport:   airport,
		Agents:    make([]Agent, numAgents),
		NowSec:    0,
		Occupancy: make([]int, len(airport.Nodes)),
	}

	// pick random spawn waypoint in zone0
	z0way := airport.ByTypeZone[ZoneLandside][NodeWaypoint]
	checkins := airport.ByTypeZone[ZoneLandside][NodeCheckin]
	secEntries := airport.ByTypeZone[ZoneLandside][NodeSecurityEntry]
	gates := airport.ByTypeZone[ZoneAirside][NodeGate]

	// plane node is paired by one-way edge from gate to plane; we’ll just pick by scanning that edge
	// For simplicity: pick a plane node from ZoneTarmac
	planes := airport.ByTypeZone[ZoneTarmac][NodePlane]
	if len(planes) == 0 {
		panic("no plane nodes generated")
	}

	for i := 0; i < numAgents; i++ {
		spawn := z0way[r.Intn(len(z0way))]
		checkin := checkins[r.Intn(len(checkins))]
		sec := secEntries[r.Intn(len(secEntries))]
		gate := gates[r.Intn(len(gates))]
		plane := planes[r.Intn(len(planes))]

		// Random base speed: 1.2 - 2.0 m/s (elderly to young adult)
		baseSpeed := 1.2 + r.Float32()*0.8

		// Random smoker level: ~70% non, ~15% light, ~10% medium, ~5% heavy
		smokerLevel := randomSmokerLevelMain(r)

		// Initialize smoke need based on smoker level
		smokeNeed := float32(0)
		if smokerLevel > 0 {
			smokeNeed = clamp01(r.Float32() * 0.3 * smokerLevel)
		}

		env.Agents[i] = Agent{
			ID:          i,
			PosNode:     spawn,
			Zone:        ZoneLandside,
			Stage:       StageToCheckin,
			CheckinNode: checkin,
			SecEntry:    sec,
			GateNode:    gate,
			PlaneNode:   plane,
			DepartAtSec: departAfterSec,
			BaseSpeed:   baseSpeed,
			SmokerLevel: smokerLevel,

			Needs: Needs{
				Hunger: clamp01(r.Float32() * 0.6),
				Thirst: clamp01(r.Float32() * 0.6),
				WC:     clamp01(r.Float32() * 0.6),
				Tired:  clamp01(r.Float32() * 0.6),
				Social: clamp01(r.Float32() * 0.6),
				Panic:  clamp01(r.Float32() * 0.3),
				Smoke:  smokeNeed,
			},
		}
	}

	return env
}

func (e *Env) legalActions(agent *Agent, phase CurriculumPhase) []bool {
	legal := make([]bool, ActionCount)
	// always allow progress and wait if not done
	if agent.Done {
		return legal
	}
	legal[ActProgress] = true
	legal[ActWait] = true

	// no POIs on tarmac
	if agent.Zone == ZoneTarmac {
		return legal
	}

	// curriculum gates optional actions
	if phase == PhaseCheckin || phase == PhaseSecurity || phase == PhaseGate {
		// keep it tight early: only allow progress + wait
		return legal
	}

	// full phase: allow actions if POI exists in current zone
	z := agent.Zone
	has := func(t NodeType) bool {
		return len(e.Airport.ByTypeZone[z][t]) > 0
	}
	legal[ActFood] = has(NodeFood)
	legal[ActDrink] = has(NodeDrink)
	legal[ActWC] = has(NodeWC)
	legal[ActBench] = has(NodeBench)
	legal[ActSocial] = has(NodeSocialSpot)
	legal[ActCalm] = has(NodeCalmSpot)

	// Smoke: only for smokers with smoking areas available
	legal[ActSmoke] = agent.SmokerLevel > 0 && has(NodeSmokingArea)

	return legal
}

func (e *Env) nextStageTarget(agent *Agent) int {
	switch agent.Stage {
	case StageToCheckin:
		return agent.CheckinNode
	case StageToSecurity:
		return agent.SecEntry
	case StageToGate:
		return agent.GateNode
	case StageToPlane:
		// In practice you’d go to your gate then board; here we treat “reaching plane node” as success
		return agent.PlaneNode
	default:
		return agent.PosNode
	}
}

func (e *Env) chooseTargetForAction(agent *Agent, act Action) int {
	switch act {
	case ActProgress:
		return e.nextStageTarget(agent)
	case ActFood:
		return nearestNodeOfType(e.Airport, agent.PosNode, agent.Zone, NodeFood)
	case ActDrink:
		return nearestNodeOfType(e.Airport, agent.PosNode, agent.Zone, NodeDrink)
	case ActWC:
		return nearestNodeOfType(e.Airport, agent.PosNode, agent.Zone, NodeWC)
	case ActBench:
		return nearestNodeOfType(e.Airport, agent.PosNode, agent.Zone, NodeBench)
	case ActSocial:
		return nearestNodeOfType(e.Airport, agent.PosNode, agent.Zone, NodeSocialSpot)
	case ActCalm:
		return nearestNodeOfType(e.Airport, agent.PosNode, agent.Zone, NodeCalmSpot)
	case ActSmoke:
		return nearestNodeOfType(e.Airport, agent.PosNode, agent.Zone, NodeSmokingArea)
	default:
		return agent.PosNode
	}
}

func nearestNodeOfType(airport *Airport, from int, zone Zone, t NodeType) int {
	best := -1
	bestD := float32(math.Inf(1))
	for _, id := range airport.ByTypeZone[zone][t] {
		d := airport.Dist[from][id]
		if d < bestD {
			bestD = d
			best = id
		}
	}
	if best == -1 {
		return from
	}
	return best
}

// randomSmokerLevelMain assigns smoker level: ~70% non, ~15% light, ~10% medium, ~5% heavy
func randomSmokerLevelMain(r *rand.Rand) float32 {
	roll := r.Float32()
	switch {
	case roll < 0.70:
		return 0.0 // Non-smoker
	case roll < 0.85:
		return 0.3 // Light smoker
	case roll < 0.95:
		return 0.6 // Medium smoker
	default:
		return 1.0 // Heavy smoker
	}
}

// Observation design: 9 entities × 16 dims = 144 floats
// Entity 0 = "self"
// Entities 1..8 = "candidate action slots" in fixed order
const (
	EntCount    = 1 + ActionCount
	EntDim      = 16
	ObsSize     = EntCount * EntDim
	BaseStepSec = 5.0
)

func (e *Env) observe(agent *Agent, legal []bool) []float32 {
	obs := make([]float32, ObsSize)
	maxDist := e.estimateMaxDist()

	writeEnt := func(ent int, vals []float32) {
		base := ent * EntDim
		for i := 0; i < EntDim && i < len(vals); i++ {
			obs[base+i] = vals[i]
		}
	}

	// Self entity
	timeLeft := clamp01((agent.DepartAtSec - e.NowSec) / agent.DepartAtSec)
	stageNorm := float32(agent.Stage) / float32(StageDone)
	z0 := float32(0)
	z1 := float32(0)
	z2 := float32(0)
	if agent.Zone == ZoneLandside {
		z0 = 1
	} else if agent.Zone == ZoneAirside {
		z1 = 1
	} else {
		z2 = 1
	}

	// cheap crowd proxy: occupancy around your node (neighbors + self)
	localOcc := float32(e.Occupancy[agent.PosNode])

	writeEnt(0, []float32{
		agent.Needs.Hunger,
		agent.Needs.Thirst,
		agent.Needs.WC,
		agent.Needs.Tired,
		agent.Needs.Social,
		agent.Needs.Panic,
		stageNorm,
		timeLeft,
		z0, z1, z2,
		clamp01(localOcc / 10.0),
		0, 0, 0, 0,
	})

	// Candidate entities: dist/crowd/avail/urgency/time pressure etc
	for a := 0; a < ActionCount; a++ {
		act := Action(a)
		target := e.chooseTargetForAction(agent, act)
		d := e.Airport.Dist[agent.PosNode][target]
		if math.IsInf(float64(d), 1) {
			d = maxDist
		}
		distNorm := clamp01(d / maxDist)
		occ := float32(e.Occupancy[target])
		occNorm := clamp01(occ / 10.0)
		avail := float32(0)
		if legal[a] {
			avail = 1
		}

		// urgency = the need relevant to action
		urg := float32(0)
		switch act {
		case ActFood:
			urg = agent.Needs.Hunger
		case ActDrink:
			urg = agent.Needs.Thirst
		case ActWC:
			urg = agent.Needs.WC
		case ActBench:
			urg = agent.Needs.Tired
		case ActSocial:
			urg = agent.Needs.Social
		case ActCalm:
			urg = agent.Needs.Panic
		case ActSmoke:
			urg = agent.Needs.Smoke
		case ActProgress:
			urg = 1 - clamp01((agent.DepartAtSec-e.NowSec)/agent.DepartAtSec)
		default:
			urg = 0
		}

		// stage relevance (progress always relevant; other actions less so if deadline close)
		stageRel := float32(1)
		if act != ActProgress {
			if (agent.DepartAtSec - e.NowSec) < 10*60 { // within 10 min
				stageRel = 0.2
			}
		}

		typ := float32(act) / float32(ActionCount)

		writeEnt(1+a, []float32{
			distNorm,
			occNorm,
			avail,
			urg,
			timeLeft,
			stageRel,
			typ,
			0, 0, 0, 0, 0, 0, 0, 0, 0,
		})
	}

	return obs
}

func (e *Env) estimateMaxDist() float32 {
	// simple: diagonal of bounding box
	last := e.Airport.Nodes[len(e.Airport.Nodes)-1]
	first := e.Airport.Nodes[0]
	dx := last.X - first.X
	dy := last.Y - first.Y
	return float32(math.Sqrt(float64(dx*dx+dy*dy))) + 1e-3
}

func (e *Env) startTask(agent *Agent, act Action, _ float32) {
	target := e.chooseTargetForAction(agent, act)
	d := e.Airport.Dist[agent.PosNode][target]
	if math.IsInf(float64(d), 1) {
		// unreachable: just wait a bit
		agent.Task = Task{Active: true, Action: ActWait, TargetNode: agent.PosNode, RemainSec: BaseStepSec, StartedAtSec: e.NowSec}
		agent.Walking = WalkState{} // Clear walking state
		return
	}

	// Per-agent speed with tiredness modifier (up to 30% slower when tired)
	effectiveSpeed := agent.BaseSpeed * (1 - agent.Needs.Tired*0.3)
	if effectiveSpeed < 0.5 {
		effectiveSpeed = 0.5 // Minimum speed
	}

	travelSec := d / effectiveSpeed
	svc := e.Airport.Nodes[target].BaseServiceSec
	queue := e.Airport.Nodes[target].BaseQueueSec
	// Simple queue scaling by occupancy/capacity
	cap := float32(max(1, e.Airport.Nodes[target].Capacity))
	occ := float32(e.Occupancy[target])
	queueScale := 1.0 + (occ / cap)
	total := travelSec + svc + queue*queueScale

	if act == ActWait {
		total = BaseStepSec
		target = agent.PosNode
		agent.Walking = WalkState{} // No walking for wait
	} else {
		// Set up walking state for animation
		agent.Walking = WalkState{
			Active:    true,
			FromNode:  agent.PosNode,
			ToNode:    target,
			Progress:  0,
			TotalDist: d,
			TotalSec:  travelSec,
		}
	}

	agent.Task = Task{
		Active:       true,
		Action:       act,
		TargetNode:   target,
		RemainSec:    maxf(total, BaseStepSec),
		StartedAtSec: e.NowSec,
	}

	// Reserve capacity at destination (very approximate)
	e.Occupancy[target]++
}

func (e *Env) finishTask(agent *Agent, needsCfg NeedsCfg, rewCfg RewardCfg, phase CurriculumPhase) (stageDeltaBonus float32) {
	t := agent.Task.TargetNode
	// release occupancy
	if e.Occupancy[t] > 0 {
		e.Occupancy[t]--
	}

	agent.PosNode = t
	agent.Zone = e.Airport.Nodes[t].Zone

	// apply satisfaction
	switch agent.Task.Action {
	case ActFood:
		agent.Needs.Hunger = clamp01(agent.Needs.Hunger - needsCfg.EatGain)
	case ActDrink:
		agent.Needs.Thirst = clamp01(agent.Needs.Thirst - needsCfg.DrinkGain)
	case ActWC:
		agent.Needs.WC = clamp01(agent.Needs.WC - needsCfg.WCGain)
	case ActBench:
		agent.Needs.Tired = clamp01(agent.Needs.Tired - needsCfg.RestGain)
	case ActSocial:
		agent.Needs.Social = clamp01(agent.Needs.Social - needsCfg.SocialGain)
	case ActCalm:
		agent.Needs.Panic = clamp01(agent.Needs.Panic - needsCfg.CalmGain)
	case ActSmoke:
		agent.Needs.Smoke = clamp01(agent.Needs.Smoke - needsCfg.SmokeGain)
	}

	// progress stage based on node type
	nType := e.Airport.Nodes[t].Type
	prev := agent.Stage

	switch agent.Stage {
	case StageToCheckin:
		if nType == NodeCheckin {
			agent.Stage = StageToSecurity
		}
	case StageToSecurity:
		if nType == NodeSecurityEntry {
			// passing security means you end up in zone1 via one-way edge
			// Simulate crossing: pick nearest security exit in zone1 by graph dist.
			exit := nearestNodeOfType(e.Airport, t, ZoneAirside, NodeSecurityExit)
			agent.PosNode = exit
			agent.Zone = ZoneAirside
			agent.Stage = StageToGate
		}
	case StageToGate:
		if nType == NodeGate {
			agent.Stage = StageToPlane
		}
	case StageToPlane:
		if nType == NodePlane {
			agent.Stage = StageDone
			agent.Boarded = true
			agent.Done = true
		}
	}

	if agent.Stage != prev {
		switch agent.Stage {
		case StageToSecurity:
			stageDeltaBonus += rewCfg.StageBonusCheckin
		case StageToGate:
			if phase >= PhaseSecurity {
				stageDeltaBonus += rewCfg.StageBonusSecurity
			}
		case StageToPlane:
			if phase >= PhaseGate {
				stageDeltaBonus += rewCfg.StageBonusGate
			}
		case StageDone:
			if phase >= PhaseGate {
				stageDeltaBonus += rewCfg.StageBonusPlane
			}
		}
	}

	agent.Task = Task{}
	agent.Walking = WalkState{} // Clear walking state
	return stageDeltaBonus
}

func (e *Env) tickAll(dt float32, needsCfg NeedsCfg) {
	e.NowSec += dt
	for i := range e.Agents {
		a := &e.Agents[i]
		if a.Done {
			continue
		}

		// Check which need is blocked by current task (if any)
		// Only block if agent is actually being served (not walking, past queue wait)
		blockedNeed := NeedIdxNone
		if a.Task.Active {
			isBeingServed := true
			if a.Task.Action.requiresPOI() && a.Task.TargetNode >= 0 {
				// Approximate: being served if not walking and remaining time <= service time
				svcTime := e.Airport.Nodes[a.Task.TargetNode].BaseServiceSec
				isBeingServed = !a.Walking.Active && a.Task.RemainSec <= svcTime
			}
			if isBeingServed {
				blockedNeed = a.Task.Action.blockedNeed()
			}
		}

		// Only increase needs that are not being satisfied by current task
		if blockedNeed != NeedIdxHunger {
			a.Needs.Hunger = clamp01(a.Needs.Hunger + needsCfg.HungerRatePerSec*dt)
		}
		if blockedNeed != NeedIdxThirst {
			a.Needs.Thirst = clamp01(a.Needs.Thirst + needsCfg.ThirstRatePerSec*dt)
		}
		if blockedNeed != NeedIdxWC {
			a.Needs.WC = clamp01(a.Needs.WC + needsCfg.WCRatePerSec*dt)
		}
		if blockedNeed != NeedIdxTired {
			a.Needs.Tired = clamp01(a.Needs.Tired + needsCfg.TiredRatePerSec*dt)
		}
		if blockedNeed != NeedIdxSocial {
			a.Needs.Social = clamp01(a.Needs.Social + needsCfg.SocialRatePerSec*dt)
		}

		// Smoke: only for smokers, rate scaled by smoker level
		if blockedNeed != NeedIdxSmoke && a.SmokerLevel > 0 {
			a.Needs.Smoke = clamp01(a.Needs.Smoke + needsCfg.SmokeRatePerSec*dt*a.SmokerLevel)
		}

		// Panic: only increase if not at a calm spot
		if blockedNeed != NeedIdxPanic {
			// panic increases with local occupancy (very rough)
			local := float32(e.Occupancy[a.PosNode])
			panicDelta := needsCfg.PanicRatePerSec * dt * clamp01(local/10.0)
			a.Needs.Panic = clamp01(a.Needs.Panic + panicDelta)
		}

		// flight miss
		if e.NowSec > a.DepartAtSec && !a.Boarded {
			a.Missed = true
			a.Done = true
		}

		// task time
		if a.Task.Active {
			a.Task.RemainSec -= dt
		}

		// Update walking progress for animation
		if a.Walking.Active && a.Walking.TotalSec > 0 {
			a.Walking.Progress += dt / a.Walking.TotalSec
			if a.Walking.Progress >= 1.0 {
				a.Walking.Progress = 1.0
				a.Walking.Active = false
			}
		}
	}
}

func (e *Env) rewardTick(a *Agent, rewCfg RewardCfg, dt float32, phase CurriculumPhase) float32 {
	if a.Done && a.Missed {
		return rewCfg.MissFlightPenalty
	}

	r := float32(0)
	r -= rewCfg.TimePenaltyPerSec * dt

	// For early phases, ignore needs shaping; focus on navigation
	if phase == PhaseFull {
		r -= rewCfg.NeedPenaltyHunger * a.Needs.Hunger * dt
		r -= rewCfg.NeedPenaltyThirst * a.Needs.Thirst * dt
		r -= rewCfg.NeedPenaltyWC * a.Needs.WC * dt
		r -= rewCfg.NeedPenaltyTired * a.Needs.Tired * dt
		r -= rewCfg.NeedPenaltySocial * a.Needs.Social * dt
		r -= rewCfg.NeedPenaltyPanic * a.Needs.Panic * dt
	}

	return r
}

// ---------- DQN Replay ----------

type Transition struct {
	S      []float32
	A      int
	R      float32
	S2     []float32
	Done   bool
	Legal2 []bool

	// variable-step discount: gamma^(dt/baseStep)
	Discount float32
}

type Replay struct {
	buf  []Transition
	cap  int
	idx  int
	full bool
	rand *rand.Rand
}

func NewReplay(capacity int, seed int64) *Replay {
	return &Replay{
		buf:  make([]Transition, 0, capacity),
		cap:  capacity,
		rand: rand.New(rand.NewSource(seed)),
	}
}

func (r *Replay) Add(t Transition) {
	if len(r.buf) < r.cap {
		r.buf = append(r.buf, t)
		return
	}
	r.buf[r.idx] = t
	r.idx = (r.idx + 1) % r.cap
	r.full = true
}

func (r *Replay) Len() int { return len(r.buf) }

func (r *Replay) Sample(n int) []Transition {
	if n > len(r.buf) {
		n = len(r.buf)
	}
	out := make([]Transition, n)
	for i := 0; i < n; i++ {
		j := r.rand.Intn(len(r.buf))
		out[i] = r.buf[j]
	}
	return out
}

// ---------- Q network (LOOM) ----------

type QNet struct {
	Net *nn.Network
}

func NewQNet(seed int64) *QNet {
	rand.Seed(seed)

	net := nn.NewNetwork(ObsSize, 1, 1, 4)
	net.BatchSize = 1

	net.SetLayer(0, 0, 0, nn.InitDenseLayer(ObsSize, 256, nn.ActivationLeakyReLU))
	net.SetLayer(0, 0, 1, nn.InitDenseLayer(256, 128, nn.ActivationLeakyReLU))
	net.SetLayer(0, 0, 2, nn.InitDenseLayer(128, 64, nn.ActivationLeakyReLU))
	net.SetLayer(0, 0, 3, nn.InitDenseLayer(64, ActionCount, nn.ActivationScaledReLU))

	return &QNet{Net: net}
}

func (q *QNet) Forward(obs []float32) []float32 {
	out, _ := q.Net.ForwardCPU(obs)
	return out
}

func (q *QNet) Save(path string, name string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	q.Net.SaveModel(path, name)
	return nil
}

func LoadQNet(path, name string) (*QNet, error) {
	net, err := nn.LoadModel(path, name)
	if err != nil {
		return nil, err
	}
	return &QNet{Net: net}, nil
}

// ---------- Training loop ----------

func argmaxMasked(qvals []float32, legal []bool) int {
	best := -1
	bestV := float32(-math.MaxFloat32)
	for i := 0; i < len(qvals) && i < len(legal); i++ {
		if !legal[i] {
			continue
		}
		if best == -1 || qvals[i] > bestV {
			best = i
			bestV = qvals[i]
		}
	}
	if best == -1 {
		return int(ActWait)
	}
	return best
}

func epsilonGreedy(qvals []float32, legal []bool, eps float32, r *rand.Rand) int {
	if r.Float32() < eps {
		// random legal
		var opts []int
		for i := 0; i < len(legal); i++ {
			if legal[i] {
				opts = append(opts, i)
			}
		}
		if len(opts) == 0 {
			return int(ActWait)
		}
		return opts[r.Intn(len(opts))]
	}
	return argmaxMasked(qvals, legal)
}

func powf(a, b float32) float32 {
	return float32(math.Pow(float64(a), float64(b)))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func main() {
	// ---- CLI ----
	var (
		outDir = flag.String("out", "./runs/airport_rl", "output dir for models/logs")
		seed   = flag.Int64("seed", time.Now().UnixNano(), "random seed")
		phaseS = flag.String("phase", "full", "curriculum phase: checkin|security|gate|full")

		episodes  = flag.Int("episodes", 200, "episodes per run")
		maxSimSec = flag.Float64("max-sim-sec", 60*60, "max sim seconds per episode")
		dtSec     = flag.Float64("dt-sec", BaseStepSec, "simulation tick seconds")

		numAgents   = flag.Int("agents", 64, "agents per episode (training); scale up later")
		departAfter = flag.Float64("depart-after-sec", 45*60, "flight departure time (sec from episode start)")
		speed       = flag.Float64("speed", 1.6, "agent speed (units/sec)")

		// DQN
		replayCap        = flag.Int("replay", 20000, "replay buffer capacity")
		warmup           = flag.Int("warmup", 1000, "steps to collect before training")
		batchSize        = flag.Int("batch", 64, "minibatch size")
		trainEvery       = flag.Int("train-every", 10, "train every N decision-completions")
		targetEvery      = flag.Int("target-every", 200, "target net sync every N training steps (via save/load)")
		gamma            = flag.Float64("gamma", 0.995, "discount factor per BaseStepSec")
		epsStart         = flag.Float64("eps-start", 0.7, "epsilon start")
		epsEnd           = flag.Float64("eps-end", 0.05, "epsilon end")
		epsDecayEpisodes = flag.Int("eps-decay-episodes", 150, "episodes over which epsilon decays")

		lr       = flag.Float64("lr", 0.0008, "learning rate")
		gradClip = flag.Float64("grad-clip", 1.0, "gradient clip")

		// Model I/O
		loadPath  = flag.String("load", "", "load existing model from path")
		resume    = flag.Bool("resume", false, "auto-load latest checkpoint from --out dir and continue training")
		saveEvery = flag.Int("save-every", 25, "save model every N episodes")

		// Airport gen knobs
		z0w = flag.Float64("z0w", 200, "zone0 width")
		z0h = flag.Float64("z0h", 120, "zone0 height")
		z1w = flag.Float64("z1w", 260, "zone1 width")
		z1h = flag.Float64("z1h", 140, "zone1 height")
		z2w = flag.Float64("z2w", 120, "zone2 width")
		z2h = flag.Float64("z2h", 120, "zone2 height")

		kNN = flag.Int("knn", 5, "k-nearest edges per node (per zone)")

		wp0 = flag.Int("wp0", 60, "waypoints zone0")
		wp1 = flag.Int("wp1", 80, "waypoints zone1")
		wp2 = flag.Int("wp2", 30, "waypoints zone2")

		checkins   = flag.Int("checkins", 8, "checkin desks")
		securities = flag.Int("securities", 3, "security checkpoints")
		gates      = flag.Int("gates", 8, "gates")

		food0   = flag.Int("food0", 4, "food stalls zone0")
		drink0  = flag.Int("drink0", 4, "drink stalls zone0")
		wc0     = flag.Int("wc0", 4, "wc zone0")
		bench0  = flag.Int("bench0", 6, "benches zone0")
		social0 = flag.Int("social0", 2, "social spots zone0")
		calm0   = flag.Int("calm0", 2, "calm spots zone0")

		food1   = flag.Int("food1", 6, "food stalls zone1")
		drink1  = flag.Int("drink1", 6, "drink stalls zone1")
		wc1     = flag.Int("wc1", 4, "wc zone1")
		bench1  = flag.Int("bench1", 8, "benches zone1")
		social1 = flag.Int("social1", 2, "social spots zone1")
		calm1   = flag.Int("calm1", 2, "calm spots zone1")

		// Visualization server
		vizPort    = flag.Int("viz-port", 8080, "visualization server port")
		vizEnabled = flag.Bool("viz", false, "enable visualization server")
	)
	flag.Parse()

	phase := parsePhase(*phaseS)

	fmt.Println("=== Airport NPC RL (LOOM + DQN) ===")
	fmt.Printf("phase=%s episodes=%d agents=%d seed=%d\n", phase.String(), *episodes, *numAgents, *seed)
	if *resume {
		fmt.Println("Resume mode enabled - will auto-load latest checkpoint")
	}

	// Reward and needs configs (tune via code or promote to flags later)
	rewCfg := RewardCfg{
		TimePenaltyPerSec: 0.001,

		NeedPenaltyHunger: 0.004,
		NeedPenaltyThirst: 0.004,
		NeedPenaltyWC:     0.004,
		NeedPenaltyTired:  0.002,
		NeedPenaltySocial: 0.001,
		NeedPenaltyPanic:  0.006,

		StageBonusCheckin:  2.0,
		StageBonusSecurity: 2.0,
		StageBonusGate:     2.0,
		StageBonusPlane:    6.0,
		MissFlightPenalty:  -10.0,
	}
	needsCfg := NeedsCfg{
		HungerRatePerSec: 1.0 / (60 * 60), // reaches 1 in ~1h
		ThirstRatePerSec: 1.2 / (60 * 60),
		WCRatePerSec:     0.9 / (60 * 60),
		TiredRatePerSec:  0.6 / (60 * 60),
		SocialRatePerSec: 0.3 / (60 * 60),
		PanicRatePerSec:  0.6 / (60 * 60),
		SmokeRatePerSec:  1.0 / (30 * 60), // ~30min to full for heavy smoker (scaled by SmokerLevel)

		EatGain:    0.7,
		DrinkGain:  0.7,
		WCGain:     0.8,
		RestGain:   0.6,
		SocialGain: 0.5,
		CalmGain:   0.6,
		SmokeGain:  0.8,
	}

	// ---- Model init/load ----
	var q *QNet
	var err error
	startEpisode := 0 // Episode offset when resuming

	// Handle --resume flag: find latest checkpoint
	effectiveLoadPath := *loadPath
	if *resume && effectiveLoadPath == "" {
		latestPath, latestEp := findLatestCheckpoint(*outDir)
		if latestPath != "" {
			effectiveLoadPath = latestPath
			startEpisode = latestEp
			fmt.Printf("Resume: found checkpoint at episode %d\n", latestEp)
		} else {
			fmt.Println("Resume: no checkpoint found, starting fresh")
		}
	}

	if effectiveLoadPath != "" {
		q, err = LoadQNet(effectiveLoadPath, "qnet")
		if err != nil {
			panic(err)
		}
		fmt.Println("Loaded model:", effectiveLoadPath)

		// If loading without resume flag, try to extract episode from filename
		if !*resume && startEpisode == 0 {
			startEpisode = extractEpisodeFromPath(effectiveLoadPath)
		}
	} else {
		q = NewQNet(*seed)
	}

	// target network
	tmpTarget := filepath.Join(*outDir, "tmp_target.json")
	_ = q.Save(tmpTarget, "qnet")
	target, _ := LoadQNet(tmpTarget, "qnet")

	replay := NewReplay(*replayCap, *seed+1)
	rng := rand.New(rand.NewSource(*seed + 2))

	globalDecisionCount := 0
	globalTrainSteps := 0

	// Visualization server
	var vizServer *server.Server
	var paused int32 // atomic flag for pause state
	var speedMult float64 = 1.0

	if *vizEnabled {
		vizServer = server.NewServer(*vizPort)
		vizServer.GetHub().SetPauseCallback(func(p bool) {
			if p {
				atomic.StoreInt32(&paused, 1)
			} else {
				atomic.StoreInt32(&paused, 0)
			}
		})
		vizServer.GetHub().SetSpeedChangeCallback(func(s float64) {
			if s > 0 && s <= 10 {
				speedMult = s
			}
		})
		vizServer.Start()
		fmt.Printf("Visualization server started on http://localhost:%d\n", *vizPort)
	}

	// Throttle for visualization updates
	lastVizUpdate := time.Now()
	vizUpdateInterval := time.Millisecond * 50 // ~20 FPS

	// Real-time pacing for visualization mode
	var lastTickTime time.Time

	for ep := 1; ep <= *episodes; ep++ {
		// Total episode number (for saving and logging)
		totalEp := startEpisode + ep

		// fresh airport every episode (your "random airports" requirement)
		// Random orientation for training variation (reproducible via seed)
		orientRng := rand.New(rand.NewSource(*seed + int64(totalEp*77777)))
		flipH := orientRng.Float32() < 0.5
		flipV := orientRng.Float32() < 0.5
		swapXY := orientRng.Float32() < 0.5

		airportCfg := AirportGenCfg{
			Seed: *seed + int64(totalEp*99991),

			WaypointsZone0: *wp0,
			WaypointsZone1: *wp1,
			WaypointsZone2: *wp2,

			Checkins:   *checkins,
			Securities: *securities,
			Gates:      *gates,

			FoodZone0: *food0, DrinkZone0: *drink0, WCZone0: *wc0, BenchZone0: *bench0,
			FoodZone1: *food1, DrinkZone1: *drink1, WCZone1: *wc1, BenchZone1: *bench1,

			SocialZone0: *social0, CalmZone0: *calm0,
			SocialZone1: *social1, CalmZone1: *calm1,

			KNearest: *kNN,

			Z0W: float32(*z0w), Z0H: float32(*z0h),
			Z1W: float32(*z1w), Z1H: float32(*z1h),
			Z2W: float32(*z2w), Z2H: float32(*z2h),

			FlipHorizontal: flipH,
			FlipVertical:   flipV,
			SwapXY:         swapXY,
		}
		airport := GenerateRandomAirport(airportCfg)

		env := NewEnv(airport, *numAgents, *seed+int64(totalEp*1337), float32(*departAfter))

		// Update visualization server with new airport and broadcast to clients
		if vizServer != nil {
			airportDTO := convertAirportToDTO(airport, airportCfg)
			vizServer.SetAirport(airportDTO)
			vizServer.GetHub().BroadcastAirport(airportDTO)
		}
		dt := float32(*dtSec)
		maxT := float32(*maxSimSec)
		spd := float32(*speed)

		// epsilon schedule (based on total episodes including resumed)
		eps := float32(*epsEnd)
		if totalEp < *epsDecayEpisodes {
			t := float32(totalEp) / float32(max(1, *epsDecayEpisodes))
			eps = float32(*epsStart)*(1-t) + float32(*epsEnd)*t
		}

		// pending transitions tracked inside agents:
		// agent.LastObs/LastAct/PendingR accumulate until task completes
		epReturn := float32(0)
		epDecisions := 0

		// Reset tick timing at start of episode
		lastTickTime = time.Now()

		for env.NowSec < maxT {
			// Handle pause state
			for atomic.LoadInt32(&paused) == 1 {
				time.Sleep(time.Millisecond * 100)
				lastTickTime = time.Now() // Reset timing after unpause
			}

			// Real-time pacing for visualization mode
			// Each tick takes ~50ms real time, speed affects simulation time advance
			if vizServer != nil {
				const tickDuration = time.Millisecond * 50 // Fixed real-time per tick
				elapsed := time.Since(lastTickTime)
				if elapsed < tickDuration {
					time.Sleep(tickDuration - elapsed)
				}
				lastTickTime = time.Now()
			}

			// 1) tick environment (with speed multiplier for simulation time)
			effectiveDt := dt * float32(speedMult)
			env.tickAll(effectiveDt, needsCfg)

			// 2) per-agent reward tick + decision/task completion handling
			for i := range env.Agents {
				a := &env.Agents[i]
				if a.Done {
					continue
				}

				// accumulate tick reward if agent is in a pending decision
				rt := env.rewardTick(a, rewCfg, dt, phase)
				epReturn += rt
				a.Score += rt
				if a.HasPending {
					a.PendingR += rt
					a.PendingT += dt
				}

				// task completion?
				if a.Task.Active && a.Task.RemainSec <= 0 {
					stageBonus := env.finishTask(a, needsCfg, rewCfg, phase)
					epReturn += stageBonus
					a.Score += stageBonus
					if a.HasPending {
						a.PendingR += stageBonus
					}

					// if missed flight, terminal penalty already handled in rewardTick via MissFlightPenalty
					doneNow := a.Done

					// build transition and push to replay
					if a.HasPending {
						legal2 := env.legalActions(a, phase)
						s2 := env.observe(a, legal2)

						discSteps := a.PendingT / float32(BaseStepSec)
						disc := powf(float32(*gamma), discSteps)

						replay.Add(Transition{
							S:        a.LastObs,
							A:        int(a.LastAct),
							R:        a.PendingR,
							S2:       s2,
							Done:     doneNow,
							Legal2:   legal2,
							Discount: disc,
						})

						a.HasPending = false
						a.PendingR = 0
						a.PendingT = 0
					}
				}

				// decide new action if idle and not done
				if !a.Done && (!a.Task.Active) {
					legal := env.legalActions(a, phase)
					obs := env.observe(a, legal)

					qvals := q.Forward(obs)
					act := epsilonGreedy(qvals, legal, eps, rng)

					// start macro-task
					env.startTask(a, Action(act), spd)

					// start pending transition window
					a.LastObs = obs
					a.LastAct = Action(act)
					a.LastLegal = legal
					a.HasPending = true
					a.PendingR = 0
					a.PendingT = 0

					globalDecisionCount++
					epDecisions++
				}
			}

			// end episode if everyone done
			allDone := true
			for i := range env.Agents {
				if !env.Agents[i].Done {
					allDone = false
					break
				}
			}
			if allDone {
				break
			}

			// Broadcast state to visualization clients
			if vizServer != nil && time.Since(lastVizUpdate) >= vizUpdateInterval {
				state := buildStateDTO(env, airport, totalEp, startEpisode+*episodes, phase, eps, epReturn, epDecisions, replay.Len(), globalTrainSteps, float32(*maxSimSec))
				vizServer.GetHub().BroadcastState(state)
				lastVizUpdate = time.Now()
			}

			// 3) Train periodically (decision-completions are the "steps" here)
			if replay.Len() >= *warmup && (globalDecisionCount%*trainEvery == 0) {
				batch := replay.Sample(*batchSize)

				// Build LOOM training batches:
				// target vector = currentQ with chosen action replaced by Bellman target
				tb := make([]nn.TrainingBatch, 0, len(batch))
				for _, tr := range batch {
					qNow := q.Forward(tr.S)
					qNext := target.Forward(tr.S2)

					// max over legal actions in s2
					maxNext := float32(0)
					found := false
					for i := 0; i < ActionCount; i++ {
						if tr.Legal2 != nil && i < len(tr.Legal2) && !tr.Legal2[i] {
							continue
						}
						if !found || qNext[i] > maxNext {
							maxNext = qNext[i]
							found = true
						}
					}
					if !found {
						maxNext = 0
					}

					bellman := tr.R
					if !tr.Done {
						bellman = tr.R + tr.Discount*maxNext
					}

					targetVec := make([]float32, ActionCount)
					copy(targetVec, qNow)
					targetVec[tr.A] = bellman

					tb = append(tb, nn.TrainingBatch{
						Input:  tr.S,
						Target: targetVec,
					})
				}

				cfg := &nn.TrainingConfig{
					Epochs:          1,
					LearningRate:    float32(*lr),
					UseGPU:          false,
					PrintEveryBatch: 0,
					GradientClip:    float32(*gradClip),
					LossType:        "mse",
					Verbose:         false,
				}

				_, terr := q.Net.Train(tb, cfg)
				if terr != nil {
					fmt.Println("train error:", terr)
				}

				globalTrainSteps++

				// sync target net via save/load (simple + robust)
				if globalTrainSteps%*targetEvery == 0 {
					_ = q.Save(tmpTarget, "qnet")
					target, _ = LoadQNet(tmpTarget, "qnet")
				}
			}
		}

		fmt.Printf("ep=%d (total=%d) return=%.3f decisions=%d replay=%d eps=%.3f\n",
			ep, totalEp, epReturn, epDecisions, replay.Len(), eps)

		// Broadcast episode completion
		if vizServer != nil {
			vizServer.GetHub().BroadcastEpisode(totalEp, epReturn, phase.String())
		}

		if *saveEvery > 0 && ep%*saveEvery == 0 {
			path := filepath.Join(*outDir, fmt.Sprintf("qnet_ep_%06d.json", totalEp))
			if err := q.Save(path, "qnet"); err != nil {
				fmt.Println("save error:", err)
			} else {
				fmt.Println("saved:", path)
			}
			// also dump small run metadata
			meta := map[string]any{
				"episode":       totalEp,
				"session_ep":    ep,
				"start_episode": startEpisode,
				"phase":         phase.String(),
				"seed":          *seed,
				"time":          time.Now().Format(time.RFC3339),
			}
			b, _ := json.MarshalIndent(meta, "", "  ")
			_ = os.WriteFile(filepath.Join(*outDir, "latest_meta.json"), b, 0o644)
		}
	}

	fmt.Println("done.")
}

// findLatestCheckpoint scans the output directory for checkpoint files and returns the latest one.
func findLatestCheckpoint(outDir string) (string, int) {
	pattern := filepath.Join(outDir, "qnet_ep_*.json")
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		return "", 0
	}

	var latestPath string
	var latestEp int

	for _, path := range matches {
		ep := extractEpisodeFromPath(path)
		if ep > latestEp {
			latestEp = ep
			latestPath = path
		}
	}

	return latestPath, latestEp
}

// extractEpisodeFromPath extracts the episode number from a checkpoint filename.
// Expected format: qnet_ep_000050.json -> 50
func extractEpisodeFromPath(path string) int {
	base := filepath.Base(path)
	// Try to parse qnet_ep_NNNNNN.json format
	var ep int
	_, err := fmt.Sscanf(base, "qnet_ep_%d.json", &ep)
	if err != nil {
		return 0
	}
	return ep
}

// convertAirportToDTO converts the internal Airport to a DTO for visualization.
func convertAirportToDTO(airport *Airport, _ AirportGenCfg) *server.AirportDTO {
	dto := &server.AirportDTO{
		Nodes: make([]server.NodeDTO, len(airport.Nodes)),
		Edges: make([]server.EdgeDTO, 0),
		Zones: make([]server.ZoneDTO, 3),
	}

	// Calculate zone bounds from actual node positions (post-transform)
	zoneMinX := [3]float32{1e9, 1e9, 1e9}
	zoneMaxX := [3]float32{-1e9, -1e9, -1e9}
	zoneMinY := [3]float32{1e9, 1e9, 1e9}
	zoneMaxY := [3]float32{-1e9, -1e9, -1e9}

	for i, n := range airport.Nodes {
		z := int(n.Zone)
		if n.X < zoneMinX[z] {
			zoneMinX[z] = n.X
		}
		if n.X > zoneMaxX[z] {
			zoneMaxX[z] = n.X
		}
		if n.Y < zoneMinY[z] {
			zoneMinY[z] = n.Y
		}
		if n.Y > zoneMaxY[z] {
			zoneMaxY[z] = n.Y
		}
		dto.Nodes[i] = server.NodeDTO{
			ID:             n.ID,
			Zone:           z,
			Type:           server.GetNodeTypeString(int(n.Type)),
			X:              n.X,
			Y:              n.Y,
			BaseServiceSec: n.BaseServiceSec,
			Capacity:       n.Capacity,
		}
	}

	// Set zone bounds with padding
	zoneNames := []string{"landside", "airside", "tarmac"}
	for z := 0; z < 3; z++ {
		padding := float32(5)
		dto.Zones[z] = server.ZoneDTO{
			ID:   z,
			Name: zoneNames[z],
			MinX: zoneMinX[z] - padding,
			MinY: zoneMinY[z] - padding,
			MaxX: zoneMaxX[z] + padding,
			MaxY: zoneMaxY[z] + padding,
		}
	}

	// Collect edges (avoiding duplicates for bidirectional edges)
	seen := make(map[[2]int]bool)
	for from, edges := range airport.Adj {
		for _, e := range edges {
			key := [2]int{from, e.To}
			if from > e.To {
				key = [2]int{e.To, from}
			}
			if !e.OneWay && seen[key] {
				continue
			}
			seen[key] = true
			dto.Edges = append(dto.Edges, server.EdgeDTO{
				From:   from,
				To:     e.To,
				Length: e.Length,
				OneWay: e.OneWay,
			})
		}
	}

	return dto
}

// buildStateDTO creates a StateDTO from the current environment state.
func buildStateDTO(env *Env, airport *Airport, episode, totalEpisodes int, phase CurriculumPhase, epsilon, epReturn float32, decisions, replaySize, trainSteps int, maxSimSec float32) server.StateDTO {
	agents := make([]server.AgentDTO, len(env.Agents))

	var active, boarded, missed int
	for i, a := range env.Agents {
		// Calculate interpolated position for smooth rendering
		posX, posY := airport.Nodes[a.PosNode].X, airport.Nodes[a.PosNode].Y

		// Interpolate position during walking
		if a.Walking.Active {
			fromNode := airport.Nodes[a.Walking.FromNode]
			toNode := airport.Nodes[a.Walking.ToNode]
			progress := a.Walking.Progress
			posX = fromNode.X + (toNode.X-fromNode.X)*progress
			posY = fromNode.Y + (toNode.Y-fromNode.Y)*progress
		} else if a.Task.Active && a.Task.TargetNode >= 0 && a.Task.TargetNode < len(airport.Nodes) {
			// Walking done but task still active - show at target position
			posX = airport.Nodes[a.Task.TargetNode].X
			posY = airport.Nodes[a.Task.TargetNode].Y
		}

		agents[i] = server.AgentDTO{
			ID:          a.ID,
			PosNode:     a.PosNode,
			Zone:        int(a.Zone),
			Stage:       server.GetStageString(int(a.Stage)),
			CheckinNode: a.CheckinNode,
			SecEntry:    a.SecEntry,
			GateNode:    a.GateNode,
			PlaneNode:   a.PlaneNode,
			FlightID:    0, // Not tracked in this version
			DepartAtSec: a.DepartAtSec,
			Needs: server.NeedsDTO{
				Hunger: a.Needs.Hunger,
				Thirst: a.Needs.Thirst,
				Pee:    a.Needs.WC,
				Poo:    a.Needs.WC,
				Tired:  a.Needs.Tired,
				Social: a.Needs.Social,
				Panic:  a.Needs.Panic,
			},
			Walking: server.WalkStateDTO{
				Active:    a.Walking.Active,
				FromNode:  a.Walking.FromNode,
				ToNode:    a.Walking.ToNode,
				Progress:  a.Walking.Progress,
				TotalDist: a.Walking.TotalDist,
			},
			Task: server.TaskDTO{
				Active:     a.Task.Active,
				Action:     server.GetActionString(int(a.Task.Action)),
				TargetNode: a.Task.TargetNode,
				RemainSec:  a.Task.RemainSec,
			},
			Done:    a.Done,
			Missed:  a.Missed,
			Boarded: a.Boarded,
			Score:   a.Score,
			PosX:    posX,
			PosY:    posY,
		}

		if a.Done {
			if a.Boarded {
				boarded++
			} else if a.Missed {
				missed++
			}
		} else {
			active++
		}
	}

	return server.StateDTO{
		NowSec:    env.NowSec,
		MaxSimSec: maxSimSec,
		Agents:    agents,
		Weather: server.WeatherDTO{
			Temperature: 0.5,
			Rain:        0,
			Snow:        0,
			Humidity:    0.4,
		},
		Metrics: server.MetricsDTO{
			Episode:          episode,
			TotalEpisodes:    totalEpisodes,
			Phase:            phase.String(),
			Epsilon:          epsilon,
			EpisodeReturn:    epReturn,
			Decisions:        decisions,
			ReplayBufferSize: replaySize,
			TrainSteps:       trainSteps,
		},
		AgentCounts: server.AgentCountsDTO{
			Total:   len(env.Agents),
			Active:  active,
			Boarded: boarded,
			Missed:  missed,
		},
	}
}
