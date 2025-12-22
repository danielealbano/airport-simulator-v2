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
}

// TrainerCfg holds training-specific configuration.
type TrainerCfg struct {
	Episodes       int
	MaxSimSec      float64
	DtSec          float64
	NumAgents      int
	DepartAfterSec float64
	WalkPath       bool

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

	// Checkpoints
	SaveEvery int
	OutDir    string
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
}

