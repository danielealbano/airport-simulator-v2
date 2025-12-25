package env

import (
	"math"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

// continuousPenalty computes continuous penalty: weight * need^power.
// This provides gradient signal at all need levels, with superlinear scaling.
func continuousPenalty(need, weight, power float32) float32 {
	return weight * float32(math.Pow(float64(need), float64(power)))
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
		// Continuous need penalties: penalty = weight * need^power per second
		// Provides gradient signal at all levels, higher needs hurt more
		power := cfg.NeedPenaltyPower
		r -= continuousPenalty(a.Needs.Hunger, cfg.NeedPenaltyHunger, power) * dt
		r -= continuousPenalty(a.Needs.Thirst, cfg.NeedPenaltyThirst, power) * dt
		r -= continuousPenalty(a.Needs.Pee, cfg.NeedPenaltyPee, power) * dt
		r -= continuousPenalty(a.Needs.Poo, cfg.NeedPenaltyPoo, power) * dt
		r -= continuousPenalty(a.Needs.Tired, cfg.NeedPenaltyTired, power) * dt
		r -= continuousPenalty(a.Needs.Social, cfg.NeedPenaltySocial, power) * dt
		r -= continuousPenalty(a.Needs.Panic, cfg.NeedPenaltyPanic, power) * dt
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
// - Below 20%: sliding penalty (-8 at 0%, -2 at ~20%)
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

	// Sliding penalty for satisfying when need is very low (wasteful)
	// -8 at 0%, -2 at ~20%: penalty = -8 + (needBefore / 0.20) * 6
	if needBefore < wastefulThreshold {
		return -8.0 + (needBefore/wastefulThreshold)*6.0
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

// TalkDeltaBonus computes reward for TALK based on actual need improvement.
// Reward = TalkPanicCoeff * panic_delta + TalkSocialCoeff * social_delta
// Returns wasteful penalty if both deltas are tiny (no meaningful improvement).
func TalkDeltaBonus(needsBefore, needsAfter agent.Needs, cfg config.RewardCfg) float32 {
	socialDelta := needsBefore.Social - needsAfter.Social
	panicDelta := needsBefore.Panic - needsAfter.Panic

	// Wasteful if no meaningful improvement
	if socialDelta+panicDelta < cfg.TalkWastefulThreshold {
		return cfg.SatisfactionWastefulPenalty
	}

	return cfg.TalkPanicCoeff*panicDelta + cfg.TalkSocialCoeff*socialDelta
}

// GetNeedValueForAction returns the current need value that the action will satisfy.
func GetNeedValueForAction(a *agent.Agent, act agent.Action) float32 {
	switch act.TargetNeedIndex() {
	case agent.NeedIdxHunger:
		return a.Needs.Hunger
	case agent.NeedIdxThirst:
		return a.Needs.Thirst
	case agent.NeedIdxPee:
		return a.Needs.Pee
	case agent.NeedIdxPoo:
		return a.Needs.Poo
	case agent.NeedIdxTired:
		return a.Needs.Tired
	case agent.NeedIdxSocial:
		return a.Needs.Social
	case agent.NeedIdxPanic:
		return a.Needs.Panic
	case agent.NeedIdxSmoke:
		return a.Needs.Smoke
	default:
		return 0
	}
}
