package env

import (
	"math"
	"math/rand"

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
