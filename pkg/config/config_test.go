package config

import "testing"

func TestDefaultNeedsCfg(t *testing.T) {
	cfg := DefaultNeedsCfg()

	// All rates should be positive
	if cfg.HungerRatePerSec <= 0 {
		t.Error("HungerRatePerSec should be positive")
	}
	if cfg.ThirstRatePerSec <= 0 {
		t.Error("ThirstRatePerSec should be positive")
	}
	if cfg.PeeRatePerSec <= 0 {
		t.Error("PeeRatePerSec should be positive")
	}
	if cfg.PooRatePerSec <= 0 {
		t.Error("PooRatePerSec should be positive")
	}
	if cfg.TiredRatePerSec <= 0 {
		t.Error("TiredRatePerSec should be positive")
	}
	if cfg.SocialRatePerSec <= 0 {
		t.Error("SocialRatePerSec should be positive")
	}
	if cfg.PanicRatePerSec <= 0 {
		t.Error("PanicRatePerSec should be positive")
	}
	if cfg.SmokeRatePerSec <= 0 {
		t.Error("SmokeRatePerSec should be positive")
	}

	// All gains should be in (0, 1]
	gains := []struct {
		name string
		val  float32
	}{
		{"EatGain", cfg.EatGain},
		{"DrinkGain", cfg.DrinkGain},
		{"PeeGain", cfg.PeeGain},
		{"PooGain", cfg.PooGain},
		{"RestGain", cfg.RestGain},
		{"SocialGain", cfg.SocialGain},
		{"CalmGain", cfg.CalmGain},
		{"SmokeGain", cfg.SmokeGain},
	}
	for _, g := range gains {
		if g.val <= 0 || g.val > 1 {
			t.Errorf("%s = %.2f, want in (0, 1]", g.name, g.val)
		}
	}

	// Consumption bumps should be in (0, 1]
	bumps := []struct {
		name string
		val  float32
	}{
		{"DrinkToPeeBump", cfg.DrinkToPeeBump},
		{"EatToPooBump", cfg.EatToPooBump},
	}
	for _, b := range bumps {
		if b.val <= 0 || b.val > 1 {
			t.Errorf("%s = %.2f, want in (0, 1]", b.name, b.val)
		}
	}

	// Default should validate
	if err := cfg.Validate(); err != nil {
		t.Errorf("DefaultNeedsCfg() should validate: %v", err)
	}
}

func TestDefaultRewardCfg(t *testing.T) {
	cfg := DefaultRewardCfg()

	// Time penalty should be non-negative
	if cfg.TimePenaltyPerSec < 0 {
		t.Error("TimePenaltyPerSec should be non-negative")
	}

	// Need penalties should be non-negative
	if cfg.NeedPenaltyHunger < 0 {
		t.Error("NeedPenaltyHunger should be non-negative")
	}

	// Stage bonuses should be positive
	if cfg.StageBonusEntrance <= 0 {
		t.Error("StageBonusEntrance should be positive")
	}
	if cfg.StageBonusCheckin <= 0 {
		t.Error("StageBonusCheckin should be positive")
	}
	if cfg.StageBonusSecurity <= 0 {
		t.Error("StageBonusSecurity should be positive")
	}
	if cfg.StageBonusGate <= 0 {
		t.Error("StageBonusGate should be positive")
	}

	// Miss flight penalty should be negative
	if cfg.MissFlightPenalty >= 0 {
		t.Error("MissFlightPenalty should be negative")
	}

	// Default should validate
	if err := cfg.Validate(); err != nil {
		t.Errorf("DefaultRewardCfg() should validate: %v", err)
	}
}

