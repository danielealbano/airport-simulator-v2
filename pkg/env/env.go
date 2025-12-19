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
// All agents start at time 0, flights depart at departAfterSec.
func NewEnv(ap *airport.Airport, numAgents int, seed int64, departAfterSec float32, weather Weather, walkPath bool, rewCfg config.RewardCfg) *Env {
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
			ArrivesAtSec: 0, // All agents start at time 0
			Arrived:      true,
			Needs:        randomNeeds(r, profile.SmokerLevel),
			Profile:      profile,
			InQueueNode:  -1,
			Score:        startingScore,
		}
	}

	return env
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

		totalPanic := (crowdPanic + urgencyPanic + panicFromNeeds*dt) * panicMod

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
