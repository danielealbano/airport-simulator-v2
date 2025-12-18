package env

import (
	"math"
	"math/rand"
	"sort"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

// BoardingWindowSec is the time before departure when boarding opens (30 minutes).
const BoardingWindowSec = 30 * 60

// EpisodeStats tracks statistics during an episode.
type EpisodeStats struct {
	POIUsage      map[string]int // node type -> usage count
	ActionCounts  map[string]int // action -> count
	QueueAbandons int            // total queue abandonments
}

// NewEpisodeStats creates a new EpisodeStats with initialized maps.
func NewEpisodeStats() *EpisodeStats {
	return &EpisodeStats{
		POIUsage:     make(map[string]int),
		ActionCounts: make(map[string]int),
	}
}

// Env represents the simulation environment.
type Env struct {
	Airport  *airport.Airport
	Agents   []agent.Agent
	Weather  Weather
	Queues   *QueueManager
	Flights  *FlightSchedule
	Stats    *EpisodeStats
	NowSec   float32
	MaxDist  float32
	WalkPath bool // When true, agents walk through waypoints step-by-step
	rand     *rand.Rand
}

// pow32 computes x^y for float32 values.
func pow32(x, y float32) float32 {
	return float32(math.Pow(float64(x), float64(y)))
}

// NewEnv creates a new environment.
func NewEnv(ap *airport.Airport, numAgents int, seed int64, departAfterSec, departSpreadSec, arriveMinAdvSec, arriveMaxAdvSec float32, weather Weather, walkPath bool, rewCfg config.RewardCfg) *Env {
	r := rand.New(rand.NewSource(seed))

	env := &Env{
		Airport:  ap,
		Agents:   make([]agent.Agent, numAgents),
		Weather:  weather,
		Queues:   NewQueueManager(),
		Stats:    NewEpisodeStats(),
		NowSec:   0,
		MaxDist:  ap.EstimateMaxDist(),
		WalkPath: walkPath,
		rand:     r,
	}

	// Build flight schedule from gates (no more plane nodes)
	gates := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)
	env.Flights = NewFlightScheduleFromGates(gates, departAfterSec, departSpreadSec, r)

	// Get spawn and assignment nodes
	dropNodes := collectDropNodes(ap)
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)

	for i := 0; i < numAgents; i++ {
		// Spawn at random drop node (bus/car/taxi)
		spawn := dropNodes[r.Intn(len(dropNodes))]
		entrance := entrances[r.Intn(len(entrances))]
		checkin := checkins[r.Intn(len(checkins))]
		sec := secEntries[r.Intn(len(secEntries))]

		// Assign flight (gate is the final destination)
		flightID, gateNode, departAt := env.Flights.AssignFlight(r)

		// Calculate arrival time: random between (departAt - maxAdv) and (departAt - minAdv)
		// Clamped to 0 at minimum (can't arrive before simulation starts)
		earliestArrival := maxf(0, departAt-arriveMaxAdvSec)
		latestArrival := maxf(0, departAt-arriveMinAdvSec)
		arrivalTime := earliestArrival + r.Float32()*(latestArrival-earliestArrival)

		// Create profile first to get smoker level for needs initialization
		profile := randomProfile(r)

		// Calculate starting score based on expected wait time
		waitHours := (departAt - arrivalTime) / 3600.0
		startingScore := rewCfg.StartingScoreBase * pow32(waitHours, rewCfg.StartingScoreExponent)

		env.Agents[i] = agent.Agent{
			ID:           i,
			Gender:       randomGender(r),
			Age:          randomAge(r),
			PosNode:      spawn,
			Zone:         airport.ZoneOutside,
			Stage:        agent.StageToEntrance,
			EntranceNode: entrance,
			CheckinNode:  checkin,
			SecEntry:     sec,
			GateNode:     gateNode,
			FlightID:     flightID,
			DepartAtSec:  departAt,
			ArrivesAtSec: arrivalTime,
			Arrived:      arrivalTime == 0, // If arrival is 0, they start arrived
			Needs:        randomNeeds(r, profile.SmokerLevel),
			Profile:      profile,
			InQueueNode:  -1, // Not in any queue initially
			Score:        startingScore,
		}
	}

	return env
}

