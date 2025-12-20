package config

import "errors"

// TrainingCfg holds DQN training configuration.
type TrainingCfg struct {
	// Episodes and simulation
	Episodes       int
	MaxSimSec      float64
	DtSec          float64
	NumAgents      int
	DepartAfterSec float64

	// DQN parameters
	ReplayCap        int
	Warmup           int
	BatchSize        int
	TrainEvery       int
	TargetEvery      int
	Gamma            float64
	EpsStart         float64
	EpsEnd           float64
	EpsDecayEpisodes int
	LearningRate     float64
	GradientClip     float64

	// Model I/O
	LoadPath  string
	SaveEvery int
	OutDir    string
}

// DefaultTrainingCfg returns sensible default training configuration.
func DefaultTrainingCfg() TrainingCfg {
	return TrainingCfg{
		Episodes:       200,
		MaxSimSec:      60 * 60,
		DtSec:          5.0,
		NumAgents:      64,
		DepartAfterSec: 45 * 60,

		ReplayCap:        20000,
		Warmup:           1000,
		BatchSize:        64,
		TrainEvery:       10,
		TargetEvery:      200,
		Gamma:            0.995,
		EpsStart:         0.7,
		EpsEnd:           0.05,
		EpsDecayEpisodes: 150,
		LearningRate:     0.0008,
		GradientClip:     1.0,

		SaveEvery: 25,
		OutDir:    "./runs/airport_rl",
	}
}

// BaseStepSec is the base time step for discount calculation.
const BaseStepSec = 5.0

// Validate checks that all TrainingCfg values are sensible.
func (c TrainingCfg) Validate() error {
	if c.Episodes <= 0 {
		return errors.New("Episodes must be positive")
	}
	if c.MaxSimSec <= 0 {
		return errors.New("MaxSimSec must be positive")
	}
	if c.DtSec <= 0 {
		return errors.New("DtSec must be positive")
	}
	if c.NumAgents <= 0 {
		return errors.New("NumAgents must be positive")
	}

	// DQN parameters
	if c.ReplayCap <= 0 {
		return errors.New("ReplayCap must be positive")
	}
	if c.BatchSize <= 0 {
		return errors.New("BatchSize must be positive")
	}
	if c.TrainEvery <= 0 {
		return errors.New("TrainEvery must be positive")
	}
	if c.TargetEvery <= 0 {
		return errors.New("TargetEvery must be positive")
	}

	// Gamma must be in [0, 1]
	if c.Gamma < 0 || c.Gamma > 1 {
		return errors.New("Gamma must be in range [0, 1]")
	}

	// Epsilon values must be in [0, 1] and EpsStart >= EpsEnd
	if c.EpsStart < 0 || c.EpsStart > 1 {
		return errors.New("EpsStart must be in range [0, 1]")
	}
	if c.EpsEnd < 0 || c.EpsEnd > 1 {
		return errors.New("EpsEnd must be in range [0, 1]")
	}
	if c.EpsStart < c.EpsEnd {
		return errors.New("EpsStart must be >= EpsEnd")
	}

	if c.LearningRate <= 0 {
		return errors.New("LearningRate must be positive")
	}

	return nil
}
