// Package agent provides agent types, needs, profiles, and stages.
package agent

import (
	"github.com/danielealbano/airport-simulator/pkg/airport"
)

// Stage represents the agent's progress through the airport.
type Stage int

const (
	StageToEntrance Stage = iota // Walk from drop to entrance
	StageToCheckin               // Walk to check-in
	StageToSecurity              // Walk to security
	StageToGate                  // Walk to gate (final active stage)
	StageDone                    // Boarded or missed
)

// String returns the string representation of a Stage.
func (s Stage) String() string {
	switch s {
	case StageToEntrance:
		return "to_entrance"
	case StageToCheckin:
		return "to_checkin"
	case StageToSecurity:
		return "to_security"
	case StageToGate:
		return "to_gate"
	case StageDone:
		return "done"
	default:
		return "unknown"
	}
}

// Needs represents the agent's physiological and psychological needs.
type Needs struct {
	Hunger float32
	Thirst float32
	Pee    float32 // Urge to pee
	Poo    float32 // Urge to poo
	Tired  float32
	Social float32
	Panic  float32
	Smoke  float32 // Urge to smoke (only grows for smokers)

	// Urgency (0-1): accident triggers at 1.0
	PeeUrgency   float32
	PooUrgency   float32
	TiredUrgency float32

	// Velocity (change per tick, for temporal awareness in observations)
	HungerVel float32
	ThirstVel float32
	PeeVel    float32
	PooVel    float32
	TiredVel  float32
	SocialVel float32
	PanicVel  float32
}

// NeedsCount is the number of needs tracked.
const NeedsCount = 8

// ToSlice converts needs to a float slice.
func (n *Needs) ToSlice() []float32 {
	return []float32{n.Hunger, n.Thirst, n.Pee, n.Poo, n.Tired, n.Social, n.Panic, n.Smoke}
}

// Gender represents the agent's gender.
type Gender int

const (
	GenderMale Gender = iota
	GenderFemale
	GenderOther
)

// String returns the string representation of Gender.
func (g Gender) String() string {
	switch g {
	case GenderMale:
		return "male"
	case GenderFemale:
		return "female"
	case GenderOther:
		return "other"
	default:
		return "unknown"
	}
}

// AgeCategory represents age group for modifier calculations.
type AgeCategory int

const (
	AgeCategoryChild      AgeCategory = iota // 0-12
	AgeCategoryYoungAdult                    // 13-25
	AgeCategoryAdult                         // 26-45
	AgeCategoryMiddleAge                     // 46-60
	AgeCategorySenior                        // 61+
)

// String returns the string representation of AgeCategory.
func (ac AgeCategory) String() string {
	switch ac {
	case AgeCategoryChild:
		return "child"
	case AgeCategoryYoungAdult:
		return "young_adult"
	case AgeCategoryAdult:
		return "adult"
	case AgeCategoryMiddleAge:
		return "middle_age"
	case AgeCategorySenior:
		return "senior"
	default:
		return "unknown"
	}
}

// WorkType represents the agent's travel purpose.
type WorkType int

const (
	WorkBusiness WorkType = iota
	WorkLeisure
	WorkFamily
)

// String returns the string representation of WorkType.
func (w WorkType) String() string {
	switch w {
	case WorkBusiness:
		return "business"
	case WorkLeisure:
		return "leisure"
	case WorkFamily:
		return "family"
	default:
		return "unknown"
	}
}

// Profile represents agent personality and preferences.
type Profile struct {
	// Personality traits (0-1)
	Introvert   float32 // Higher = prefers alone time, lower social need growth
	StressProne float32 // Higher = faster panic growth
	Patience    float32 // Higher = tolerates longer queues

	// Smoker level: 0=non, 0.3=light, 0.6=medium, 1.0=heavy
	SmokerLevel float32

	// Travel context
	WorkType WorkType

	// Control traits (0-1, higher = better control)
	BladderControl float32
	BowelControl   float32
	FatigueControl float32

	// Thermal preferences
	ThermalSensitivity float32 // 0-1: how affected by temperature deviation from comfort
	ComfortTemp        float32 // Preferred temperature in °C (typically 18-24)
}