// collectDropNodes gathers all drop node types from the outside zone.
func collectDropNodes(ap *airport.Airport) []int {
	drops := make([]int, 0)
	drops = append(drops, ap.GetNodesByTypeZone(airport.ZoneOutside, airport.NodeBusDrop)...)
	drops = append(drops, ap.GetNodesByTypeZone(airport.ZoneOutside, airport.NodeCarDrop)...)
	drops = append(drops, ap.GetNodesByTypeZone(airport.ZoneOutside, airport.NodeTaxiDrop)...)
	return drops
}

func randomNeeds(r *rand.Rand, smokerLevel float32) agent.Needs {
	smoke := float32(0)
	if smokerLevel > 0 {
		smoke = clamp01(r.Float32() * 0.3 * smokerLevel)
	}
	return agent.Needs{
		Hunger: clamp01(r.Float32() * 0.5),
		Thirst: clamp01(r.Float32() * 0.5),
		Pee:    clamp01(r.Float32() * 0.4),
		Poo:    clamp01(r.Float32() * 0.3),
		Tired:  clamp01(r.Float32() * 0.4),
		Social: clamp01(r.Float32() * 0.4),
		Panic:  clamp01(r.Float32() * 0.2),
		Smoke:  smoke,
	}
}

func randomProfile(r *rand.Rand) agent.Profile {
	p := agent.Profile{
		Introvert:   r.Float32(),
		StressProne: r.Float32(),
		Patience:    r.Float32(),
		WorkType:    agent.WorkType(r.Intn(3)),
		SmokerLevel: randomSmokerLevel(r),
	}
	for i := 0; i < int(agent.CuisineCount); i++ {
		p.FoodPrefs[i] = r.Float32()
	}
	return p
}

// randomSmokerLevel assigns smoker level: ~70% non, ~15% light, ~10% medium, ~5% heavy
func randomSmokerLevel(r *rand.Rand) float32 {
	roll := r.Float32()
	switch {
	case roll < 0.70:
		return 0.0
	case roll < 0.85:
		return 0.3
	case roll < 0.95:
		return 0.6
	default:
		return 1.0
	}
}

// randomGender assigns gender: ~50% male, ~48% female, ~2% other
func randomGender(r *rand.Rand) agent.Gender {
	roll := r.Float32()
	switch {
	case roll < 0.50:
		return agent.GenderMale
	case roll < 0.98:
		return agent.GenderFemale
	default:
		return agent.GenderOther
	}
}

// randomAge returns a weighted random age favoring business travelers (25-55).
// Distribution: 5% child (5-12), 15% young adult (18-25), 45% adult (26-45),
// 25% middle age (46-60), 10% senior (61-80)
func randomAge(r *rand.Rand) int {
	roll := r.Float32()
	switch {
	case roll < 0.05:
		// Child: 5-12
		return 5 + r.Intn(8)
	case roll < 0.20:
		// Young adult: 18-25
		return 18 + r.Intn(8)
	case roll < 0.65:
		// Adult: 26-45
		return 26 + r.Intn(20)
	case roll < 0.90:
		// Middle age: 46-60
		return 46 + r.Intn(15)
	default:
		// Senior: 61-80
		return 61 + r.Intn(20)
	}
}

// Tick advances the simulation by dt seconds.
func (e *Env) Tick(dt float32, needsCfg config.NeedsCfg) {
	e.NowSec += dt

	for i := range e.Agents {
		a := &e.Agents[i]
		if a.Done {
			continue
		}

		// Check if agent has arrived at airport
		if !a.Arrived && e.NowSec >= a.ArrivesAtSec {
			a.Arrived = true
		}

		// Skip agents that haven't arrived yet
		if !a.Arrived {
			continue
		}

		e.updateNeeds(a, dt, needsCfg)
		e.updateWalking(a, dt)
		e.updateTask(a, dt)
		e.checkFlightMissed(a)
	}
}

