// Package config provides configuration structs for the simulation.
package config

// RewardCfg holds reward configuration for training.
type RewardCfg struct {
	TimePenaltyPerSec float32

	NeedPenaltyHunger float32
	NeedPenaltyThirst float32
	NeedPenaltyPee    float32
	NeedPenaltyPoo    float32
	NeedPenaltyTired  float32
	NeedPenaltySocial float32
	NeedPenaltyPanic  float32

	StageBonusCheckin  float32
	StageBonusSecurity float32
	StageBonusGate     float32
	StageBonusPlane    float32
	MissFlightPenalty  float32
}

// DefaultRewardCfg returns sensible default reward configuration.
func DefaultRewardCfg() RewardCfg {
	return RewardCfg{
		TimePenaltyPerSec: 0.001,

		NeedPenaltyHunger: 0.004,
		NeedPenaltyThirst: 0.004,
		NeedPenaltyPee:    0.005,
		NeedPenaltyPoo:    0.006,
		NeedPenaltyTired:  0.002,
		NeedPenaltySocial: 0.001,
		NeedPenaltyPanic:  0.006,

		StageBonusCheckin:  2.0,
		StageBonusSecurity: 2.0,
		StageBonusGate:     2.0,
		StageBonusPlane:    6.0,
		MissFlightPenalty:  -10.0,
	}
}

