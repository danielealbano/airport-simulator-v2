package env

import (
	"math"
	"math/rand"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/util"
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
	Airport             *airport.Airport
	Grid                *airport.Grid      // Grid for cell-based movement and thermal
	PathCache           *airport.PathCache // Precomputed paths for fast pathfinding
	Agents              []agent.Agent
	Queues              *QueueManager
	Flights             *FlightSchedule
	Stats               *EpisodeStats
	NowSec              float32
	MaxDist             float32
	WalkPath            bool                  // When true, agents walk through waypoints step-by-step
	WaypointDecisions   bool                  // When true, stop at each waypoint for model query; false = walk to destination
	EnableQueues        bool                  // When true, queues have capacity limits; when false, agents can always queue
	EnableQueueWait     bool                  // When true, agents wait in queues; when false, agents served immediately
	AllowFullQueues     bool                  // When true (and queues+waits enabled), agents can join full queues
	DisableQueueAbandon bool                  // When true, agents never abandon queues once joined
	ServiceTimeMult     float32               // Multiplier for service times (1.0 = normal)
	Phase               agent.CurriculumPhase // Current curriculum phase (affects urgency incidents)
	rand                *rand.Rand
}

// pow32 computes x^y for float32 values.
func pow32(x, y float32) float32 {
	return float32(math.Pow(float64(x), float64(y)))
}

// NewEnv creates a new environment.
// All agents start at time 0, flights depart at departAfterSec.
func NewEnv(ap *airport.Airport, numAgents int, seed int64, departAfterSec float32, walkPath bool, waypointDecisions bool, enableQueues bool, enableQueueWait bool, allowFullQueues bool, disableQueueAbandon bool, serviceTimeMult float32, rewCfg config.RewardCfg) *Env {
	r := rand.New(rand.NewSource(seed))

	env := &Env{
		Airport:             ap,
		Agents:              make([]agent.Agent, numAgents),
		Queues:              NewQueueManager(),
		Stats:               NewEpisodeStats(),
		NowSec:              0,
		MaxDist:             ap.EstimateMaxDist(),
		WalkPath:            walkPath,
		WaypointDecisions:   waypointDecisions,
		EnableQueues:        enableQueues,
		EnableQueueWait:     enableQueueWait,
		AllowFullQueues:     allowFullQueues,
		DisableQueueAbandon: disableQueueAbandon,
		ServiceTimeMult:     serviceTimeMult,
		rand:                r,
	}

	// Build flight schedule from gates - all flights depart at same time
	gates := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)
	env.Flights = NewFlightScheduleFromGates(gates, departAfterSec, r)

	// Get spawn and assignment nodes
	dropNodes := collectDropNodes(ap)
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)

	// All agents start at time 0, get same initial score based on wait time to departure
	waitHours := departAfterSec / 3600.0
	startingScore := rewCfg.StartingScoreBase * pow32(waitHours, rewCfg.StartingScoreExponent)

	for i := 0; i < numAgents; i++ {
		// Spawn at random drop node (bus/car/taxi)
		spawn := dropNodes[r.Intn(len(dropNodes))]
		entrance := entrances[r.Intn(len(entrances))]
		checkin := checkins[r.Intn(len(checkins))]
		sec := secEntries[r.Intn(len(secEntries))]

		// Assign flight (gate is the final destination)
		flightID, gateNode, departAt := env.Flights.AssignFlight(r)

		// Create profile first to get smoker level for needs initialization
		profile := randomProfile(r)

		env.Agents[i] = agent.Agent{
			ID:                  i,
			Gender:              randomGender(r),
			Age:                 randomAge(r),
			PosNode:             spawn,
			Zone:                airport.ZoneOutside,
			Stage:               agent.StageToEntrance,
			EntranceNode:        entrance,
			CheckinNode:         checkin,
			SecEntry:            sec,
			GateNode:            gateNode,
			FlightID:            flightID,
			DepartAtSec:         departAt,
			ArrivesAtSec:        0, // All agents start at time 0
			Arrived:             true,
			Needs:               randomNeeds(r, profile.SmokerLevel),
			Profile:             profile,
			InQueueNode:         -1,
			IntendedDestination: -1, // No destination yet
			IntendedAction:      agent.ActNone,
			LastDestChangeSec:   -1, // Never changed
			Score:               startingScore,
			History: agent.ActionHistory{
				LastDrinkSec:      -agent.TimeSinceWindowLong, // "never" = 30 min ago
				LastPeeSec:        -agent.TimeSinceWindowLong,
				LastFoodSec:       -agent.TimeSinceWindowLong,
				LastPooSec:        -agent.TimeSinceWindowLong,
				LastBenchSec:      -agent.TimeSinceWindowLong,
				LastSocialSec:     -agent.TimeSinceWindowLong,
				LastCalmSec:       -agent.TimeSinceWindowLong,
				LastSmokeSec:      -agent.TimeSinceWindowLong,
				LastAbandonSec:    -agent.TimeSinceWindowDrink, // "never" = 10 min ago
				LastDestChangeSec: -1,                          // Never changed
				Events:            nil,
				AbandonEvents:     nil,
				DestChangeEvents:  nil,
			},
		}
	}

	return env
}