func (e *Env) updateNeeds(a *agent.Agent, dt float32, cfg config.NeedsCfg) {
	panicMod := e.Weather.PanicModifier() * (1 + a.Profile.StressProne*0.5)
	tiredMod := e.Weather.TiredModifier()
	socialMod := 1.0 - a.Profile.Introvert*0.3

	blockedNeed := agent.NeedIdxNone
	if a.Task.Active {
		isBeingServed := true
		if a.Task.Action.RequiresPOI() && a.Task.TargetNode >= 0 {
			if q := e.Queues.Get(a.Task.TargetNode); q != nil {
				isBeingServed = q.IsAtFront(a.ID)
			}
		}
		if isBeingServed {
			blockedNeed = a.Task.Action.BlocksNeed()
		}
	}

	if blockedNeed != agent.NeedIdxHunger {
		a.Needs.Hunger = clamp01(a.Needs.Hunger + cfg.HungerRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxThirst {
		a.Needs.Thirst = clamp01(a.Needs.Thirst + cfg.ThirstRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxPee {
		peeAgeMod := a.AgeModifierPee()
		a.Needs.Pee = clamp01(a.Needs.Pee + cfg.PeeRatePerSec*dt*peeAgeMod)
	}
	if blockedNeed != agent.NeedIdxPoo {
		a.Needs.Poo = clamp01(a.Needs.Poo + cfg.PooRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxTired {
		tiredAgeMod := a.AgeModifierTired()
		a.Needs.Tired = clamp01(a.Needs.Tired + cfg.TiredRatePerSec*dt*tiredMod*tiredAgeMod)
	}
	if blockedNeed != agent.NeedIdxSocial {
		a.Needs.Social = clamp01(a.Needs.Social + cfg.SocialRatePerSec*dt*socialMod)
	}

	if blockedNeed != agent.NeedIdxSmoke && a.Profile.SmokerLevel > 0 {
		a.Needs.Smoke = clamp01(a.Needs.Smoke + cfg.SmokeRatePerSec*dt*a.Profile.SmokerLevel)
	}

	if blockedNeed != agent.NeedIdxPanic {
		localOcc := float32(e.Queues.Occupancy(a.PosNode))
		crowdPanic := cfg.PanicRatePerSec * dt * clamp01(localOcc/10.0)

		timeLeft := (a.DepartAtSec - e.NowSec) / a.DepartAtSec
		timePanic := cfg.PanicRatePerSec * dt * (1 - clamp01(timeLeft)) * 0.5

		// Critical needs cascade into panic
		const critThreshold = float32(0.85)
		panicFromNeeds := float32(0)
		if a.Needs.Hunger >= critThreshold {
			panicFromNeeds += (a.Needs.Hunger - critThreshold) * 0.4
		}
		if a.Needs.Thirst >= critThreshold {
			panicFromNeeds += (a.Needs.Thirst - critThreshold) * 0.4
		}
		if a.Needs.Pee >= critThreshold {
			panicFromNeeds += (a.Needs.Pee - critThreshold) * 0.8 // Urgency causes panic
		}
		if a.Needs.Poo >= critThreshold {
			panicFromNeeds += (a.Needs.Poo - critThreshold) * 1.0 // More urgent
		}
		if a.Needs.Tired >= critThreshold {
			panicFromNeeds += (a.Needs.Tired - critThreshold) * 0.3
		}

		totalPanic := (crowdPanic + timePanic + panicFromNeeds*dt) * panicMod
		a.Needs.Panic = clamp01(a.Needs.Panic + totalPanic)
	}
}

func (e *Env) updateWalking(a *agent.Agent, dt float32) {
	if !a.Walking.Active {
		return
	}

	speed := float32(1.6) * a.AgeModifierWalkSpeed() // m/s base walking speed adjusted for age
	speed *= 1 - a.Needs.Tired*0.3

	a.Walking.ElapsedSec += dt
	traveled := speed * dt

	// Path mode: walk segment-by-segment through waypoints
	if len(a.Walking.Path) > 1 {
		// Progress on current segment
		if a.Walking.SegmentLen > 0 {
			a.Walking.Progress += traveled / a.Walking.SegmentLen
		} else {
			a.Walking.Progress = 1.0
		}

		// Move to next segment when current is done
		for a.Walking.Progress >= 1.0 && a.Walking.PathIdx < len(a.Walking.Path)-1 {
			// Calculate overflow distance before moving to next segment
			overflowProgress := a.Walking.Progress - 1.0
			oldSegmentLen := a.Walking.SegmentLen
			overflowDist := overflowProgress * oldSegmentLen

			// Arrived at next node in path
			nextNode := a.Walking.Path[a.Walking.PathIdx+1]
			destZone := e.Airport.Nodes[nextNode].Zone

			// GUARD: Post-security agents cannot walk to landside
			if a.Stage >= agent.StageToGate && destZone == airport.ZoneLandside {
				a.Walking = agent.WalkState{}
				return
			}

			a.PosNode = nextNode
			a.Zone = destZone
			a.Walking.PathIdx++

			// Check if we've reached the final destination
			if a.Walking.PathIdx >= len(a.Walking.Path)-1 {
				a.Walking = agent.WalkState{}
				return
			}

			// Setup next segment
			fromNode := a.Walking.Path[a.Walking.PathIdx]
			toNode := a.Walking.Path[a.Walking.PathIdx+1]
			a.Walking.FromNode = fromNode
			a.Walking.ToNode = toNode
			a.Walking.SegmentLen = e.segmentDist(fromNode, toNode)

			// Convert overflow distance to progress on new segment
			if a.Walking.SegmentLen > 0 {
				a.Walking.Progress = overflowDist / a.Walking.SegmentLen
			} else {
				a.Walking.Progress = 1.0 // Zero-length segment, skip it
			}
		}
	} else {
		// Direct mode: single segment from start to end
		a.Walking.Progress += traveled / a.Walking.TotalDist

		if a.Walking.Progress >= 1.0 {
			destZone := e.Airport.Nodes[a.Walking.ToNode].Zone

			// GUARD: Post-security agents cannot walk to landside
			if a.Stage >= agent.StageToGate && destZone == airport.ZoneLandside {
				a.Walking = agent.WalkState{}
				return
			}

			a.PosNode = a.Walking.ToNode
			a.Zone = destZone
			a.Walking = agent.WalkState{}
		}
	}
}

// segmentDist returns the distance between two adjacent nodes.
func (e *Env) segmentDist(from, to int) float32 {
	for _, edge := range e.Airport.Adj[from] {
		if edge.To == to {
			return edge.Length
		}
	}
	// Fallback to euclidean if edge not found
	n1, n2 := e.Airport.Nodes[from], e.Airport.Nodes[to]
	dx, dy := n2.X-n1.X, n2.Y-n1.Y
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

func (e *Env) updateTask(a *agent.Agent, dt float32) {
	if !a.Task.Active {
		return
	}
	a.Task.RemainSec -= dt
}

func (e *Env) checkFlightMissed(a *agent.Agent) {
	if e.NowSec > a.DepartAtSec && !a.Boarded {
		a.Missed = true
		a.Done = true
	}
}

// StartWalking begins walking to a destination.
func (e *Env) StartWalking(a *agent.Agent, toNode int) {
	d := e.Airport.Distance(a.PosNode, toNode)
	if math.IsInf(float64(d), 1) {
		return // Unreachable
	}

	if e.WalkPath {
		// Path mode: compute full path through waypoints
		path := e.Airport.ShortestPath(a.PosNode, toNode)
		if path == nil || len(path) < 2 {
			return // No valid path
		}

		// Calculate first segment length
		segLen := e.segmentDist(path[0], path[1])

		a.Walking = agent.WalkState{
			Active:     true,
			Path:       path,
			PathIdx:    0,
			FromNode:   path[0],
			ToNode:     path[1],
			Progress:   0,
			TotalDist:  d,
			SegmentLen: segLen,
		}
	} else {
		// Direct mode: single segment from start to end
		a.Walking = agent.WalkState{
			Active:    true,
			FromNode:  a.PosNode,
			ToNode:    toNode,
			Progress:  0,
			TotalDist: d,
		}
	}
}

// StartTask begins a task at the current location.
func (e *Env) StartTask(a *agent.Agent, act agent.Action, targetNode int) {
	serviceSec := act.ServiceTimeSec()

	// Reset queue tracking
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	if act.RequiresPOI() && targetNode >= 0 {
		node := e.Airport.Nodes[targetNode]
		q := e.Queues.GetOrCreate(targetNode, node.Capacity)
		q.Join(a.ID, e.NowSec)

		waitTime := q.WaitTime(a.ID, node.BaseServiceSec)
		serviceSec += waitTime

		// Track queue membership for abandonment
		a.InQueueNode = targetNode
	}

	// Handle queue for progress actions (checkin, gate, security)
	if act == agent.ActProgress && targetNode >= 0 {
		nodeType := e.Airport.Nodes[targetNode].Type
		if nodeType == airport.NodeCheckin || nodeType == airport.NodeGate ||
			nodeType == airport.NodeSecurityEntry {
			node := e.Airport.Nodes[targetNode]
			q := e.Queues.GetOrCreate(targetNode, node.Capacity)
			q.Join(a.ID, e.NowSec)

			waitTime := q.WaitTime(a.ID, node.BaseServiceSec)
			serviceSec += node.BaseServiceSec + waitTime // Include actual service time

			a.InQueueNode = targetNode
		}
	}

	a.Task = agent.Task{
		Active:       true,
		Action:       act,
		TargetNode:   targetNode,
		RemainSec:    serviceSec,
		StartedAtSec: e.NowSec,
	}
}

// FinishTask completes a task and applies effects.
func (e *Env) FinishTask(a *agent.Agent, needsCfg config.NeedsCfg) float32 {
	var stageBonus float32

	// Track action count
	e.Stats.ActionCounts[a.Task.Action.String()]++

	// Track POI usage if this action used a POI
	if a.Task.Action.RequiresPOI() && a.Task.TargetNode >= 0 {
		nodeType := e.Airport.Nodes[a.Task.TargetNode].Type
		e.Stats.POIUsage[nodeType.String()]++
	}

	if a.Task.TargetNode >= 0 {
		if q := e.Queues.Get(a.Task.TargetNode); q != nil {
			q.Leave(a.ID)
		}
	}

	switch a.Task.Action {
	case agent.ActFood:
		a.Needs.Hunger = clamp01(a.Needs.Hunger - needsCfg.EatGain)
	case agent.ActDrink:
		a.Needs.Thirst = clamp01(a.Needs.Thirst - needsCfg.DrinkGain)
	case agent.ActPee:
		a.Needs.Pee = clamp01(a.Needs.Pee - needsCfg.PeeGain)
	case agent.ActPoo:
		a.Needs.Poo = clamp01(a.Needs.Poo - needsCfg.PooGain)
	case agent.ActPeeOnGround:
		a.Needs.Pee = clamp01(a.Needs.Pee - needsCfg.PeeGain)
		a.Needs.Panic = clamp01(a.Needs.Panic + a.Task.Action.PanicPenalty())
	case agent.ActPooOnGround:
		a.Needs.Poo = clamp01(a.Needs.Poo - needsCfg.PooGain)
		a.Needs.Panic = clamp01(a.Needs.Panic + a.Task.Action.PanicPenalty())
	case agent.ActBench:
		// Proportional rest: gain scales with time actually spent resting
		maxServiceSec := agent.ActBench.ServiceTimeSec()
		actualServiceSec := e.NowSec - a.Task.StartedAtSec
		// Account for queue wait time (only count time at front of queue)
		if a.Task.TargetNode >= 0 {
			if q := e.Queues.Get(a.Task.TargetNode); q != nil {
				node := e.Airport.Nodes[a.Task.TargetNode]
				queueWait := float32(q.Len()) * node.BaseServiceSec
				actualServiceSec = maxf(0, actualServiceSec-queueWait)
			}
		}
		actualServiceSec = minf(actualServiceSec, maxServiceSec)
		proportion := actualServiceSec / maxServiceSec
		a.Needs.Tired = clamp01(a.Needs.Tired - needsCfg.RestGain*proportion)
	case agent.ActSleepOnGround:
		// Proportional rest for sleep on ground (less effective than bench)
		maxServiceSec := agent.ActSleepOnGround.ServiceTimeSec()
		actualServiceSec := minf(e.NowSec-a.Task.StartedAtSec, maxServiceSec)
		proportion := actualServiceSec / maxServiceSec
		a.Needs.Tired = clamp01(a.Needs.Tired - needsCfg.RestGain*0.7*proportion)
		a.Needs.Panic = clamp01(a.Needs.Panic + a.Task.Action.PanicPenalty())
	case agent.ActSocial, agent.ActTalkToPassenger:
		a.Needs.Social = clamp01(a.Needs.Social - needsCfg.SocialGain)
	case agent.ActCalm:
		a.Needs.Panic = clamp01(a.Needs.Panic - needsCfg.CalmGain)
	case agent.ActSmoke:
		a.Needs.Smoke = clamp01(a.Needs.Smoke - needsCfg.SmokeGain)
	}

	if a.Task.TargetNode >= 0 {
		stageBonus = e.checkStageProgress(a, a.Task.TargetNode)
	}

	// Clear queue tracking
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	a.Task = agent.Task{}
	return stageBonus
}

func (e *Env) checkStageProgress(a *agent.Agent, nodeID int) float32 {
	nType := e.Airport.Nodes[nodeID].Type
	prevStage := a.Stage

	switch a.Stage {
	case agent.StageToEntrance:
		if nType == airport.NodeEntrance {
			a.Stage = agent.StageToCheckin
		}
	case agent.StageToCheckin:
		if nType == airport.NodeCheckin {
			a.Stage = agent.StageToSecurity
		}
	case agent.StageToSecurity:
		if nType == airport.NodeSecurityEntry {
			exit := e.Airport.NearestNodeOfType(nodeID, airport.ZoneAirside, airport.NodeSecurityExit)
			// Only advance stage if teleport succeeds - prevents agent from being
			// in StageToGate while still physically in landside
			if exit >= 0 {
				a.PosNode = exit
				a.Zone = airport.ZoneAirside
				a.Stage = agent.StageToGate
			}
			// If exit < 0, agent stays at security entry, stage unchanged
		}
	case agent.StageToGate:
		if nType == airport.NodeGate {
			// Boarding gate check: can only board within 30 min of departure
			if e.NowSec >= a.DepartAtSec-BoardingWindowSec {
				a.Stage = agent.StageDone
				a.Boarded = true
				a.Done = true
			}
			// else: agent waits at gate, can do other actions nearby
		}
	}

	if a.Stage != prevStage {
		return 1.0
	}
	return 0
}

// NextStageTarget returns the target node for the agent's current stage.
func (e *Env) NextStageTarget(a *agent.Agent) int {
	switch a.Stage {
	case agent.StageToEntrance:
		return a.EntranceNode
	case agent.StageToCheckin:
		return a.CheckinNode
	case agent.StageToSecurity:
		return a.SecEntry
	case agent.StageToGate:
		return a.GateNode
	default:
		return a.PosNode
	}
}

// ChooseTargetForAction returns the target node for an action.
func (e *Env) ChooseTargetForAction(a *agent.Agent, act agent.Action) int {
	var target int

	switch act {
	case agent.ActProgress:
		target = e.NextStageTarget(a)
	case agent.ActPee:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeWC)
	case agent.ActPoo:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeWC)
	case agent.ActFood:
		// Use weighted selection (preference + distance)
		candidates := e.TopFoodCandidates(a, 3)
		if len(candidates) > 0 {
			target = candidates[0] // Best weighted candidate
		} else {
			target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeFood)
		}
	case agent.ActDrink:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeDrink)
	case agent.ActBench:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeBench)
	case agent.ActSocial:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeSocialSpot)
	case agent.ActCalm:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeCalmSpot)
	case agent.ActSmoke:
		target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeSmokingArea)
	default:
		target = a.PosNode
	}

	// GUARD: Post-security agents must stay in airside - cannot go back to landside
	if a.Stage >= agent.StageToGate && target >= 0 && target < len(e.Airport.Nodes) {
		if e.Airport.Nodes[target].Zone == airport.ZoneLandside {
			return a.PosNode // Stay in place rather than go back
		}
	}

	return target
}

