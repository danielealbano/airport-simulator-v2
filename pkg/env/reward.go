package env

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

// thresholdPenalty returns penalty only when need exceeds threshold.
// Uses linear scaling above threshold: (needValue - threshold) * rate.
func thresholdPenalty(needValue, threshold, rate float32) float32 {
	if needValue <= threshold {
		return 0
	}
	excess := needValue - threshold
	return rate * excess
}

// criticalPenalty returns extra quadratic penalty when need is dangerously high.
func criticalPenalty(needValue, threshold, penalty float32) float32 {
	if needValue < threshold {
		return 0
	}
	excess := (needValue - threshold) / (1 - threshold)
	return penalty * excess * excess
}

// RewardTick computes the per-tick reward for an agent.
func (e *Env) RewardTick(a *agent.Agent, cfg config.RewardCfg, dt float32, phase agent.CurriculumPhase) float32 {
	if a.Done && a.Missed {
		return cfg.MissFlightPenalty
	}

	r := float32(0)
	r -= cfg.TimePenaltyPerSec * dt

	// Only apply needs shaping in full phase
	if phase == agent.PhaseFull {
		// Threshold-based penalties: only penalize when need exceeds threshold
		r -= thresholdPenalty(a.Needs.Hunger, cfg.NeedThresholdHunger, cfg.NeedPenaltyHunger) * dt
		r -= thresholdPenalty(a.Needs.Thirst, cfg.NeedThresholdThirst, cfg.NeedPenaltyThirst) * dt
		r -= thresholdPenalty(a.Needs.Pee, cfg.NeedThresholdPee, cfg.NeedPenaltyPee) * dt
		r -= thresholdPenalty(a.Needs.Poo, cfg.NeedThresholdPoo, cfg.NeedPenaltyPoo) * dt
		r -= thresholdPenalty(a.Needs.Tired, cfg.NeedThresholdTired, cfg.NeedPenaltyTired) * dt
		r -= thresholdPenalty(a.Needs.Social, cfg.NeedThresholdSocial, cfg.NeedPenaltySocial) * dt
		r -= thresholdPenalty(a.Needs.Panic, cfg.NeedThresholdPanic, cfg.NeedPenaltyPanic) * dt

		// Critical penalties: extra punishment for dangerously high needs (>85%)
		r -= criticalPenalty(a.Needs.Hunger, cfg.CriticalThreshold, cfg.CriticalPenaltyBase) * dt
		r -= criticalPenalty(a.Needs.Thirst, cfg.CriticalThreshold, cfg.CriticalPenaltyBase) * dt
		r -= criticalPenalty(a.Needs.Pee, cfg.CriticalThreshold, cfg.CriticalPenaltyBase*1.5) * dt
		r -= criticalPenalty(a.Needs.Poo, cfg.CriticalThreshold, cfg.CriticalPenaltyBase*2.0) * dt
		r -= criticalPenalty(a.Needs.Tired, cfg.CriticalThreshold, cfg.CriticalPenaltyBase*0.5) * dt
		r -= criticalPenalty(a.Needs.Panic, cfg.CriticalThreshold, cfg.CriticalPenaltyBase*2.0) * dt
	}

	return r
}

// StageBonus returns the reward bonus for completing a stage.
func StageBonus(newStage agent.Stage, phase agent.CurriculumPhase, cfg config.RewardCfg) float32 {
	switch newStage {
	case agent.StageToCheckin:
		// Completed entrance stage
		return cfg.StageBonusEntrance
	case agent.StageToSecurity:
		return cfg.StageBonusCheckin
	case agent.StageToGate:
		if phase >= agent.PhaseSecurity {
			return cfg.StageBonusSecurity
		}
	case agent.StageDone:
		// Completed gate/boarding
		if phase >= agent.PhaseGate {
			return cfg.StageBonusGate
		}
	}
	return 0
}

// FinalStatePenalty calculates penalty for boarding with high needs.
// Returns negative value (penalty) for each need above threshold.
func FinalStatePenalty(a *agent.Agent, cfg config.RewardCfg) float32 {
	penalty := float32(0)
	threshold := cfg.FinalNeedThreshold
	perUnit := cfg.FinalNeedPenaltyPerUnit

	if a.Needs.Hunger > threshold {
		penalty += perUnit * (a.Needs.Hunger - threshold)
	}
	if a.Needs.Thirst > threshold {
		penalty += perUnit * (a.Needs.Thirst - threshold)
	}
	if a.Needs.Pee > threshold {
		penalty += perUnit * (a.Needs.Pee - threshold)
	}
	if a.Needs.Poo > threshold {
		penalty += perUnit * (a.Needs.Poo - threshold)
	}
	if a.Needs.Tired > threshold {
		penalty += perUnit * (a.Needs.Tired - threshold)
	}
	if a.Needs.Social > threshold {
		penalty += perUnit * (a.Needs.Social - threshold)
	}
	if a.Needs.Panic > threshold {
		penalty += perUnit * (a.Needs.Panic - threshold)
	}

	return penalty
}

// SatisfactionBonus calculates positive reward for satisfying a need.
// Takes needBefore (the need level before the action) and returns bonus.
// Higher needs = bigger reward for satisfying them.
func SatisfactionBonus(act agent.Action, needBefore float32, cfg config.RewardCfg) float32 {
	if !act.IsNeedSatisfying() {
		return 0
	}
	// Bonus scales with how high the need was (more reward for urgent satisfaction)
	return cfg.SatisfactionBonusPerUnit * needBefore
}
