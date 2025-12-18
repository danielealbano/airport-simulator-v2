package env

import (
	"math"
	"math/rand"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

// Env represents the simulation environment.
type Env struct {
	Airport  *airport.Airport
	Agents   []agent.Agent
	Weather  Weather
	Queues   *QueueManager
	Flights  *FlightSchedule
	NowSec   float32
	MaxDist  float32
	rand     *rand.Rand
}

// NewEnv creates a new environment.
func NewEnv(ap *airport.Airport, numAgents int, seed int64, departAfterSec float32, weather Weather) *Env {
	r := rand.New(rand.NewSource(seed))

	env := &Env{
		Airport: ap,
		Agents:  make([]agent.Agent, numAgents),
		Weather: weather,
		Queues:  NewQueueManager(),
		NowSec:  0,
		MaxDist: ap.EstimateMaxDist(),
		rand:    r,
	}

	// Build flight schedule from gates
	gates := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)
	planes := ap.GetNodesByTypeZone(airport.ZoneTarmac, airport.NodePlane)
	gatePairs := make([][2]int, 0)
	for i := 0; i < len(gates) && i < len(planes); i++ {
		gatePairs = append(gatePairs, [2]int{gates[i], planes[i]})
	}
	env.Flights = NewFlightSchedule(gatePairs, departAfterSec, 10*60, r) // 10 min spread

	// Spawn agents
	z0way := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)

	for i := 0; i < numAgents; i++ {
		spawn := z0way[r.Intn(len(z0way))]
		checkin := checkins[r.Intn(len(checkins))]
		sec := secEntries[r.Intn(len(secEntries))]

		// Assign flight
		flightID, gateNode, planeNode, departAt := env.Flights.AssignFlight(r)

		// Create profile first to get smoker level for needs initialization
		profile := randomProfile(r)

		env.Agents[i] = agent.Agent{
			ID:          i,
			PosNode:     spawn,
			Zone:        airport.ZoneLandside,
			Stage:       agent.StageToCheckin,
			CheckinNode: checkin,
			SecEntry:    sec,
			GateNode:    gateNode,
			PlaneNode:   planeNode,
			FlightID:    flightID,
			DepartAtSec: departAt,
			Needs:       randomNeeds(r, profile.SmokerLevel),
			Profile:     profile,
		}
	}

	return env
}

func randomNeeds(r *rand.Rand, smokerLevel float32) agent.Needs {
	smoke := float32(0)
	if smokerLevel > 0 {
		smoke = clamp01(r.Float32() * 0.3 * smokerLevel) // Smokers may start with some urge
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
	// Random food preferences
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
		return 0.0 // Non-smoker
	case roll < 0.85:
		return 0.3 // Light smoker
	case roll < 0.95:
		return 0.6 // Medium smoker
	default:
		return 1.0 // Heavy smoker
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

		e.updateNeeds(a, dt, needsCfg)
		e.updateWalking(a, dt)
		e.updateTask(a, dt)
		e.checkFlightMissed(a)
	}
}

