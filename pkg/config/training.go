package config

// TrainingCfg holds DQN training configuration.
type TrainingCfg struct {
	// Episodes and simulation
	Episodes      int
	MaxSimSec     float64
	DtSec         float64
	NumAgents     int
	DepartAfterSec float64
	Speed         float64

	// DQN parameters
	ReplayCap    int
	Warmup       int
	BatchSize    int
	TrainEvery   int
	TargetEvery  int
	Gamma        float64
	EpsStart     float64
	EpsEnd       float64
	EpsDecayEpisodes int
	LearningRate float64
	GradientClip float64

	// Model I/O
	LoadPath  string
	SaveEvery int
	OutDir    string
}

// DefaultTrainingCfg returns sensible default training configuration.
func DefaultTrainingCfg() TrainingCfg {
	return TrainingCfg{
		Episodes:      200,
		MaxSimSec:     60 * 60,
		DtSec:         5.0,
		NumAgents:     64,
		DepartAfterSec: 45 * 60,
		Speed:         1.6,

		ReplayCap:    20000,
		Warmup:       1000,
		BatchSize:    64,
		TrainEvery:   10,
		TargetEvery:  200,
		Gamma:        0.995,
		EpsStart:     0.7,
		EpsEnd:       0.05,
		EpsDecayEpisodes: 150,
		LearningRate: 0.0008,
		GradientClip: 1.0,

		SaveEvery: 25,
		OutDir:    "./runs/airport_rl",
	}
}

// BaseStepSec is the base time step for discount calculation.
const BaseStepSec = 5.0