// WalkState represents the agent's current walking state.
type WalkState struct {
	Active     bool
	Path       []int   // Full path including intermediate waypoints (when walk-path enabled)
	PathIdx    int     // Current index in path (walking from Path[idx] to Path[idx+1])
	FromNode   int     // Current segment start (for direct mode or current segment in path mode)
	ToNode     int     // Current segment end (final destination in direct mode, next node in path mode)
	Progress   float32 // 0-1, how far along current segment
	TotalDist  float32 // Total distance of entire walk
	SegmentLen float32 // Length of current segment (for path mode)
	ElapsedSec float32

	// Pending task to start on arrival (deferred queue joining)
	PendingAction Action
	PendingTarget int
}

// Task represents an ongoing action.
type Task struct {
	Active       bool
	Action       Action
	TargetNode   int
	RemainSec    float32
	StartedAtSec float32
	QueueWaitSec float32 // Estimated queue wait time when task started
	ScoreAtStart float32 // Score when task started (for timeline)
	NeedsAtStart Needs   // Needs when task started (for timeline)
}

// TimelineEntry records a completed action with its duration and needs snapshot.
type TimelineEntry struct {
	Action       Action
	StartSec     float32
	DurationSec  float32
	QueueWaitSec float32 // How much of the duration was waiting in queue
	TargetNode   int
	NeedsBefore  Needs   // Needs state when action started
	NeedsAfter   Needs   // Needs state after the action completed
	ScoreBefore  float32 // Agent score when action started
	ScoreAfter   float32 // Agent score after the action completed
	StageAfter   Stage   // Agent stage after the action completed
	IsIncident   bool    // true = system-forced incident, false = agent choice
}

// DebugEntry is a timestamped debug message for per-agent logging.
type DebugEntry struct {
	Sec float32
	Msg string
}

// IncompleteReason describes why an action didn't complete.
type IncompleteReason string

const (
	ReasonAbandoned IncompleteReason = "abandoned"  // Agent chose to leave queue
	ReasonQueueFull IncompleteReason = "queue_full" // Queue was full on arrival
	ReasonIncident  IncompleteReason = "incident"   // Forced out by incident
)

// IncompleteEvent records an action that was abandoned or failed.
type IncompleteEvent struct {
	Action     Action
	TargetNode int
	AtSec      float32          // When it happened
	WaitedSec  float32          // Time spent before abandoning/failing
	Reason     IncompleteReason
	NeedsAt    Needs            // Needs snapshot when event occurred
	ScoreAfter float32          // Agent score after the penalty was applied
}

// WalkingEvent records a walking phase to a target.
type WalkingEvent struct {
	Action     Action  // Pending action agent was walking to perform
	TargetNode int     // Destination node
	StartSec   float32 // When walk started
	EndSec     float32 // When walk ended (0 if still walking)
	NeedsAt    Needs   // Needs snapshot when walk started
}

