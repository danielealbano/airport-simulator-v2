// Package config provides configuration structs for the simulation.
package config

import "errors"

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

	StageBonusEntrance float32 // Entering airport from drop zone
	StageBonusCheckin  float32
	StageBonusSecurity float32
	StageBonusGate     float32 // Final boarding (replaces plane)
	MissFlightPenalty  float32

	// Queue abandonment penalties (negative values)
	QueueAbandonPOI     float32 // Small penalty for POI queues (food, drink, WC, etc.)
	QueueAbandonCheckin float32 // Major penalty for checkin queue
	QueueAbandonGate    float32 // Major penalty for gate queue

	// Final state penalty for boarding with high needs
	// Penalty = FinalNeedPenaltyPerUnit * (needValue - FinalNeedThreshold) for each need above threshold
	FinalNeedPenaltyPerUnit float32
	FinalNeedThreshold      float32

	// Satisfaction bonus for completing need-satisfying actions
	// Bonus = SatisfactionBonusPerUnit * needValueBefore (higher need = bigger reward for satisfying)
	SatisfactionBonusPerUnit float32

	// Starting score compensation for longer wait times
	// Formula: StartingScoreBase * pow(waitHours, StartingScoreExponent)
	StartingScoreBase     float32
	StartingScoreExponent float32
}

// DefaultRewardCfg returns sensible default reward configuration.
func DefaultRewardCfg() RewardCfg {
	return RewardCfg{
		TimePenaltyPerSec: 0.001,

		// Need penalties ~5-10x higher to compete with stage bonuses
		NeedPenaltyHunger: 0.025,
		NeedPenaltyThirst: 0.030,
		NeedPenaltyPee:    0.035,
		NeedPenaltyPoo:    0.040,
		NeedPenaltyTired:  0.015,
		NeedPenaltySocial: 0.008,
		NeedPenaltyPanic:  0.040,

		StageBonusEntrance: 2.0,
		StageBonusCheckin:  5.0,
		StageBonusSecurity: 5.0,
		StageBonusGate:     12.0, // Final stage, higher reward
		MissFlightPenalty:  -10.0,

		QueueAbandonPOI:     -0.1, // Small penalty for POI queues
		QueueAbandonCheckin: -1.0, // Major penalty for checkin
		QueueAbandonGate:    -1.5, // Major penalty for gate

		// Final state penalty: -2.0 per need above 50% when boarding
		FinalNeedPenaltyPerUnit: -2.0,
		FinalNeedThreshold:      0.5,

		// Satisfaction bonus: reward for satisfying needs (scales with need level)
		SatisfactionBonusPerUnit: 3.0,

		StartingScoreBase:     4.0,
		StartingScoreExponent: 1.0,
	}
}

// Validate checks that all RewardCfg values are sensible.
func (c RewardCfg) Validate() error {
	if c.TimePenaltyPerSec < 0 {
		return errors.New("TimePenaltyPerSec must be non-negative")
	}

	// Need penalties should be non-negative
	if c.NeedPenaltyHunger < 0 {
		return errors.New("NeedPenaltyHunger must be non-negative")
	}
	if c.NeedPenaltyThirst < 0 {
		return errors.New("NeedPenaltyThirst must be non-negative")
	}
	if c.NeedPenaltyPee < 0 {
		return errors.New("NeedPenaltyPee must be non-negative")
	}
	if c.NeedPenaltyPoo < 0 {
		return errors.New("NeedPenaltyPoo must be non-negative")
	}
	if c.NeedPenaltyTired < 0 {
		return errors.New("NeedPenaltyTired must be non-negative")
	}
	if c.NeedPenaltySocial < 0 {
		return errors.New("NeedPenaltySocial must be non-negative")
	}
	if c.NeedPenaltyPanic < 0 {
		return errors.New("NeedPenaltyPanic must be non-negative")
	}

	// Stage bonuses should be positive
	if c.StageBonusEntrance <= 0 {
		return errors.New("StageBonusEntrance must be positive")
	}
	if c.StageBonusCheckin <= 0 {
		return errors.New("StageBonusCheckin must be positive")
	}
	if c.StageBonusSecurity <= 0 {
		return errors.New("StageBonusSecurity must be positive")
	}
	if c.StageBonusGate <= 0 {
		return errors.New("StageBonusGate must be positive")
	}

	// Miss flight penalty should be negative
	if c.MissFlightPenalty >= 0 {
		return errors.New("MissFlightPenalty must be negative")
	}

	// Queue abandon penalties should be negative or zero
	if c.QueueAbandonPOI > 0 {
		return errors.New("QueueAbandonPOI must be non-positive")
	}
	if c.QueueAbandonCheckin > 0 {
		return errors.New("QueueAbandonCheckin must be non-positive")
	}
	if c.QueueAbandonGate > 0 {
		return errors.New("QueueAbandonGate must be non-positive")
	}

	return nil
}
