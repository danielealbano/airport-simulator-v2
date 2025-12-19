package training

import (
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/env"
	"github.com/danielealbano/airport-simulator/pkg/nn"
	"github.com/danielealbano/airport-simulator/pkg/server"
)

func TestNewTrainer(t *testing.T) {
	qnet := nn.NewQNet(42)
	trainerCfg := TrainerCfg{
		Episodes:         10,
		MaxSimSec:        3600,
		DtSec:            5.0,
		NumAgents:        8,
		DepartAfterSec:   3600,
		WalkPath:         false,
		Warmup:           100,
		BatchSize:        32,
		TrainEvery:       5,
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
		Z0W:            100,
		Z0H:            80,
		Z1W:            120,
		Z1H:            100,
		WaypointsZone0: 20,
		WaypointsZone1: 20,
		Checkins:       2,
		Securities:     1,
		Gates:          2,
		KNearest:       3,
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
			Z0W:            100,
			Z0H:            80,
			Z1W:            120,
			Z1H:            100,
			WaypointsZone0: 20,
			WaypointsZone1: 20,
			Checkins:       2,
			Securities:     1,
			Gates:          2,
			KNearest:       3,
		},
	}

	ap1, cfg1 := trainer.generateAirport(1)
	ap2, cfg2 := trainer.generateAirport(2)

	if ap1 == nil || ap2 == nil {
		t.Fatal("expected airports to be generated")
	}

	// Config should have dimensions set
	if cfg1.Z0W != 100 || cfg2.Z0W != 100 {
		t.Error("config should preserve base dimensions")
	}

	// Different episodes should produce different airports (different seeds)
	// but same episode should be reproducible
	ap1Again, _ := trainer.generateAirport(1)
	if len(ap1.Nodes) != len(ap1Again.Nodes) {
		t.Error("same episode should produce same airport")
	}
}

func TestComputeAvgLoss(t *testing.T) {
	tests := []struct {
		losses []float32
		want   float32
	}{
		{nil, 0},
		{[]float32{}, 0},
		{[]float32{1.0}, 1.0},
		{[]float32{1.0, 2.0, 3.0}, 2.0},
		{[]float32{0.5, 0.5}, 0.5},
	}

	for _, tt := range tests {
		got := computeAvgLoss(tt.losses)
		if got != tt.want {
			t.Errorf("computeAvgLoss(%v) = %.3f, want %.3f", tt.losses, got, tt.want)
		}
	}
}

