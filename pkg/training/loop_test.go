package training

import (
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/nn"
)

func TestNewTrainer(t *testing.T) {
	qnet := nn.NewQNet(42)

	trainerCfg := TrainerCfg{
		Episodes:         10,
		MaxSimSec:        1000,
		DtSec:            1.0,
		NumAgents:        2,
		DepartAfterSec:   1000,
		WalkPath:         true,
		Warmup:           100,
		BatchSize:        32,
		TrainEvery:       4,
		TargetEvery:      100,
		Gamma:            0.99,
		EpsStart:         1.0,
		EpsEnd:           0.1,
		EpsDecayEpisodes: 50,
		LearningRate:     0.001,
		GradientClip:     1.0,
		SaveEvery:        5,
		OutDir:           t.TempDir(),
	}
	airportCfg := airport.GenerateCfg{
		ZOutW:      10,
		ZOutH:      20,
		Z0W:        30,
		Z1W:        40,
		Height:     20,
		Checkins:   2,
		Securities: 1,
		Gates:      2,
	}

	trainer := NewTrainer(
		qnet, 1000, 42,
		trainerCfg, config.DefaultRewardCfg(), config.DefaultNeedsCfg(), airportCfg,
		0,
	)

	if trainer == nil {
		t.Fatal("expected trainer to be created")
	}
	if trainer.QNet == nil {
		t.Error("expected QNet to be set")
	}
	if trainer.Target == nil {
		t.Error("expected Target to be set")
	}
	if trainer.Replay == nil {
		t.Error("expected Replay to be set")
	}
	if trainer.Rng == nil {
		t.Error("expected Rng to be set")
	}
	if trainer.StartEpisode != 0 {
		t.Errorf("expected StartEpisode=0, got %d", trainer.StartEpisode)
	}
}

func TestCalculateEpsilon(t *testing.T) {
	trainer := &Trainer{
		TrainCfg: TrainerCfg{
			EpsStart:         1.0,
			EpsEnd:           0.1,
			EpsDecayEpisodes: 100,
		},
	}

	tests := []struct {
		episode int
		wantMin float32
		wantMax float32
	}{
		{0, 0.9, 1.0},    // start
		{50, 0.5, 0.6},   // midpoint
		{100, 0.1, 0.11}, // end of decay
		{150, 0.1, 0.11}, // past decay
	}

	for _, tt := range tests {
		eps := trainer.calculateEpsilon(tt.episode)
		if eps < tt.wantMin || eps > tt.wantMax {
			t.Errorf("episode %d: got eps=%.3f, want [%.3f, %.3f]",
				tt.episode, eps, tt.wantMin, tt.wantMax)
		}
	}
}

func TestGenerateAirport(t *testing.T) {
	trainer := &Trainer{
		seed: 42,
		AirportCfg: airport.GenerateCfg{
			ZOutW:      10,
			ZOutH:      20,
			Z0W:        30,
			Z1W:        40,
			Height:     20,
			Checkins:   2,
			Securities: 1,
			Gates:      2,
		},
	}

	ap1, grid1, cache1, cfg1 := trainer.generateAirport(1)
	ap2, grid2, cache2, cfg2 := trainer.generateAirport(2)

	if ap1 == nil || ap2 == nil {
		t.Fatal("expected airports to be generated")
	}
	if grid1 == nil || grid2 == nil {
		t.Fatal("expected grids to be generated")
	}
	if cache1 == nil || cache2 == nil {
		t.Fatal("expected path caches to be created")
	}

	// Config should have dimensions set
	if cfg1.Z0W != 30 || cfg2.Z0W != 30 {
		t.Error("expected Z0W to match")
	}

	// Different episodes should have potentially different orientation
	// (due to random transforms)
	// Just verify they produce airports
	if len(ap1.Nodes) == 0 || len(ap2.Nodes) == 0 {
		t.Error("expected airports to have nodes")
	}
}

func TestSaveCheckpoint(t *testing.T) {
	qnet := nn.NewQNet(42)
	outDir := t.TempDir()

	trainer := &Trainer{
		QNet:   qnet,
		outDir: outDir,
	}

	// Should not panic
	trainer.saveCheckpoint(10, 5, 1) // totalEp, sessionEp, phase
}

func TestSaveFinal(t *testing.T) {
	qnet := nn.NewQNet(42)
	outDir := t.TempDir()

	trainer := &Trainer{
		QNet:   qnet,
		outDir: outDir,
	}

	err := trainer.SaveFinal()
	if err != nil {
		t.Errorf("SaveFinal failed: %v", err)
	}
}

func TestHelperFunctions(t *testing.T) {
	// Test powf
	result := powf(2.0, 3.0)
	if result < 7.9 || result > 8.1 {
		t.Errorf("powf(2, 3) = %f, expected 8", result)
		}

	// Test maxInt
	if maxInt(3, 5) != 5 {
		t.Error("maxInt(3, 5) should be 5")
			}
	if maxInt(10, 2) != 10 {
		t.Error("maxInt(10, 2) should be 10")
			}

	// Test computeAvgLoss
	losses := []float32{1.0, 2.0, 3.0}
	avg := computeAvgLoss(losses)
	if avg < 1.9 || avg > 2.1 {
		t.Errorf("computeAvgLoss([1,2,3]) = %f, expected 2", avg)
	}

	emptyAvg := computeAvgLoss(nil)
	if emptyAvg != 0 {
		t.Errorf("computeAvgLoss(nil) = %f, expected 0", emptyAvg)
			}
		}
