// Package agent provides agent types, needs, profiles, and stages.
package agent

import (
	"github.com/danielealbano/airport-simulator/pkg/airport"
)

// Stage represents the agent's progress through the airport.
type Stage int

const (
	StageToCheckin Stage = iota
	StageToSecurity
	StageToGate
	StageToPlane
	StageDone
)

// String returns the string representation of a Stage.
func (s Stage) String() string {
	switch s {
	case StageToCheckin:
		return "to_checkin"
	case StageToSecurity:
		return "to_security"
	case StageToGate:
		return "to_gate"
	case StageToPlane:
		return "to_plane"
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
}

// NeedsCount is the number of needs tracked.
const NeedsCount = 8

// ToSlice converts needs to a float slice.
func (n *Needs) ToSlice() []float32 {
	return []float32{n.Hunger, n.Thirst, n.Pee, n.Poo, n.Tired, n.Social, n.Panic, n.Smoke}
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

// CuisineType represents food preferences.
type CuisineType int

const (
	CuisineItalian CuisineType = iota
	CuisineChinese
	CuisineJapanese
	CuisineAmerican
	CuisineMexican
	CuisineCount // Sentinel for count
)

// Profile represents agent personality and preferences.
type Profile struct {
	// Food preferences: 0-1 score for each cuisine
	FoodPrefs [CuisineCount]float32

	// Personality traits (0-1)
	Introvert   float32 // Higher = prefers alone time, lower social need growth
	StressProne float32 // Higher = faster panic growth
	Patience    float32 // Higher = tolerates longer queues

	// Smoker level: 0=non, 0.3=light, 0.6=medium, 1.0=heavy
	SmokerLevel float32

	// Travel context
	WorkType WorkType
}

// WalkState represents the agent's current walking state.
type WalkState struct {
	Active      bool
	FromNode    int
	ToNode      int
	Progress    float32 // 0-1, how far along the path
	TotalDist   float32
	ElapsedSec  float32
}

// Task represents an ongoing action.
type Task struct {
	Active       bool
	Action       Action
	TargetNode   int
	RemainSec    float32
	StartedAtSec float32
}

// Agent represents a passenger in the airport.
type Agent struct {
	ID int

	// Position
	PosNode int
	Zone    airport.Zone
	Walking WalkState

	// Progress
	Stage Stage

	// Assigned nodes
	CheckinNode int
	SecEntry    int
	GateNode    int
	PlaneNode   int

	// Flight info
	FlightID    int
	DepartAtSec float32

	// State
	Needs   Needs
	Profile Profile
	Task    Task

	// Outcome
	Done    bool
	Missed  bool
	Boarded bool
	Score   float32

	// For DQN training
	LastObs    []float32
	LastAct    Action
	LastLegal  []bool
	PendingR   float32
	PendingT   float32
	HasPending bool
}

// IsIdle returns true if the agent is not walking or performing a task.
func (a *Agent) IsIdle() bool {
	return !a.Walking.Active && !a.Task.Active && !a.Done
}

