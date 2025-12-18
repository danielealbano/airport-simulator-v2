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

	ap1 := trainer.generateAirport(1)
	ap2 := trainer.generateAirport(2)

	if ap1 == nil || ap2 == nil {
		t.Fatal("expected airports to be generated")
	}

	// Different episodes should produce different airports (different seeds)
	// but same episode should be reproducible
	ap1Again := trainer.generateAirport(1)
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

func TestGetTicksPerFrame(t *testing.T) {
	tests := []struct {
		name      string
		speedMult *float64
		hasViz    bool
		want      int
	}{
		{"nil speedMult", nil, false, 1},
		{"no viz server", ptr(10.0), false, 1},
		{"speedMult 1.0 with viz", ptr(1.0), true, 1},
		{"speedMult 10.0 with viz", ptr(10.0), true, 10},
		{"speedMult 50.0 with viz", ptr(50.0), true, 50},
		{"speedMult 0.5 with viz", ptr(0.5), true, 1}, // Clamp to minimum 1
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trainer := &Trainer{SpeedMult: tt.speedMult}
			if tt.hasViz {
				trainer.VizServer = &server.Server{} // Dummy server
			}
			got := trainer.getTicksPerFrame()
			if got != tt.want {
				t.Errorf("getTicksPerFrame() = %d, want %d", got, tt.want)
			}
		})
	}
}

func ptr(f float64) *float64 {
	return &f
}