// HasNearbyAgents checks if there are other agents near the given agent.
func (e *Env) HasNearbyAgents(a *agent.Agent, radius float32) bool {
	for i := range e.Agents {
		other := &e.Agents[i]
		if other.ID == a.ID || other.Done {
			continue
		}
		d := e.Airport.Distance(a.PosNode, other.PosNode)
		if d <= radius {
			return true
		}
	}
	return false
}

// IsBoardingOpen returns true if the boarding window is open for the agent.
func (e *Env) IsBoardingOpen(a *agent.Agent) bool {
	return e.NowSec >= a.DepartAtSec-BoardingWindowSec
}

// AllDone returns true if all agents are done.
func (e *Env) AllDone() bool {
	for i := range e.Agents {
		if !e.Agents[i].Done {
			return false
		}
	}
	return true
}

// CanAbandonQueue returns true if the agent can abandon their current queue.
// Security queues cannot be abandoned.
// Cannot abandon once service has started (at front of queue).
func (e *Env) CanAbandonQueue(a *agent.Agent) bool {
	if !a.IsInQueue() {
		return false
	}
	node := e.Airport.Nodes[a.InQueueNode]
	// Security queue cannot be abandoned
	if node.Type == airport.NodeSecurityEntry {
		return false
	}
	// Cannot abandon once at front (being served)
	if q := e.Queues.Get(a.InQueueNode); q != nil {
		if q.IsAtFront(a.ID) {
			return false
		}
	}
	return true
}

