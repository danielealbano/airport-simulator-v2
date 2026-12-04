package training

import (
	"math/rand"

	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/nn"
	"github.com/danielealbano/airport-simulator/pkg/server"
)

// Trainer encapsulates DQN training state and logic.
type Trainer struct {
	// Neural networks
	QNet   *nn.QNet
	Target *nn.QNet
	Replay *nn.Replay
	Rng    *rand.Rand

	// Configs
	TrainCfg   TrainerCfg
	RewardCfg  config.RewardCfg
	NeedsCfg   config.NeedsCfg
	AirportCfg airport.GenerateCfg

	// State
	GlobalDecisions   int
	GlobalTrainSteps  int
	LastTrainDecision int
	StartEpisode      int

	// Visualization (optional)
	VizServer *server.Server
	Paused    *int32
	SpeedMult *float64

	// Internal
	outDir    string
	seed      int64
	tickAccum float64 // accumulator for fractional ticks per frame

	// ForwardBatchFn allows injection for testing (nil = use QNet.ForwardBatch)
	ForwardBatchFn func(batch [][]float32) [][]float32
}

// TrainerCfg holds training-specific configuration.
type TrainerCfg struct {
	Episodes       int
	MaxSimSec      float64
	DtSec          float64
	NumAgents      int
	DepartAfterSec    float64
	WalkPath          bool
	WaypointDecisions bool // When true, stop at each waypoint for model query; false = walk to destination

	// DQN
	Warmup           int
	BatchSize        int
	TrainEvery       int
	TargetEvery      int
	Gamma            float64
	EpsStart         float64
	EpsEnd           float64
	EpsDecayEpisodes int
	EpsOffset        int // Episode offset for epsilon decay (-1 = use StartEpisode, 0+ = fresh decay start)
	LearningRate     float64
	HuberDelta       float32 // Pseudo-Huber loss delta (default 1.0)
	UseGPU           bool    // Use WebGPU backend for training

	// Eval mode
	EvalOnly     bool    // Run only eval episodes (no training, no replay)
	EvalEvery    int     // Run eval every N episodes (0 = disabled)
	EvalEpisodes int     // Number of eval episodes per cycle
	EvalMinEps   float64 // Minimum epsilon in eval mode (default 0 for fully greedy)

	// Checkpoints
	SaveEvery int
	OutDir    string

	// Queue behavior
	EnableQueues        bool    // When true, queues have capacity limits; when false, agents can always queue
	EnableQueueWait     bool    // When true, agents wait in queues; when false, agents served immediately
	AllowFullQueues     bool    // When true (and queues+waits enabled), agents can join full queues
	DisableQueueAbandon bool    // When true, agents never abandon queues once joined
	ServiceTimeMult     float64 // Multiplier for service times (1.0 = normal)
}

// EpisodeResult holds the outcome of a single episode.
type EpisodeResult struct {
	Episode    int
	Return     float32
	Decisions  int
	ReplaySize int
	Epsilon    float32
	AvgLoss    float32
	TrainSteps int
	Duration   float64 // Episode duration in seconds
	QValueMin  float32
	QValueMax  float32
	QValueAvg  float32
	IsEval     bool
}

// QValueStats tracks running Q-value statistics for an episode.
type QValueStats struct {
	Min, Max, Sum float32
	Count         int
}

// Update adds Q-values from a forward pass to the running statistics.
// Only legal actions are included in the statistics.
func (s *QValueStats) Update(qvals []float32, legal []bool) {
	for i, q := range qvals {
		if i >= len(legal) || !legal[i] {
			continue
		}
		if s.Count == 0 || q < s.Min {
			s.Min = q
		}
		if s.Count == 0 || q > s.Max {
			s.Max = q
		}
		s.Sum += q
		s.Count++
	}
}

// Avg returns the average Q-value.
func (s *QValueStats) Avg() float32 {
	if s.Count == 0 {
		return 0
	}
	return s.Sum / float32(s.Count)
}

// decisionKind distinguishes queue-abandon from idle decisions.
type decisionKind uint8

const (
	decisionKindQueue decisionKind = iota
	decisionKindIdle
)

// batchDecision tracks a pending decision for iterative batching.
type batchDecision struct {
	agentIdx int          // Index in simEnv.Agents (for ordering)
	kind     decisionKind // Queue abandon or idle decision
	legal    []bool       // Legal actions at obs computation time
	obs      []float32    // Observation vector
	qvals    []float32    // Q-values from ForwardBatch (filled in batch phase)
	act      int          // Selected action (filled after epsilon-greedy)
}