func TestMaxInt(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{1, 2, 2},
		{2, 1, 2},
		{0, 0, 0},
		{-1, 1, 1},
	}

	for _, tt := range tests {
		got := maxInt(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("maxInt(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestPowf(t *testing.T) {
	tests := []struct {
		a, b float32
		want float32
	}{
		{2.0, 2.0, 4.0},
		{2.0, 3.0, 8.0},
		{0.5, 2.0, 0.25},
	}

	for _, tt := range tests {
		got := powf(tt.a, tt.b)
		// Allow small floating point tolerance
		if got < tt.want-0.01 || got > tt.want+0.01 {
			t.Errorf("powf(%.2f, %.2f) = %.4f, want %.4f", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestMakeChecker(t *testing.T) {
	trainer := &Trainer{}

	// Create minimal airport
	apCfg := airport.GenerateCfg{
		Z0W:            100,
		Z0H:            80,
		Z1W:            120,
		Z1H:            100,
		WaypointsZone0: 10,
		WaypointsZone1: 10,
		Checkins:       1,
		Securities:     1,
		Gates:          1,
		KNearest:       3,
	}
	ap := airport.Generate(apCfg)

	// Create minimal environment
	simEnv := &env.Env{
		Agents: []agent.Agent{{ID: 0, PosNode: 0}},
	}

	a := &simEnv.Agents[0]
	checker := trainer.makeChecker(a, simEnv, ap, agent.PhaseFull)

	if checker == nil {
		t.Fatal("expected checker to be created")
	}
	if checker.Airport != ap {
		t.Error("expected airport to be set in checker")
	}
	if checker.Phase != agent.PhaseFull {
		t.Error("expected phase to be set in checker")
	}
}

func TestSetVisualization(t *testing.T) {
	trainer := &Trainer{}

	var paused int32 = 0
	var speedMult float64 = 1.0

	// We can't create a real server in tests, but we can verify the fields are set
	trainer.SetVisualization(nil, &paused, &speedMult)

	if trainer.Paused != &paused {
		t.Error("expected Paused pointer to be set")
	}
	if trainer.SpeedMult != &speedMult {
		t.Error("expected SpeedMult pointer to be set")
	}
}

func TestGetTicksToRun(t *testing.T) {
	t.Run("nil speedMult returns 1", func(t *testing.T) {
		trainer := &Trainer{SpeedMult: nil}
		if got := trainer.getTicksToRun(); got != 1 {
			t.Errorf("getTicksToRun() = %d, want 1", got)
		}
	})

	t.Run("no viz server returns 1", func(t *testing.T) {
		trainer := &Trainer{SpeedMult: ptr(10.0), VizServer: nil}
		if got := trainer.getTicksToRun(); got != 1 {
			t.Errorf("getTicksToRun() = %d, want 1", got)
		}
	})

	t.Run("speedMult 1.0 with viz returns 1 each call", func(t *testing.T) {
		trainer := &Trainer{SpeedMult: ptr(1.0), VizServer: &server.Server{}}
		for i := 0; i < 5; i++ {
			if got := trainer.getTicksToRun(); got != 1 {
				t.Errorf("call %d: getTicksToRun() = %d, want 1", i, got)
			}
		}
	})

	t.Run("speedMult 10.0 with viz returns 10 each call", func(t *testing.T) {
		trainer := &Trainer{SpeedMult: ptr(10.0), VizServer: &server.Server{}}
		for i := 0; i < 3; i++ {
			if got := trainer.getTicksToRun(); got != 10 {
				t.Errorf("call %d: getTicksToRun() = %d, want 10", i, got)
			}
		}
	})

	t.Run("speedMult 0.5 with viz accumulates", func(t *testing.T) {
		trainer := &Trainer{SpeedMult: ptr(0.5), VizServer: &server.Server{}}
		// 0.5 per frame: should alternate 0, 1, 0, 1...
		expected := []int{0, 1, 0, 1, 0, 1}
		for i, want := range expected {
			if got := trainer.getTicksToRun(); got != want {
				t.Errorf("call %d: getTicksToRun() = %d, want %d", i, got, want)
			}
		}
	})

	t.Run("speedMult 0.1 with viz accumulates slowly", func(t *testing.T) {
		trainer := &Trainer{SpeedMult: ptr(0.1), VizServer: &server.Server{}}
		// 0.1 per frame: over 100 calls, should run ~10 ticks (allowing for float drift)
		totalTicks := 0
		for i := 0; i < 100; i++ {
			totalTicks += trainer.getTicksToRun()
		}
		// Allow ±1 for floating point drift
		if totalTicks < 9 || totalTicks > 11 {
			t.Errorf("100 calls at 0.1 speed: total ticks = %d, want ~10", totalTicks)
		}
	})

	t.Run("speedMult 2.5 with viz returns 2 then 3 alternating", func(t *testing.T) {
		trainer := &Trainer{SpeedMult: ptr(2.5), VizServer: &server.Server{}}
		// 2.5 per frame: 2 (accum=0.5), 3 (accum=0), 2, 3...
		expected := []int{2, 3, 2, 3}
		for i, want := range expected {
			if got := trainer.getTicksToRun(); got != want {
				t.Errorf("call %d: getTicksToRun() = %d, want %d", i, got, want)
			}
		}
	})
}

func ptr(f float64) *float64 {
	return &f
}

