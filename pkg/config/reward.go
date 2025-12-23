// Package config provides configuration structs for the simulation.
package config

import "errors"

// RewardCfg holds reward configuration for training.
type RewardCfg struct {
	TimePenaltyPerSec float32

	// Need penalty rates (applied only when need exceeds threshold)
	NeedPenaltyHunger float32
	NeedPenaltyThirst float32
	NeedPenaltyPee    float32
	NeedPenaltyPoo    float32
	NeedPenaltyTired  float32
	NeedPenaltySocial float32
	NeedPenaltyPanic  float32

	// Thresholds: penalties only apply when need exceeds these values
	NeedThresholdHunger float32
	NeedThresholdThirst float32
	NeedThresholdPee    float32
	NeedThresholdPoo    float32
	NeedThresholdTired  float32
	NeedThresholdSocial float32
	NeedThresholdPanic  float32

	// Critical threshold: extra penalty when needs get dangerously high
	CriticalThreshold   float32
	CriticalPenaltyBase float32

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
	// Bonus = SatisfactionBonusPerUnit * urgency^2 (higher need = bigger reward)
	SatisfactionBonusPerUnit float32
	// Penalty for satisfying needs when they're very low (wasteful action)
	SatisfactionWastefulPenalty float32

	// Starting score compensation for longer wait times
	// Formula: StartingScoreBase * pow(waitHours, StartingScoreExponent)
	StartingScoreBase     float32
	StartingScoreExponent float32

	// Penalty per second for loitering at gate before boarding opens
	EarlyGatePenalty float32

	// Incident penalties (one-time penalties for accidents)
	IncidentPeePenalty      float32 // Penalty for pee accident
	IncidentPooPenalty      float32 // Penalty for poo accident
	IncidentCollapsePenalty float32 // Penalty for exhaustion collapse

	// Action change penalty (discourages erratic behavior)
	ActionChangePenalty float32 // Penalty for changing action/destination mid-journey

	// Continuation bonus (rewards commitment to a plan)
	ContinuationBonus float32 // Bonus for each decision that maintains the same destination

	// Repetition penalty (discourages spamming same action type)
	RepetitionPenalty   float32 // Penalty for repeating same action type excessively
	RepetitionThreshold int     // Number of repetitions before penalty applies (default: 5)
}

