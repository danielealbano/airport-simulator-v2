package env

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

// Critical threshold and penalty constants for needs.
const (
	criticalThreshold   = float32(0.85)
	criticalPenaltyBase = float32(0.5)
)

// progressivePenalty applies quadratic scaling to make high needs more punishing.
// At 100%: 2x, at 50%: 0.75x multiplier.
func progressivePenalty(needValue float32) float32 {
	return needValue * (1 + needValue)
}

// criticalPenalty returns extra penalty when need exceeds threshold.
func criticalPenalty(needValue, threshold, penalty float32) float32 {
	if needValue >= threshold {
		excess := (needValue - threshold) / (1 - threshold)
		return penalty * excess * excess
	}
	return 0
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
		// Progressive penalties - high needs hurt more (quadratic scaling)
		r -= cfg.NeedPenaltyHunger * progressivePenalty(a.Needs.Hunger) * dt
		r -= cfg.NeedPenaltyThirst * progressivePenalty(a.Needs.Thirst) * dt
		r -= cfg.NeedPenaltyPee * progressivePenalty(a.Needs.Pee) * dt
		r -= cfg.NeedPenaltyPoo * progressivePenalty(a.Needs.Poo) * dt
		r -= cfg.NeedPenaltyTired * progressivePenalty(a.Needs.Tired) * dt
		r -= cfg.NeedPenaltySocial * progressivePenalty(a.Needs.Social) * dt
		r -= cfg.NeedPenaltyPanic * progressivePenalty(a.Needs.Panic) * dt

		// Critical threshold penalties (instant punishment for letting needs get too high)
		r -= criticalPenalty(a.Needs.Hunger, criticalThreshold, criticalPenaltyBase) * dt
		r -= criticalPenalty(a.Needs.Thirst, criticalThreshold, criticalPenaltyBase) * dt
		r -= criticalPenalty(a.Needs.Pee, criticalThreshold, criticalPenaltyBase*1.5) * dt // Pee is urgent
		r -= criticalPenalty(a.Needs.Poo, criticalThreshold, criticalPenaltyBase*2.0) * dt // Poo is more urgent
		r -= criticalPenalty(a.Needs.Tired, criticalThreshold, criticalPenaltyBase*0.5) * dt
		r -= criticalPenalty(a.Needs.Panic, criticalThreshold, criticalPenaltyBase*2.0) * dt // Panic is bad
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