// Agent represents a passenger in the airport.
type Agent struct {
	ID int

	// Demographics
	Gender Gender
	Age    int // years

	// Position
	PosNode int
	Zone    airport.Zone
	Walking WalkState

	// Progress
	Stage Stage

	// Assigned nodes
	EntranceNode int // Entry point into airport
	CheckinNode  int
	SecEntry     int
	GateNode     int // Final destination (handles boarding)

	// Flight info
	FlightID     int
	DepartAtSec  float32
	ArrivesAtSec float32 // When the agent appears at the airport
	Arrived      bool    // Has the agent arrived yet

	// State
	Needs   Needs
	Profile Profile
	Task    Task

	// Outcome
	Done         bool
	Missed       bool
	Boarded      bool
	BoardedAtSec float32 // Sim time when agent successfully boarded
	Score        float32

	// Timeline of completed actions
	Timeline []TimelineEntry

	// Incomplete events (abandoned or failed)
	IncompleteEvents []IncompleteEvent

	// Walking events (for timeline visualization)
	WalkingEvents []WalkingEvent

	// Queue abandonment tracking
	QueueTickCounter int // Ticks since last queue decision point
	InQueueNode      int // Node ID of current queue (-1 if not in queue)

	// Repetition tracking - penalizes spamming the same action type
	ConsecutiveSameAction int    // Count of consecutive same action type
	LastActionType        Action // Base action of last decision (for repetition tracking)

	// Intended destination for continuous waypoint decisions
	// Preserved across decision points to enable path continuation
	IntendedDestination int     // Target node agent is walking toward (-1 if none)
	IntendedAction      Action  // Action to perform when arriving at destination
	IntendedDistance    float32 // Normalized distance to target when decision was made
	IntendedQueueLen    float32 // Normalized queue length seen when decision was made

	// Destination change tracking - penalizes flip-flopping while walking
	LastDestChangeSec     float32 // When destination was last changed (-1 if never)
	ConsecutiveDestChange int     // Count of destination changes without arriving

	// Action history for temporal awareness
	History ActionHistory

	// For DQN training
	LastObs    []float32
	LastAct    Action
	LastLegal  []bool
	PendingR   float32
	PendingT   float32
	HasPending bool

	// Debug log (all entries, sent incrementally to frontend)
	DebugLog           []DebugEntry
	DebugLogSentIdx    int // Index of last entry sent to frontend
}

// IsIdle returns true if the agent is not walking or performing a task.
func (a *Agent) IsIdle() bool {
	return a.Arrived && !a.Walking.Active && !a.Task.Active && !a.Done
}

// IsInQueue returns true if the agent is currently waiting in a queue.
func (a *Agent) IsInQueue() bool {
	return a.InQueueNode >= 0
}

// HasCriticalNeed returns true if any need is >= 95% or panic >= 90%.
// Used to prevent boarding until needs are addressed.
func (a *Agent) HasCriticalNeed() bool {
	return a.Needs.Hunger >= 0.95 ||
		a.Needs.Thirst >= 0.95 ||
		a.Needs.Pee >= 0.95 ||
		a.Needs.Poo >= 0.95 ||
		a.Needs.Tired >= 0.95 ||
		a.Needs.Social >= 0.95 ||
		a.Needs.Panic >= 0.90
}

// LogDebug appends a debug message with current sim time.
func (a *Agent) LogDebug(nowSec float32, msg string) {
	a.DebugLog = append(a.DebugLog, DebugEntry{Sec: nowSec, Msg: msg})
}

// UnsentDebugLogs returns debug log entries that haven't been sent to frontend yet.
func (a *Agent) UnsentDebugLogs() []DebugEntry {
	if a.DebugLogSentIdx >= len(a.DebugLog) {
		return nil
	}
	return a.DebugLog[a.DebugLogSentIdx:]
}

// MarkDebugLogsSent marks all current debug log entries as sent.
func (a *Agent) MarkDebugLogsSent() {
	a.DebugLogSentIdx = len(a.DebugLog)
}

// QueueDecisionInterval is the number of ticks between queue abandonment decisions.
const QueueDecisionInterval = 5

// ActionHistory tracks timing and frequency of actions for temporal awareness.
type ActionHistory struct {
	// Tier 1: Full history (Drink, Pee, Food, Poo, Bench)
	LastDrinkSec float32
	LastPeeSec   float32
	LastFoodSec  float32
	LastPooSec   float32
	LastBenchSec float32

	// Tier 2: Just timeSince (Social, Calm, Smoke)
	LastSocialSec float32
	LastCalmSec   float32
	LastSmokeSec  float32

	// Queue abandonment tracking
	LastAbandonSec float32
	AbandonEvents  []float32 // timestamps of abandons

	// Destination change tracking
	LastDestChangeSec float32
	DestChangeEvents  []float32 // timestamps of destination changes

	// Event log for counting recent actions
	Events []ActionEvent
}

// ActionEvent records a single action occurrence for counting.
type ActionEvent struct {
	Action Action
	AtSec  float32
}