// DefaultRewardCfg returns sensible default reward configuration.
func DefaultRewardCfg() RewardCfg {
	return RewardCfg{
		TimePenaltyPerSec: 0.0005, // Reduced: ~1.8 penalty per hour

		// Need penalties (reduced, only apply above threshold)
		NeedPenaltyHunger: 0.008, // Low - being hungry isn't terrible
		NeedPenaltyThirst: 0.010, // Low - being thirsty is tolerable
		NeedPenaltyPee:    0.015, // Medium - can hold it but uncomfortable
		NeedPenaltyPoo:    0.020, // Medium - more urgent than pee
		NeedPenaltyTired:  0.005, // Very low - being tired is normal
		NeedPenaltySocial: 0.003, // Minimal - social needs aren't urgent
		NeedPenaltyPanic:  0.010, // Reduced from 0.025 - prevent panic from dominating training

		// Thresholds: no penalty below these values
		NeedThresholdHunger: 0.50, // Penalty only when moderately hungry
		NeedThresholdThirst: 0.50, // Penalty only when moderately thirsty
		NeedThresholdPee:    0.60, // Penalty only when really need to go
		NeedThresholdPoo:    0.60, // Penalty only when really need to go
		NeedThresholdTired:  0.70, // Penalty only when very tired
		NeedThresholdSocial: 0.80, // Penalty only when very lonely
		NeedThresholdPanic:  0.30, // Panic starts hurting earlier

		// Critical: extra penalty when needs are dangerously high (>85%)
		CriticalThreshold:   0.85,
		CriticalPenaltyBase: 0.25, // Reduced from 0.5 - prevent catastrophic penalties

		StageBonusEntrance: 10.0,   // Entering airport
		StageBonusCheckin:  50.0,   // Completed check-in
		StageBonusSecurity: 75.0,   // Passed security (hardest stage)
		StageBonusGate:     100.0,  // Final boarding - biggest reward
		MissFlightPenalty:  -200.0, // Massive penalty for missing flight

		QueueAbandonPOI:     -2.0, // Significant penalty for POI queues
		QueueAbandonCheckin: -5.0, // Major penalty for checkin
		QueueAbandonGate:    -8.0, // Severe penalty for gate

		// Final state penalty: -5.0 per need above 70% when boarding
		FinalNeedPenaltyPerUnit: -5.0,
		FinalNeedThreshold:      0.7,

		// Satisfaction bonus: reward for satisfying needs (scales with need level)
		SatisfactionBonusPerUnit:    8.0,
		SatisfactionWastefulPenalty: -8.0, // Increased from -2.0 to discourage wasteful actions

		StartingScoreBase:     4.0,
		StartingScoreExponent: 1.0,

		EarlyGatePenalty: 0.01, // Per-second penalty for waiting at gate before boarding opens

		IncidentPeePenalty:      -100.0, // Severe penalty for pee accident
		IncidentPooPenalty:      -100.0, // Severe penalty for poo accident
		IncidentCollapsePenalty: -100.0, // Severe penalty for exhaustion collapse

		ActionChangePenalty: -2.0, // Significant penalty for changing action/destination

		ContinuationBonus: 0.1, // Small reward for maintaining same destination

		RepetitionPenalty:   -1.0, // Penalty for repeating same action type excessively
		RepetitionThreshold: 5,    // 5 repetitions before penalty applies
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

	// Need thresholds should be in [0, 1]
	if c.NeedThresholdHunger < 0 || c.NeedThresholdHunger > 1 {
		return errors.New("NeedThresholdHunger must be in [0, 1]")
	}
	if c.NeedThresholdThirst < 0 || c.NeedThresholdThirst > 1 {
		return errors.New("NeedThresholdThirst must be in [0, 1]")
	}
	if c.NeedThresholdPee < 0 || c.NeedThresholdPee > 1 {
		return errors.New("NeedThresholdPee must be in [0, 1]")
	}
	if c.NeedThresholdPoo < 0 || c.NeedThresholdPoo > 1 {
		return errors.New("NeedThresholdPoo must be in [0, 1]")
	}
	if c.NeedThresholdTired < 0 || c.NeedThresholdTired > 1 {
		return errors.New("NeedThresholdTired must be in [0, 1]")
	}
	if c.NeedThresholdSocial < 0 || c.NeedThresholdSocial > 1 {
		return errors.New("NeedThresholdSocial must be in [0, 1]")
	}
	if c.NeedThresholdPanic < 0 || c.NeedThresholdPanic > 1 {
		return errors.New("NeedThresholdPanic must be in [0, 1]")
	}

	// Critical threshold should be in (0, 1]
	if c.CriticalThreshold <= 0 || c.CriticalThreshold > 1 {
		return errors.New("CriticalThreshold must be in (0, 1]")
	}
	if c.CriticalPenaltyBase < 0 {
		return errors.New("CriticalPenaltyBase must be non-negative")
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

	// Early gate penalty should be non-negative
	if c.EarlyGatePenalty < 0 {
		return errors.New("EarlyGatePenalty must be non-negative")
	}

	// Incident penalties should be negative or zero
	if c.IncidentPeePenalty > 0 {
		return errors.New("IncidentPeePenalty must be non-positive")
	}
	if c.IncidentPooPenalty > 0 {
		return errors.New("IncidentPooPenalty must be non-positive")
	}
	if c.IncidentCollapsePenalty > 0 {
		return errors.New("IncidentCollapsePenalty must be non-positive")
	}

	// Action change penalty should be negative or zero
	if c.ActionChangePenalty > 0 {
		return errors.New("ActionChangePenalty must be non-positive")
	}

	// Continuation bonus should be non-negative
	if c.ContinuationBonus < 0 {
		return errors.New("ContinuationBonus must be non-negative")
	}

	// Repetition penalty should be negative or zero
	if c.RepetitionPenalty > 0 {
		return errors.New("RepetitionPenalty must be non-positive")
	}

	// Repetition threshold should be positive
	if c.RepetitionThreshold <= 0 {
		return errors.New("RepetitionThreshold must be positive")
	}

	return nil
}