// Tick advances the simulation by dt seconds.
func (e *Env) Tick(dt float32, needsCfg config.NeedsCfg, rewCfg config.RewardCfg) {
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

		e.updateNeeds(a, dt, needsCfg, rewCfg)
		e.updateWalking(a, dt)
		e.updateTask(a, dt)
		e.checkFlightMissed(a)
	}
}

func (e *Env) updateNeeds(a *agent.Agent, dt float32, cfg config.NeedsCfg, rewCfg config.RewardCfg) {
	// Store previous values for velocity computation
	prevHunger := a.Needs.Hunger
	prevThirst := a.Needs.Thirst
	prevPee := a.Needs.Pee
	prevPoo := a.Needs.Poo
	prevTired := a.Needs.Tired
	prevSocial := a.Needs.Social
	prevPanic := a.Needs.Panic

	panicMod := float32(1.0) * (1 + a.Profile.StressProne*0.5)
	tiredMod := float32(1.0)
	socialMod := 1.0 - a.Profile.Introvert*0.3

	blockedNeed := agent.NeedIdxNone
	if a.Task.Active {
		isBeingServed := true
		// Only check queue position if queue waits are enabled
		if e.EnableQueueWait && a.Task.Action.RequiresPOI() && a.Task.TargetNode >= 0 {
			if q := e.Queues.Get(a.Task.TargetNode); q != nil {
				isBeingServed = q.IsAtFront(a.ID)
			}
		}
		if isBeingServed {
			blockedNeed = a.Task.Action.BlocksNeed()
		}
	}

	if blockedNeed != agent.NeedIdxHunger {
		a.Needs.Hunger = util.Clamp01(a.Needs.Hunger + cfg.HungerRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxThirst {
		a.Needs.Thirst = util.Clamp01(a.Needs.Thirst + cfg.ThirstRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxPee {
		peeAgeMod := a.AgeModifierPee()
		a.Needs.Pee = util.Clamp01(a.Needs.Pee + cfg.PeeRatePerSec*dt*peeAgeMod)
	}
	if blockedNeed != agent.NeedIdxPoo {
		a.Needs.Poo = util.Clamp01(a.Needs.Poo + cfg.PooRatePerSec*dt)
	}
	if blockedNeed != agent.NeedIdxTired {
		tiredAgeMod := a.AgeModifierTired()
		a.Needs.Tired = util.Clamp01(a.Needs.Tired + cfg.TiredRatePerSec*dt*tiredMod*tiredAgeMod)
	}
	if blockedNeed != agent.NeedIdxSocial {
		a.Needs.Social = util.Clamp01(a.Needs.Social + cfg.SocialRatePerSec*dt*socialMod)
	}

	if blockedNeed != agent.NeedIdxSmoke && a.Profile.SmokerLevel > 0 {
		a.Needs.Smoke = util.Clamp01(a.Needs.Smoke + cfg.SmokeRatePerSec*dt*a.Profile.SmokerLevel)
	}

	if blockedNeed != agent.NeedIdxPanic {
		// Crowd panic: being in crowded areas is mildly stressful
		// Scale by 100 instead of 10 (10x less sensitive)
		localOcc := float32(e.Queues.Occupancy(a.PosNode))
		crowdPanic := cfg.PanicRatePerSec * dt * util.Clamp01(localOcc/100.0)

		// Urgency panic: close to boarding time increases panic
		// Airside: panic if < 10 min, Landside: panic if < 20 min
		urgencyPanic := float32(0)
		timeToDepart := a.DepartAtSec - e.NowSec
		const (
			airsideUrgencyThreshold  = 10 * 60 // 10 minutes
			landsideUrgencyThreshold = 20 * 60 // 20 minutes
		)
		if a.Zone == airport.ZoneAirside && timeToDepart < airsideUrgencyThreshold {
			// Panic increases as time runs out (0 at threshold, max at 0 time)
			urgency := 1 - (timeToDepart / airsideUrgencyThreshold)
			urgencyPanic = cfg.PanicRatePerSec * dt * urgency * 0.8 // Reduced from 8x
		} else if (a.Zone == airport.ZoneLandside || a.Zone == airport.ZoneOutside) && timeToDepart < landsideUrgencyThreshold {
			urgency := 1 - (timeToDepart / landsideUrgencyThreshold)
			urgencyPanic = cfg.PanicRatePerSec * dt * urgency * 1.2 // Reduced from 12x
		}

		// Thermal discomfort panic: temperature deviation from comfort increases stress
		thermalPanic := float32(0)
		if e.Grid != nil && a.PosNode >= 0 && a.PosNode < len(e.Airport.Nodes) {
			// Use world coordinates for temperature lookup (works for both grid and KNN mode)
			node := e.Airport.Nodes[a.PosNode]
			currentTemp := e.Grid.GetTemperatureAtWorld(node.X, node.Y)
			comfortTemp := a.Profile.ComfortTemp
			if comfortTemp == 0 {
				comfortTemp = 21.0 // Default
			}
			tempDeviation := currentTemp - comfortTemp
			if tempDeviation < 0 {
				tempDeviation = -tempDeviation
			}
			// Thermal discomfort based on deviation and sensitivity
			// Max effect at 10°C deviation
			thermalFactor := util.Clamp01(tempDeviation/10.0) * a.Profile.ThermalSensitivity
			thermalPanic = cfg.PanicRatePerSec * dt * thermalFactor * 0.5
		}

		// NOTE: Need-based panic cascade disabled to reduce training noise.
		// Keeping only crowd, urgency, and thermal panic as useful learning signals.

		totalPanic := (crowdPanic + urgencyPanic + thermalPanic) * panicMod

		// Panic reduction: if all other needs are below threshold, panic can reduce
		allNeedsLow := a.Needs.Hunger < cfg.PanicReductionThreshold &&
			a.Needs.Thirst < cfg.PanicReductionThreshold &&
			a.Needs.Pee < cfg.PanicReductionThreshold &&
			a.Needs.Poo < cfg.PanicReductionThreshold &&
			a.Needs.Tired < cfg.PanicReductionThreshold &&
			a.Needs.Social < cfg.PanicReductionThreshold

		if allNeedsLow && totalPanic < cfg.PanicReductionRatePerSec*dt {
			// Net reduction when calm
			panicChange := totalPanic - cfg.PanicReductionRatePerSec*dt
			a.Needs.Panic = util.Clamp01(a.Needs.Panic + panicChange)
		} else {
			a.Needs.Panic = util.Clamp01(a.Needs.Panic + totalPanic)
		}
	}

	// Compute velocities (delta / dt) for temporal awareness in observations
	if dt > 0 {
		a.Needs.HungerVel = (a.Needs.Hunger - prevHunger) / dt
		a.Needs.ThirstVel = (a.Needs.Thirst - prevThirst) / dt
		a.Needs.PeeVel = (a.Needs.Pee - prevPee) / dt
		a.Needs.PooVel = (a.Needs.Poo - prevPoo) / dt
		a.Needs.TiredVel = (a.Needs.Tired - prevTired) / dt
		a.Needs.SocialVel = (a.Needs.Social - prevSocial) / dt
		a.Needs.PanicVel = (a.Needs.Panic - prevPanic) / dt
	}

	// Update urgency for needs above threshold (only in full phase)
	// In curriculum phases, we don't want urgency incidents to confuse the agent
	if e.Phase == agent.PhaseFull {
		e.updateUrgency(a, dt, cfg, rewCfg)
	}
}

// IncidentType represents the type of involuntary incident.
type IncidentType int

const (
	IncidentPee IncidentType = iota
	IncidentPoo
	IncidentCollapse
)

// updateUrgency checks if needs have reached 100% and triggers incidents.
// Simplified: incidents trigger immediately at 100% need for better credit assignment.
// The urgency timer has been removed to make the causal connection clearer to the agent.
func (e *Env) updateUrgency(a *agent.Agent, _ float32, cfg config.NeedsCfg, rewCfg config.RewardCfg) {
	// Pee: trigger at 100%
	if a.Needs.Pee >= 1.0 {
		e.triggerIncident(a, IncidentPee, cfg, rewCfg)
	}

	// Poo: trigger at 100%
	if a.Needs.Poo >= 1.0 {
		e.triggerIncident(a, IncidentPoo, cfg, rewCfg)
	}

	// Tired: trigger at 100%
	if a.Needs.Tired >= 1.0 {
		e.triggerIncident(a, IncidentCollapse, cfg, rewCfg)
	}
}

// triggerIncident handles an involuntary incident (pee/poo accident or collapse).
// Forces queue abandonment and task cancellation so the model can decide next action.
// Applies a severe penalty to the agent's score.
func (e *Env) triggerIncident(a *agent.Agent, incidentType IncidentType, cfg config.NeedsCfg, rewCfg config.RewardCfg) {
	var panicIncrease float32
	var penalty float32
	var needSatisfied float32 = 0.9 // Incidents satisfy most of the need

	switch incidentType {
	case IncidentPee:
		a.Needs.Pee = util.Clamp01(a.Needs.Pee - needSatisfied)
		a.Needs.PeeUrgency = 0
		panicIncrease = cfg.PeeIncidentPanic
		penalty = rewCfg.IncidentPeePenalty
	case IncidentPoo:
		a.Needs.Poo = util.Clamp01(a.Needs.Poo - needSatisfied)
		a.Needs.PooUrgency = 0
		panicIncrease = cfg.PooIncidentPanic
		penalty = rewCfg.IncidentPooPenalty
	case IncidentCollapse:
		a.Needs.Tired = util.Clamp01(a.Needs.Tired - needSatisfied*0.5) // Less effective rest
		a.Needs.TiredUrgency = 0
		panicIncrease = cfg.TiredIncidentPanic
		penalty = rewCfg.IncidentCollapsePenalty
	}

	a.Needs.Panic = util.Clamp01(a.Needs.Panic + panicIncrease)
	a.Score += penalty // Apply incident penalty

	// Force leave queue if in one (even security queues)
	if a.IsInQueue() {
		waitedSec := e.NowSec - a.Task.StartedAtSec
		// Record incomplete event for the interrupted task
		a.IncompleteEvents = append(a.IncompleteEvents, agent.IncompleteEvent{
			Action:     a.Task.Action,
			TargetNode: a.Task.TargetNode,
			AtSec:      e.NowSec,
			WaitedSec:  waitedSec,
			Reason:     agent.ReasonIncident,
			NeedsAt:    a.Needs,
			ScoreAfter: a.Score,
		})
		// Leave the queue
		if q := e.Queues.Get(a.InQueueNode); q != nil {
			q.Leave(a.ID)
		}
		a.InQueueNode = -1
		a.QueueTickCounter = 0
	}

	// Cancel current task (if any)
	if a.Task.Active {
		a.Task = agent.Task{}
	}

	// Cancel walking (if any)
	if a.Walking.Active {
		a.Walking = agent.WalkState{}
	}

	// Record in timeline with IsIncident=true
	a.Timeline = append(a.Timeline, agent.TimelineEntry{
		Action:      incidentTypeToAction(incidentType),
		StartSec:    e.NowSec,
		DurationSec: 0, // Instantaneous
		TargetNode:  a.PosNode,
		NeedsAfter:  a.Needs,
		ScoreAfter:  a.Score,
		StageAfter:  a.Stage,
		IsIncident:  true,
	})

	a.LogDebug(e.NowSec, "⚠ INCIDENT: "+incidentTypeToAction(incidentType).String())
}

// incidentTypeToAction maps incident types to pseudo-actions for timeline recording.
func incidentTypeToAction(incidentType IncidentType) agent.Action {
	switch incidentType {
	case IncidentPee:
		return agent.ActIncidentPee
	case IncidentPoo:
		return agent.ActIncidentPoo
	case IncidentCollapse:
		return agent.ActIncidentCollapse
	default:
		return agent.ActIncidentPee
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

// MarkAgentDebugLogsSent marks all agent debug logs as sent (for incremental updates).
func (e *Env) MarkAgentDebugLogsSent() {
	for i := range e.Agents {
		e.Agents[i].MarkDebugLogsSent()
	}
}