func TestDefaultTrainingCfg(t *testing.T) {
	cfg := DefaultTrainingCfg()

	// Basic parameters should be positive
	if cfg.Episodes <= 0 {
		t.Error("Episodes should be positive")
	}
	if cfg.MaxSimSec <= 0 {
		t.Error("MaxSimSec should be positive")
	}
	if cfg.DtSec <= 0 {
		t.Error("DtSec should be positive")
	}
	if cfg.NumAgents <= 0 {
		t.Error("NumAgents should be positive")
	}
	if cfg.BatchSize <= 0 {
		t.Error("BatchSize should be positive")
	}

	// Gamma should be in (0, 1]
	if cfg.Gamma <= 0 || cfg.Gamma > 1 {
		t.Errorf("Gamma = %.3f, want in (0, 1]", cfg.Gamma)
	}

	// Epsilon should be in [0, 1] and start >= end
	if cfg.EpsStart < 0 || cfg.EpsStart > 1 {
		t.Errorf("EpsStart = %.3f, want in [0, 1]", cfg.EpsStart)
	}
	if cfg.EpsEnd < 0 || cfg.EpsEnd > 1 {
		t.Errorf("EpsEnd = %.3f, want in [0, 1]", cfg.EpsEnd)
	}
	if cfg.EpsStart < cfg.EpsEnd {
		t.Errorf("EpsStart (%.3f) should be >= EpsEnd (%.3f)", cfg.EpsStart, cfg.EpsEnd)
	}

	// Learning rate should be positive
	if cfg.LearningRate <= 0 {
		t.Error("LearningRate should be positive")
	}

	// Default should validate
	if err := cfg.Validate(); err != nil {
		t.Errorf("DefaultTrainingCfg() should validate: %v", err)
	}
}

func TestNeedsCfgValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*NeedsCfg)
		wantErr bool
	}{
		{"valid default", func(c *NeedsCfg) {}, false},
		{"negative hunger rate", func(c *NeedsCfg) { c.HungerRatePerSec = -1 }, true},
		{"negative thirst rate", func(c *NeedsCfg) { c.ThirstRatePerSec = -1 }, true},
		{"negative pee rate", func(c *NeedsCfg) { c.PeeRatePerSec = -1 }, true},
		{"negative poo rate", func(c *NeedsCfg) { c.PooRatePerSec = -1 }, true},
		{"negative tired rate", func(c *NeedsCfg) { c.TiredRatePerSec = -1 }, true},
		{"negative social rate", func(c *NeedsCfg) { c.SocialRatePerSec = -1 }, true},
		{"negative panic rate", func(c *NeedsCfg) { c.PanicRatePerSec = -1 }, true},
		{"negative smoke rate", func(c *NeedsCfg) { c.SmokeRatePerSec = -1 }, true},
		{"eat gain > 1", func(c *NeedsCfg) { c.EatGain = 1.5 }, true},
		{"eat gain < 0", func(c *NeedsCfg) { c.EatGain = -0.1 }, true},
		{"drink gain > 1", func(c *NeedsCfg) { c.DrinkGain = 2.0 }, true},
		{"pee gain < 0", func(c *NeedsCfg) { c.PeeGain = -1 }, true},
		{"drink to pee bump > 1", func(c *NeedsCfg) { c.DrinkToPeeBump = 1.5 }, true},
		{"drink to pee bump < 0", func(c *NeedsCfg) { c.DrinkToPeeBump = -0.1 }, true},
		{"eat to poo bump > 1", func(c *NeedsCfg) { c.EatToPooBump = 2.0 }, true},
		{"eat to poo bump < 0", func(c *NeedsCfg) { c.EatToPooBump = -1 }, true},
		{"zero rate is ok", func(c *NeedsCfg) { c.HungerRatePerSec = 0 }, false},
		{"zero gain is ok", func(c *NeedsCfg) { c.EatGain = 0 }, false},
		{"gain = 1 is ok", func(c *NeedsCfg) { c.EatGain = 1 }, false},
		{"zero bump is ok", func(c *NeedsCfg) { c.DrinkToPeeBump = 0 }, false},
		{"bump = 1 is ok", func(c *NeedsCfg) { c.EatToPooBump = 1 }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultNeedsCfg()
			tt.modify(&cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRewardCfgValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*RewardCfg)
		wantErr bool
	}{
		{"valid default", func(c *RewardCfg) {}, false},
		{"negative time penalty", func(c *RewardCfg) { c.TimePenaltyPerSec = -1 }, true},
		{"negative hunger penalty", func(c *RewardCfg) { c.NeedPenaltyHunger = -1 }, true},
		{"zero stage bonus", func(c *RewardCfg) { c.StageBonusEntrance = 0 }, true},
		{"negative stage bonus", func(c *RewardCfg) { c.StageBonusCheckin = -1 }, true},
		{"positive miss penalty", func(c *RewardCfg) { c.MissFlightPenalty = 1 }, true},
		{"zero miss penalty", func(c *RewardCfg) { c.MissFlightPenalty = 0 }, true},
		{"positive queue abandon", func(c *RewardCfg) { c.QueueAbandonPOI = 1 }, true},
		{"zero queue abandon is ok", func(c *RewardCfg) { c.QueueAbandonPOI = 0 }, false},
		{"negative early gate penalty", func(c *RewardCfg) { c.EarlyGatePenalty = -1 }, true},
		{"zero early gate penalty is ok", func(c *RewardCfg) { c.EarlyGatePenalty = 0 }, false},
		{"positive repetition penalty", func(c *RewardCfg) { c.RepetitionPenalty = 1 }, true},
		{"zero repetition penalty is ok", func(c *RewardCfg) { c.RepetitionPenalty = 0 }, false},
		{"negative repetition penalty is ok", func(c *RewardCfg) { c.RepetitionPenalty = -0.5 }, false},
		{"zero repetition threshold", func(c *RewardCfg) { c.RepetitionThreshold = 0 }, true},
		{"negative repetition threshold", func(c *RewardCfg) { c.RepetitionThreshold = -1 }, true},
		{"positive repetition threshold is ok", func(c *RewardCfg) { c.RepetitionThreshold = 5 }, false},
		// Destination change penalty validation
		{"positive dest change penalty", func(c *RewardCfg) { c.DestChangePenalty = 1 }, true},
		{"zero dest change penalty is ok", func(c *RewardCfg) { c.DestChangePenalty = 0 }, false},
		{"negative dest change penalty is ok", func(c *RewardCfg) { c.DestChangePenalty = -0.5 }, false},
		{"negative dest change threshold", func(c *RewardCfg) { c.DestChangeThreshold = -1 }, true},
		{"zero dest change threshold is ok", func(c *RewardCfg) { c.DestChangeThreshold = 0 }, false},
		{"positive dest change threshold is ok", func(c *RewardCfg) { c.DestChangeThreshold = 3 }, false},
		{"zero dest change window", func(c *RewardCfg) { c.DestChangeWindowSec = 0 }, true},
		{"negative dest change window", func(c *RewardCfg) { c.DestChangeWindowSec = -1 }, true},
		{"positive dest change window is ok", func(c *RewardCfg) { c.DestChangeWindowSec = 180 }, false},
		{"dest change scale < 1", func(c *RewardCfg) { c.DestChangeScaleFactor = 0.5 }, true},
		{"dest change scale = 1 is ok", func(c *RewardCfg) { c.DestChangeScaleFactor = 1 }, false},
		{"dest change scale > 1 is ok", func(c *RewardCfg) { c.DestChangeScaleFactor = 1.5 }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultRewardCfg()
			tt.modify(&cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTrainingCfgValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*TrainingCfg)
		wantErr bool
	}{
		{"valid default", func(c *TrainingCfg) {}, false},
		{"zero episodes", func(c *TrainingCfg) { c.Episodes = 0 }, true},
		{"negative episodes", func(c *TrainingCfg) { c.Episodes = -1 }, true},
		{"zero max sim", func(c *TrainingCfg) { c.MaxSimSec = 0 }, true},
		{"zero dt", func(c *TrainingCfg) { c.DtSec = 0 }, true},
		{"zero agents", func(c *TrainingCfg) { c.NumAgents = 0 }, true},
		{"zero replay cap", func(c *TrainingCfg) { c.ReplayCap = 0 }, true},
		{"zero batch", func(c *TrainingCfg) { c.BatchSize = 0 }, true},
		{"gamma > 1", func(c *TrainingCfg) { c.Gamma = 1.5 }, true},
		{"gamma < 0", func(c *TrainingCfg) { c.Gamma = -0.1 }, true},
		{"eps start > 1", func(c *TrainingCfg) { c.EpsStart = 1.5 }, true},
		{"eps end < 0", func(c *TrainingCfg) { c.EpsEnd = -0.1 }, true},
		{"eps start < end", func(c *TrainingCfg) { c.EpsStart = 0.1; c.EpsEnd = 0.5 }, true},
		{"zero learning rate", func(c *TrainingCfg) { c.LearningRate = 0 }, true},
		{"negative learning rate", func(c *TrainingCfg) { c.LearningRate = -0.01 }, true},
		{"gamma = 0 is ok", func(c *TrainingCfg) { c.Gamma = 0 }, false},
		{"gamma = 1 is ok", func(c *TrainingCfg) { c.Gamma = 1 }, false},
		{"eps = 0 is ok", func(c *TrainingCfg) { c.EpsStart = 0; c.EpsEnd = 0 }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultTrainingCfg()
			tt.modify(&cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

