package env

import (
	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

// RewardTick computes the per-tick reward for an agent.
func (e *Env) RewardTick(a *agent.Agent, cfg config.RewardCfg, dt float32, phase agent.CurriculumPhase) float32 {
	if a.Done && a.Missed {
		return cfg.MissFlightPenalty
	}

	r := float32(0)
	r -= cfg.TimePenaltyPerSec * dt

	// Only apply needs shaping in full phase
	if phase == agent.PhaseFull {
		r -= cfg.NeedPenaltyHunger * a.Needs.Hunger * dt
		r -= cfg.NeedPenaltyThirst * a.Needs.Thirst * dt
		r -= cfg.NeedPenaltyPee * a.Needs.Pee * dt
		r -= cfg.NeedPenaltyPoo * a.Needs.Poo * dt
		r -= cfg.NeedPenaltyTired * a.Needs.Tired * dt
		r -= cfg.NeedPenaltySocial * a.Needs.Social * dt
		r -= cfg.NeedPenaltyPanic * a.Needs.Panic * dt
	}

	return r
}

// StageBonus returns the reward bonus for completing a stage.
func StageBonus(newStage agent.Stage, phase agent.CurriculumPhase, cfg config.RewardCfg) float32 {
	switch newStage {
	case agent.StageToSecurity:
		return cfg.StageBonusCheckin
	case agent.StageToGate:
		if phase >= agent.PhaseSecurity {
			return cfg.StageBonusSecurity
		}
	case agent.StageToPlane:
		if phase >= agent.PhaseGate {
			return cfg.StageBonusGate
		}
	case agent.StageDone:
		if phase >= agent.PhaseGate {
			return cfg.StageBonusPlane
		}
	}
	return 0
}

