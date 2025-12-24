package env

import (
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

func TestTalkDeltaBonus_HighDeltas(t *testing.T) {
	cfg := config.DefaultRewardCfg()

	// With proportional reduction (SocialGain=0.5, TalkPanicGain=0.15):
	// social: 0.60 * 0.5 = 0.30 (delta = 0.30)
	// panic: 0.50 * 0.85 = 0.425 (delta = 0.075)
	needsBefore := agent.Needs{Social: 0.60, Panic: 0.50}
	needsAfter := agent.Needs{Social: 0.30, Panic: 0.425}

	// Expected: 8.0 * 0.075 (panic) + 4.0 * 0.30 (social) = 0.6 + 1.2 = 1.8
	bonus := TalkDeltaBonus(needsBefore, needsAfter, cfg)
	if bonus <= 0 {
		t.Errorf("expected positive reward, got %f", bonus)
	}

	// Verify panic is weighted higher per unit
	// Same starting value (0.50), but different gains - panic gets 2x coefficient
	panicOnlyBefore := agent.Needs{Social: 0.10, Panic: 0.50}
	panicOnlyAfter := agent.Needs{Social: 0.10, Panic: 0.35} // delta = 0.15
	panicBonus := TalkDeltaBonus(panicOnlyBefore, panicOnlyAfter, cfg)

	socialOnlyBefore := agent.Needs{Social: 0.50, Panic: 0.10}
	socialOnlyAfter := agent.Needs{Social: 0.35, Panic: 0.10} // delta = 0.15
	socialBonus := TalkDeltaBonus(socialOnlyBefore, socialOnlyAfter, cfg)

	// Same delta (0.15), but panic should give higher reward due to higher coefficient (8.0 vs 4.0)
	if panicBonus <= socialBonus {
		t.Errorf("panic delta should give higher reward than social delta for same amount: panic=%f, social=%f", panicBonus, socialBonus)
	}
}

func TestTalkDeltaBonus_Wasteful(t *testing.T) {
	cfg := config.DefaultRewardCfg()

	// Tiny deltas - both below threshold
	needsBefore := agent.Needs{Social: 0.10, Panic: 0.10}
	needsAfter := agent.Needs{Social: 0.08, Panic: 0.08}

	// Combined delta = 0.04, below threshold of 0.05
	bonus := TalkDeltaBonus(needsBefore, needsAfter, cfg)
	if bonus != cfg.SatisfactionWastefulPenalty {
		t.Errorf("expected wasteful penalty %f, got %f", cfg.SatisfactionWastefulPenalty, bonus)
	}
}

func TestTalkDeltaBonus_JustAboveThreshold(t *testing.T) {
	cfg := config.DefaultRewardCfg()

	// Exactly at threshold should get reward, not penalty
	needsBefore := agent.Needs{Social: 0.10, Panic: 0.10}
	needsAfter := agent.Needs{Social: 0.05, Panic: 0.05}

	// Combined delta = 0.10, above threshold of 0.05
	bonus := TalkDeltaBonus(needsBefore, needsAfter, cfg)
	if bonus < 0 {
		t.Errorf("expected positive reward for delta above threshold, got %f", bonus)
	}
}

func TestTalkDeltaBonus_NoImprovement(t *testing.T) {
	cfg := config.DefaultRewardCfg()

	// No change at all
	needsBefore := agent.Needs{Social: 0.50, Panic: 0.50}
	needsAfter := agent.Needs{Social: 0.50, Panic: 0.50}

	bonus := TalkDeltaBonus(needsBefore, needsAfter, cfg)
	if bonus != cfg.SatisfactionWastefulPenalty {
		t.Errorf("expected wasteful penalty for no improvement, got %f", bonus)
	}
}

func TestTalkDeltaBonus_OnlyPanicReduced(t *testing.T) {
	cfg := config.DefaultRewardCfg()

	// With proportional reduction (TalkPanicGain=0.15):
	// panic: 0.60 * 0.85 = 0.51 (delta = 0.09)
	needsBefore := agent.Needs{Social: 0.20, Panic: 0.60}
	needsAfter := agent.Needs{Social: 0.20, Panic: 0.51}

	// Panic delta = 0.09, Social delta = 0
	// Expected: 8.0 * 0.09 + 4.0 * 0 = 0.72
	bonus := TalkDeltaBonus(needsBefore, needsAfter, cfg)

	expectedBonus := cfg.TalkPanicCoeff * 0.09
	if bonus < expectedBonus-0.01 || bonus > expectedBonus+0.01 {
		t.Errorf("expected bonus ~%f, got %f", expectedBonus, bonus)
	}
}

func TestTalkDeltaBonus_OnlySocialReduced(t *testing.T) {
	cfg := config.DefaultRewardCfg()

	// With proportional reduction (SocialGain=0.5):
	// social: 0.60 * 0.5 = 0.30 (delta = 0.30)
	needsBefore := agent.Needs{Social: 0.60, Panic: 0.20}
	needsAfter := agent.Needs{Social: 0.30, Panic: 0.20}

	// Social delta = 0.30, Panic delta = 0
	// Expected: 8.0 * 0 + 4.0 * 0.30 = 1.2
	bonus := TalkDeltaBonus(needsBefore, needsAfter, cfg)

	expectedBonus := cfg.TalkSocialCoeff * 0.30
	if bonus < expectedBonus-0.01 || bonus > expectedBonus+0.01 {
		t.Errorf("expected bonus ~%f, got %f", expectedBonus, bonus)
	}
}

func TestTalkDeltaBonus_DiminishingReturns(t *testing.T) {
	cfg := config.DefaultRewardCfg()
	needsCfg := config.DefaultNeedsCfg()

	// Simulate consecutive TALKs with proportional reduction
	// Starting panic = 0.50, SocialGain = 0.5, TalkPanicGain = 0.15
	panic := float32(0.50)
	social := float32(0.50)

	var bonuses []float32

	// Simulate 4 consecutive TALKs
	for i := 0; i < 4; i++ {
		before := agent.Needs{Social: social, Panic: panic}

		// Apply proportional reduction
		social = social * (1 - needsCfg.SocialGain)
		panic = panic * (1 - needsCfg.TalkPanicGain)

		after := agent.Needs{Social: social, Panic: panic}
		bonus := TalkDeltaBonus(before, after, cfg)
		bonuses = append(bonuses, bonus)
	}

	// Verify diminishing returns: each successive TALK should give less reward
	for i := 1; i < len(bonuses); i++ {
		if bonuses[i] >= bonuses[i-1] {
			t.Errorf("TALK %d should give less reward than TALK %d: got %f >= %f",
				i+1, i, bonuses[i], bonuses[i-1])
		}
	}

	// First TALK should be significantly more valuable than 4th
	if bonuses[3] > bonuses[0]*0.7 {
		t.Errorf("4th TALK reward should be at least 30%% less than 1st: got %f vs %f",
			bonuses[3], bonuses[0])
	}
}