// AbandonQueue removes the agent from their current queue and returns the penalty.
func (e *Env) AbandonQueue(a *agent.Agent, rewCfg config.RewardCfg) float32 {
	if !a.IsInQueue() {
		return 0
	}

	// Track queue abandonment
	e.Stats.QueueAbandons++

	nodeID := a.InQueueNode
	node := e.Airport.Nodes[nodeID]

	// Remove from queue
	if q := e.Queues.Get(nodeID); q != nil {
		q.Leave(a.ID)
	}

	// Clear task and queue state
	a.Task = agent.Task{}
	a.InQueueNode = -1
	a.QueueTickCounter = 0

	// Return appropriate penalty based on node type
	switch node.Type {
	case airport.NodeCheckin:
		return rewCfg.QueueAbandonCheckin
	case airport.NodeGate:
		return rewCfg.QueueAbandonGate
	default:
		return rewCfg.QueueAbandonPOI
	}
}

// QueueWaitedSec returns how long the agent has been waiting in their current queue.
func (e *Env) QueueWaitedSec(a *agent.Agent) float32 {
	if !a.IsInQueue() {
		return 0
	}
	return e.NowSec - a.Task.StartedAtSec
}

// QueuePosition returns the agent's position in their current queue (0 = front).
// Returns -1 if not in a queue.
func (e *Env) QueuePosition(a *agent.Agent) int {
	if !a.IsInQueue() {
		return -1
	}
	if q := e.Queues.Get(a.InQueueNode); q != nil {
		return q.Position(a.ID)
	}
	return -1
}