func (e *Env) updateNeeds(a *agent.Agent, dt float32, cfg config.NeedsCfg) {
	// Base rates modified by weather and profile
	panicMod := e.Weather.PanicModifier() * (1 + a.Profile.StressProne*0.5)
	tiredMod := e.Weather.TiredModifier()
	socialMod := 1.0 - a.Profile.Introvert*0.3 // Introverts have slower social need growth

	// Check which need is blocked by current task (if any)
	// Only block if agent is actually being served (at front of queue), not waiting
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

	// Only increase needs that are not being satisfied by current task
	if blockedNeed != agent.NeedIdxHunger {
		a.Needs.Hunger = clamp01(a.Needs.Hunger + cfg.HungerRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxThirst {
		a.Needs.Thirst = clamp01(a.Needs.Thirst + cfg.ThirstRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxPee {
		a.Needs.Pee = clamp01(a.Needs.Pee + cfg.PeeRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxPoo {
		a.Needs.Poo = clamp01(a.Needs.Poo + cfg.PooRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxTired {
		a.Needs.Tired = clamp01(a.Needs.Tired + cfg.TiredRatePerSec*dt*tiredMod)
	}
	if blockedNeed != agent.NeedIdxSocial {
		a.Needs.Social = clamp01(a.Needs.Social + cfg.SocialRatePerSec*dt*socialMod)
	}

	// Smoke: only for smokers, rate scaled by smoker level
	if blockedNeed != agent.NeedIdxSmoke && a.Profile.SmokerLevel > 0 {
		a.Needs.Smoke = clamp01(a.Needs.Smoke + cfg.SmokeRatePerSec*dt*a.Profile.SmokerLevel)
	}

	// Panic: only increase if not at a calm spot
	if blockedNeed != agent.NeedIdxPanic {
		// Panic from crowding + time pressure
		localOcc := float32(e.Queues.Occupancy(a.PosNode))
		crowdPanic := cfg.PanicRatePerSec * dt * clamp01(localOcc/10.0)

		// Time pressure increases panic
		timeLeft := (a.DepartAtSec - e.NowSec) / a.DepartAtSec
		timePanic := cfg.PanicRatePerSec * dt * (1 - clamp01(timeLeft)) * 0.5

		a.Needs.Panic = clamp01(a.Needs.Panic + (crowdPanic+timePanic)*panicMod)
	}
}

func (e *Env) updateWalking(a *agent.Agent, dt float32) {
	if !a.Walking.Active {
		return
	}

	speed := float32(1.6) // m/s base walking speed
	// Slow down when tired
	speed *= 1 - a.Needs.Tired*0.3

	a.Walking.ElapsedSec += dt
	traveled := speed * dt
	a.Walking.Progress += traveled / a.Walking.TotalDist

	if a.Walking.Progress >= 1.0 {
		// Arrived
		a.PosNode = a.Walking.ToNode
		a.Zone = e.Airport.Nodes[a.Walking.ToNode].Zone
		a.Walking = agent.WalkState{}
	}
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

	a.Walking = agent.WalkState{
		Active:    true,
		FromNode:  a.PosNode,
		ToNode:    toNode,
		Progress:  0,
		TotalDist: d,
	}
}

// StartTask begins a task at the current location.
func (e *Env) StartTask(a *agent.Agent, act agent.Action, targetNode int) {
	serviceSec := act.ServiceTimeSec()

	// If using a POI, join queue
	if act.RequiresPOI() && targetNode >= 0 {
		node := e.Airport.Nodes[targetNode]
		q := e.Queues.GetOrCreate(targetNode, node.Capacity)
		q.Join(a.ID, e.NowSec)

		// Add queue wait time estimate
		waitTime := q.WaitTime(a.ID, node.BaseServiceSec)
		serviceSec += waitTime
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

	// Leave queue if in one
	if a.Task.TargetNode >= 0 {
		if q := e.Queues.Get(a.Task.TargetNode); q != nil {
			q.Leave(a.ID)
		}
	}

	// Apply need satisfaction and panic penalties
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
		a.Needs.Tired = clamp01(a.Needs.Tired - needsCfg.RestGain)
	case agent.ActSleepOnGround:
		a.Needs.Tired = clamp01(a.Needs.Tired - needsCfg.RestGain*0.7) // Less effective
		a.Needs.Panic = clamp01(a.Needs.Panic + a.Task.Action.PanicPenalty())
	case agent.ActSocial, agent.ActTalkToPassenger:
		a.Needs.Social = clamp01(a.Needs.Social - needsCfg.SocialGain)
	case agent.ActCalm:
		a.Needs.Panic = clamp01(a.Needs.Panic - needsCfg.CalmGain)
	case agent.ActSmoke:
		a.Needs.Smoke = clamp01(a.Needs.Smoke - needsCfg.SmokeGain)
	}

	// Progress stage based on node type
	if a.Task.TargetNode >= 0 {
		stageBonus = e.checkStageProgress(a, a.Task.TargetNode)
	}

	a.Task = agent.Task{}
	return stageBonus
}

func (e *Env) checkStageProgress(a *agent.Agent, nodeID int) float32 {
	nType := e.Airport.Nodes[nodeID].Type
	prevStage := a.Stage

	switch a.Stage {
	case agent.StageToCheckin:
		if nType == airport.NodeCheckin {
			a.Stage = agent.StageToSecurity
		}
	case agent.StageToSecurity:
		if nType == airport.NodeSecurityEntry {
			// Cross security
			exit := e.Airport.NearestNodeOfType(nodeID, airport.ZoneAirside, airport.NodeSecurityExit)
			if exit >= 0 {
				a.PosNode = exit
				a.Zone = airport.ZoneAirside
			}
			a.Stage = agent.StageToGate
		}
	case agent.StageToGate:
		if nType == airport.NodeGate {
			a.Stage = agent.StageToPlane
		}
	case agent.StageToPlane:
		if nType == airport.NodePlane {
			a.Stage = agent.StageDone
			a.Boarded = true
			a.Done = true
		}
	}

	// Return stage bonus if progressed
	if a.Stage != prevStage {
		return 1.0 // Base bonus, actual value comes from reward config
	}
	return 0
}

// NextStageTarget returns the target node for the agent's current stage.
func (e *Env) NextStageTarget(a *agent.Agent) int {
	switch a.Stage {
	case agent.StageToCheckin:
		return a.CheckinNode
	case agent.StageToSecurity:
		return a.SecEntry
	case agent.StageToGate:
		return a.GateNode
	case agent.StageToPlane:
		return a.PlaneNode
	default:
		return a.PosNode
	}
}

// ChooseTargetForAction returns the target node for an action.
func (e *Env) ChooseTargetForAction(a *agent.Agent, act agent.Action) int {
	switch act {
	case agent.ActProgress:
		return e.NextStageTarget(a)
	case agent.ActPee:
		// Prefer urinal, fall back to WC
		target := e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeUrinal)
		if target < 0 {
			target = e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeWC)
		}
		return target
	case agent.ActPoo:
		return e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeWC)
	case agent.ActFood:
		return e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeFood)
	case agent.ActDrink:
		return e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeDrink)
	case agent.ActBench:
		return e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeBench)
	case agent.ActSocial:
		return e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeSocialSpot)
	case agent.ActCalm:
		return e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeCalmSpot)
	case agent.ActSmoke:
		return e.Airport.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeSmokingArea)
	default:
		return a.PosNode // Ground actions happen at current position
	}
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

// AllDone returns true if all agents are done.
func (e *Env) AllDone() bool {
	for i := range e.Agents {
		if !e.Agents[i].Done {
			return false
		}
	}
	return true
}