// Normalization windows by action type
const (
	TimeSinceWindowDrink = 600.0  // 10 min - drink affects pee quickly
	TimeSinceWindowLong  = 1800.0 // 30 min - for pee/poo/food/bench/social/calm
	TimeSinceWindowSmoke = 600.0  // 10 min - smokers need frequent breaks
)

// RecordAction records a completed action in the history.
func (h *ActionHistory) RecordAction(act Action, nowSec float32) {
	base := act.BaseAction()
	switch base {
	case ActDrink_0:
		h.LastDrinkSec = nowSec
	case ActPee_0:
		h.LastPeeSec = nowSec
	case ActFood_0:
		h.LastFoodSec = nowSec
	case ActPoo_0:
		h.LastPooSec = nowSec
	case ActBench_0:
		h.LastBenchSec = nowSec
	case ActSocial_0:
		h.LastSocialSec = nowSec
	case ActCalm_0:
		h.LastCalmSec = nowSec
	case ActSmoke_0:
		h.LastSmokeSec = nowSec
	}
	h.Events = append(h.Events, ActionEvent{Action: base, AtSec: nowSec})
	h.pruneOldEvents(nowSec - TimeSinceWindowLong) // Keep 30 min of history
}

// pruneOldEvents removes events older than cutoff.
func (h *ActionHistory) pruneOldEvents(cutoff float32) {
	kept := h.Events[:0]
	for _, e := range h.Events {
		if e.AtSec >= cutoff {
			kept = append(kept, e)
		}
	}
	h.Events = kept
}

// CountRecent counts actions of the given type within windowSec seconds.
func (h *ActionHistory) CountRecent(act Action, nowSec, windowSec float32) int {
	count := 0
	for _, e := range h.Events {
		if e.Action == act && nowSec-e.AtSec <= windowSec {
			count++
		}
	}
	return count
}

// TimeSinceNorm returns normalized time since last action (0=just did, 1=long ago).
func TimeSinceNorm(lastSec, nowSec, windowSec float32) float32 {
	if lastSec < 0 {
		return 1.0 // Never done
	}
	elapsed := nowSec - lastSec
	if elapsed >= windowSec {
		return 1.0
	}
	return elapsed / windowSec
}

// RecordAbandon records a queue abandonment in the history.
func (h *ActionHistory) RecordAbandon(nowSec float32) {
	h.LastAbandonSec = nowSec
	h.AbandonEvents = append(h.AbandonEvents, nowSec)
	// Prune old abandon events (older than 10 min)
	h.pruneOldAbandons(nowSec - TimeSinceWindowDrink)
}

// pruneOldAbandons removes abandon events older than cutoff.
func (h *ActionHistory) pruneOldAbandons(cutoff float32) {
	kept := h.AbandonEvents[:0]
	for _, t := range h.AbandonEvents {
		if t >= cutoff {
			kept = append(kept, t)
		}
	}
	h.AbandonEvents = kept
}

// CountAbandons counts queue abandons within windowSec seconds.
func (h *ActionHistory) CountAbandons(nowSec, windowSec float32) int {
	count := 0
	for _, t := range h.AbandonEvents {
		if nowSec-t <= windowSec {
			count++
		}
	}
	return count
}

// RecordDestChange records a destination change in the history.
func (h *ActionHistory) RecordDestChange(nowSec float32) {
	h.LastDestChangeSec = nowSec
	h.DestChangeEvents = append(h.DestChangeEvents, nowSec)
	// Prune old events (older than 5 min window)
	h.pruneOldDestChanges(nowSec - 300.0)
}

// pruneOldDestChanges removes destination change events older than cutoff.
func (h *ActionHistory) pruneOldDestChanges(cutoff float32) {
	kept := h.DestChangeEvents[:0]
	for _, t := range h.DestChangeEvents {
		if t >= cutoff {
			kept = append(kept, t)
		}
	}
	h.DestChangeEvents = kept
}

// CountDestChanges counts destination changes within windowSec seconds.
func (h *ActionHistory) CountDestChanges(nowSec, windowSec float32) int {
	count := 0
	for _, t := range h.DestChangeEvents {
		if nowSec-t <= windowSec {
			count++
		}
	}
	return count
}
