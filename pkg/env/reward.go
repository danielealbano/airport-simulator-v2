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
// Note: Miss penalties are now applied at episode end by finalizeEpisode(),
// not here. The old per-tick miss penalty check has been removed.
func (e *Env) RewardTick(a *agent.Agent, cfg config.RewardCfg, dt float32, phase agent.CurriculumPhase) float32 {
	r := float32(0)
	r -= cfg.TimePenaltyPerSec * dt

	// Penalty for loitering at gate before boarding opens
	if a.Stage == agent.StageToGate && a.PosNode == a.GateNode && !e.IsBoardingOpen(a) {
		r -= cfg.EarlyGatePenalty * dt
	}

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

// SatisfactionBonus calculates reward/penalty for satisfying a need.
// - Below 20%: penalty (wasteful action)
// - 20%-40%: no bonus/penalty (neutral)
// - Above 40%: scaled bonus (quadratic, higher need = bigger reward)
func SatisfactionBonus(act agent.Action, needBefore float32, cfg config.RewardCfg) float32 {
	if !act.IsNeedSatisfying() {
		return 0
	}

	const (
		wastefulThreshold = 0.20
		rewardThreshold   = 0.40
	)

	// Penalty for satisfying when need is very low (wasteful)
	if needBefore < wastefulThreshold {
		return cfg.SatisfactionWastefulPenalty
	}

	// No reward in the neutral zone
	if needBefore < rewardThreshold {
		return 0
	}

	// Above 40%: quadratic bonus scaling with urgency
	urgency := (needBefore - rewardThreshold) / (1.0 - rewardThreshold)
	return cfg.SatisfactionBonusPerUnit * urgency * urgency
}

// SideEffectPenalty returns penalty for actions that increase already-high needs.
// Drink bumps pee (+25%), eat bumps poo (+15%) - penalize if target need is elevated.
// This provides immediate feedback to prevent the drink->pee incident loop.
func SideEffectPenalty(act agent.Action, needs agent.Needs) float32 {
	const threshold = 0.40
	switch act.BaseAction() {
	case agent.ActDrink_0:
		if needs.Pee > threshold {
			return -8.0 * needs.Pee // -3.2 to -8.0
		}
	case agent.ActFood_0:
		if needs.Poo > threshold {
			return -5.0 * needs.Poo // -2.0 to -5.0
		}
	}
	return 0
}
