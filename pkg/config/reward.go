// Package config provides configuration structs for the simulation.
package config

import "errors"

// RewardCfg holds reward configuration for training.
type RewardCfg struct {
	TimePenaltyPerSec float32

	// Need penalty weights (continuous penalty = weight * need^power per second)
	NeedPenaltyHunger float32
	NeedPenaltyThirst float32
	NeedPenaltyPee    float32
	NeedPenaltyPoo    float32
	NeedPenaltyTired  float32
	NeedPenaltySocial float32
	NeedPenaltyPanic  float32

	// Power exponent for continuous need penalties (1.0 = linear, 2.0 = quadratic)
	// Default 1.5 provides superlinear scaling (higher needs hurt more)
	NeedPenaltyPower float32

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

	// TALK delta-based reward coefficients
	// Reward = TalkPanicCoeff * panic_delta + TalkSocialCoeff * social_delta
	TalkSocialCoeff       float32 // Coefficient for Social need delta
	TalkPanicCoeff        float32 // Coefficient for Panic need delta (higher = calming valued more)
	TalkWastefulThreshold float32 // Min combined delta to avoid wasteful penalty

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

	// Repetition penalty (discourages spamming same action type)
	RepetitionPenalty   float32 // Penalty for repeating same action type excessively
	RepetitionThreshold int     // Number of repetitions before penalty applies (default: 5)

	// Destination change penalty (discourages flip-flopping while walking)
	DestChangePenalty     float32 // Base penalty for changing destination mid-walk
	DestChangeThreshold   int     // Number of changes allowed before penalty (default 3)
	DestChangeWindowSec   float32 // Time window for counting recent changes
	DestChangeScaleFactor float32 // Multiplier for consecutive changes (>= 1.0)
}

// DefaultRewardCfg returns sensible default reward configuration.
func DefaultRewardCfg() RewardCfg {
	return RewardCfg{
		TimePenaltyPerSec: 0.0005, // Reduced: ~1.8 penalty per hour

		// Need penalties (continuous: penalty = weight * need^power per second)
		NeedPenaltyHunger: 0.010, // Low - being hungry isn't terrible
		NeedPenaltyThirst: 0.020, // Medium - being thirsty is uncomfortable
		NeedPenaltyPee:    0.030, // High - can hold it but very uncomfortable
		NeedPenaltyPoo:    0.045, // Highest - most urgent physical need
		NeedPenaltyTired:  0.005, // Very low - being tired is normal
		NeedPenaltySocial: 0.003, // Minimal - social needs aren't urgent
		NeedPenaltyPanic:  0.010, // Reduced from 0.025 - prevent panic from dominating training

		// Power exponent: 1.5 = superlinear (high needs hurt more than proportionally)
		NeedPenaltyPower: 1.5,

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
		SatisfactionWastefulPenalty: -2.0, // Mild penalty for wasteful actions

		// TALK delta-based reward: panic weighted higher (calming is primary benefit)
		TalkSocialCoeff:       4.0,  // Social delta coefficient
		TalkPanicCoeff:        8.0,  // Panic delta coefficient (higher weight)
		TalkWastefulThreshold: 0.05, // Min combined delta to get reward

		StartingScoreBase:     4.0,
		StartingScoreExponent: 1.0,

		EarlyGatePenalty: 0.01, // Per-second penalty for waiting at gate before boarding opens

		IncidentPeePenalty:      -100.0, // Severe penalty for pee accident
		IncidentPooPenalty:      -100.0, // Severe penalty for poo accident
		IncidentCollapsePenalty: -100.0, // Severe penalty for exhaustion collapse

		RepetitionPenalty:   -1.0, // Penalty for repeating same action type excessively
		RepetitionThreshold: 5,    // 5 repetitions before penalty applies

		DestChangePenalty:     -1.0, // Penalty per change above threshold
		DestChangeThreshold:   1,   // Allow 1 change before penalty
		DestChangeWindowSec:   180.0, // 3 minute window
		DestChangeScaleFactor: 1.2,   // Gentle escalation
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

	// Need penalty power should be in [1, 2]
	if c.NeedPenaltyPower < 1 || c.NeedPenaltyPower > 2 {
		return errors.New("NeedPenaltyPower must be in [1, 2]")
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

	// Repetition penalty should be negative or zero
	if c.RepetitionPenalty > 0 {
		return errors.New("RepetitionPenalty must be non-positive")
	}

	// Repetition threshold should be positive
	if c.RepetitionThreshold <= 0 {
		return errors.New("RepetitionThreshold must be positive")
	}

	// TALK delta coefficients should be non-negative
	if c.TalkSocialCoeff < 0 {
		return errors.New("TalkSocialCoeff must be non-negative")
	}
	if c.TalkPanicCoeff < 0 {
		return errors.New("TalkPanicCoeff must be non-negative")
	}
	if c.TalkWastefulThreshold < 0 || c.TalkWastefulThreshold > 1 {
		return errors.New("TalkWastefulThreshold must be in [0, 1]")
	}

	// Destination change penalty validation
	if c.DestChangePenalty > 0 {
		return errors.New("DestChangePenalty must be non-positive")
	}
	if c.DestChangeThreshold < 0 {
		return errors.New("DestChangeThreshold must be non-negative")
	}
	if c.DestChangeWindowSec <= 0 {
		return errors.New("DestChangeWindowSec must be positive")
	}
	if c.DestChangeScaleFactor < 1 {
		return errors.New("DestChangeScaleFactor must be >= 1")
	}

	return nil
}