// foodCandidate represents a food node with its weighted score.
type foodCandidate struct {
	nodeID int
	score  float32
}

// TopFoodCandidates returns the top N food nodes by weighted score (preference + distance).
// Higher preference and closer distance result in higher scores.
func (e *Env) TopFoodCandidates(a *agent.Agent, maxCandidates int) []int {
	foods := e.Airport.GetNodesByTypeZone(a.Zone, airport.NodeFood)
	if len(foods) == 0 {
		return nil
	}

	candidates := make([]foodCandidate, 0, len(foods))
	for _, id := range foods {
		cuisine := e.Airport.Nodes[id].Cuisine
		if cuisine < 0 || int(cuisine) >= len(a.Profile.FoodPrefs) {
			continue // Skip invalid cuisine
		}

		pref := a.Profile.FoodPrefs[cuisine]
		dist := e.Airport.Distance(a.PosNode, id)
		if math.IsInf(float64(dist), 1) {
			continue // Unreachable
		}
		normDist := clamp01(dist / e.MaxDist)

		// Score: 40% preference, 60% proximity (1 - normDist)
		score := pref*0.4 + (1-normDist)*0.6
		candidates = append(candidates, foodCandidate{nodeID: id, score: score})
	}

	if len(candidates) == 0 {
		return nil
	}

	// Sort descending by score
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	// Return top N
	n := len(candidates)
	if n > maxCandidates {
		n = maxCandidates
	}
	result := make([]int, n)
	for i := 0; i < n; i++ {
		result[i] = candidates[i].nodeID
	}
	return result
}
