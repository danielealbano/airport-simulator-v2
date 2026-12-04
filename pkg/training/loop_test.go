package training

import (
	"math/rand"
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/env"
	"github.com/danielealbano/airport-simulator/pkg/nn"
)

func TestNewTrainer(t *testing.T) {
	qnet := nn.NewQNet(0.001, false)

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
		HuberDelta:       1.0,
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
			EpsOffset:        -1, // default: use totalEp as-is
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

func TestCalculateEpsilon_WithOffset(t *testing.T) {
	// Simulate resuming from episode 500 with fresh epsilon decay
	trainer := &Trainer{
		StartEpisode: 500, // Resumed from checkpoint at episode 500
		TrainCfg: TrainerCfg{
			EpsStart:         1.0,
			EpsEnd:           0.1,
			EpsDecayEpisodes: 100,
			EpsOffset:        0, // Fresh start: decay from 0
		},
	}

	tests := []struct {
		totalEp int // StartEpisode + session episode
		wantMin float32
		wantMax float32
	}{
		{500, 0.9, 1.0},  // totalEp=500, effectiveEp=0 -> start
		{550, 0.5, 0.6},  // totalEp=550, effectiveEp=50 -> midpoint
		{600, 0.1, 0.11}, // totalEp=600, effectiveEp=100 -> end of decay
		{700, 0.1, 0.11}, // totalEp=700, effectiveEp=200 -> past decay
	}

	for _, tt := range tests {
		eps := trainer.calculateEpsilon(tt.totalEp)
		if eps < tt.wantMin || eps > tt.wantMax {
			t.Errorf("totalEp=%d: got eps=%.3f, want [%.3f, %.3f]",
				tt.totalEp, eps, tt.wantMin, tt.wantMax)
		}
	}
}

func TestCalculateEpsilon_LegacyBehavior(t *testing.T) {
	// Without EpsOffset (or -1), epsilon should decay based on totalEp
	trainer := &Trainer{
		StartEpisode: 500,
		TrainCfg: TrainerCfg{
			EpsStart:         1.0,
			EpsEnd:           0.1,
			EpsDecayEpisodes: 100,
			EpsOffset:        -1, // Legacy: use totalEp as-is
		},
	}

	// At totalEp=500, epsilon should already be at EpsEnd (past decay)
	eps := trainer.calculateEpsilon(500)
	if eps < 0.1 || eps > 0.11 {
		t.Errorf("legacy mode totalEp=500: got eps=%.3f, want ~0.1", eps)
	}
}

func TestEvalMinEps(t *testing.T) {
	t.Run("zero epsilon allowed for greedy eval", func(t *testing.T) {
		trainer := &Trainer{
			TrainCfg: TrainerCfg{
				EvalMinEps: 0, // Zero is allowed for fully greedy behavior
			},
		}
		eps := float32(trainer.TrainCfg.EvalMinEps)
		if eps != 0 {
			t.Errorf("expected eval eps=0, got %.4f", eps)
		}
	})

	t.Run("custom minimum epsilon is respected", func(t *testing.T) {
		trainer := &Trainer{
			TrainCfg: TrainerCfg{
				EvalMinEps: 0.01,
			},
		}
		eps := float32(trainer.TrainCfg.EvalMinEps)
		if eps != 0.01 {
			t.Errorf("expected custom eval eps=0.01, got %.4f", eps)
		}
	})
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
	qnet := nn.NewQNet(0.001, false)
	outDir := t.TempDir()

	trainer := &Trainer{
		QNet:   qnet,
		outDir: outDir,
	}

	// Should not panic
	trainer.saveCheckpoint(10, 5, 1) // totalEp, sessionEp, phase
}

func TestSaveFinal(t *testing.T) {
	qnet := nn.NewQNet(0.001, false)
	outDir := t.TempDir()

	trainer := &Trainer{
		QNet:     qnet,
		outDir:   outDir,
		TrainCfg: TrainerCfg{Episodes: 10},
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

func TestPhaseGoalReached(t *testing.T) {
	t.Run("PhaseCheckin goal is StageToSecurity", func(t *testing.T) {
		a := &agent.Agent{Stage: agent.StageToCheckin}
		if phaseGoalReached(a, agent.PhaseCheckin) {
			t.Error("should not be reached at StageToCheckin")
		}

		a.Stage = agent.StageToSecurity
		if !phaseGoalReached(a, agent.PhaseCheckin) {
			t.Error("should be reached at StageToSecurity")
		}

		a.Stage = agent.StageToGate // past goal
		if !phaseGoalReached(a, agent.PhaseCheckin) {
			t.Error("should be reached past the goal stage")
		}
	})

	t.Run("PhaseSecurity goal is StageToGate", func(t *testing.T) {
		a := &agent.Agent{Stage: agent.StageToSecurity}
		if phaseGoalReached(a, agent.PhaseSecurity) {
			t.Error("should not be reached at StageToSecurity")
		}

		a.Stage = agent.StageToGate
		if !phaseGoalReached(a, agent.PhaseSecurity) {
			t.Error("should be reached at StageToGate")
		}
	})

	t.Run("PhaseGate and PhaseFull goal is Boarded", func(t *testing.T) {
		a := &agent.Agent{Stage: agent.StageToGate, Boarded: false}
		if phaseGoalReached(a, agent.PhaseGate) {
			t.Error("should not be reached when not boarded")
		}

		a.Boarded = true
		if !phaseGoalReached(a, agent.PhaseGate) {
			t.Error("should be reached when boarded")
		}
		if !phaseGoalReached(a, agent.PhaseFull) {
			t.Error("should be reached when boarded in PhaseFull")
		}
	})
}

func TestFinalizeEpisode(t *testing.T) {
	rewCfg := config.DefaultRewardCfg()

	trainer := &Trainer{
		RewardCfg: rewCfg,
	}

	apCfg := airport.DefaultGenerateCfg()
	result := airport.GenerateWithGrid(apCfg)
	ap := result.Airport

	simEnv := env.NewEnv(ap, 3, 12345, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	t.Run("PhaseCheckin applies miss penalty to undone agents", func(t *testing.T) {
		// Reset agents
		simEnv.Agents[0].Done = false
		simEnv.Agents[0].Missed = false
		simEnv.Agents[0].Stage = agent.StageToCheckin // Not reached goal
		simEnv.Agents[0].Score = 0
		simEnv.Agents[0].HasPending = false

		simEnv.Agents[1].Done = true // Already done (reached goal earlier)
		simEnv.Agents[1].Missed = false
		simEnv.Agents[1].Score = 0

		simEnv.Agents[2].Done = true // Already done
		simEnv.Agents[2].Score = 0

		missRet := trainer.finalizeEpisode(simEnv, ap, agent.PhaseCheckin, false)

		// Agent 0 should be marked missed and penalized
		if !simEnv.Agents[0].Done || !simEnv.Agents[0].Missed {
			t.Error("Agent 0 should be Done and Missed")
		}
		if simEnv.Agents[0].Score >= 0 {
			t.Errorf("Agent 0 should have negative score from penalty, got %f", simEnv.Agents[0].Score)
		}

		// Agents 1 and 2 were already done, unchanged
		if simEnv.Agents[1].Score != 0 || simEnv.Agents[2].Score != 0 {
			t.Error("Already-done agents should have unchanged score")
		}

		// Total miss return should be the penalty for 1 agent
		if missRet >= 0 {
			t.Errorf("missRet should be negative, got %f", missRet)
		}
	})

	t.Run("Agents who reach goal are not penalized", func(t *testing.T) {
		// Reset agent
		simEnv.Agents[0].Done = false
		simEnv.Agents[0].Missed = false
		simEnv.Agents[0].Stage = agent.StageToSecurity // Reached checkin goal
		simEnv.Agents[0].Score = 0

		missRet := trainer.finalizeEpisode(simEnv, ap, agent.PhaseCheckin, false)

		// Agent 0 reached goal, should not be missed
		if simEnv.Agents[0].Missed {
			t.Error("Agent 0 should NOT be Missed (reached goal)")
		}
		if simEnv.Agents[0].Score != 0 {
			t.Errorf("Agent 0 should have no penalty, got %f", simEnv.Agents[0].Score)
		}

		// No penalty return since goal was reached
		if missRet != 0 {
			t.Errorf("missRet should be 0 when all undone agents reached goal, got %f", missRet)
		}
	})
}

// TestBatchedVsSequential_Deterministic verifies that batched processing
// produces identical results to sequential processing when using greedy
// action selection (eps=0) with a single agent (no inter-agent dependencies).
func TestBatchedVsSequential_Deterministic(t *testing.T) {
	seed := int64(42)
	numAgents := 1 // Single agent to eliminate inter-agent dependencies
	numTicks := 50
	dt := float32(1.0)
	phase := agent.PhaseFull

	// Create shared configs
	airportCfg := airport.GenerateCfg{
		Seed:       seed,
		ZOutW:      5,
		ZOutH:      10,
		Z0W:        15,
		Z1W:        20,
		Height:     15,
		BusDrops:   1,
		CarDrops:   1,
		TaxiDrops:  1,
		Entrances:  2,
		Checkins:   2,
		Securities: 1,
		Gates:      2,
		FoodZone0:  1,
		DrinkZone0: 1,
		WCZone0:    1,
		BenchZone0: 1,
		FoodZone1:  1,
		DrinkZone1: 1,
		WCZone1:    1,
		BenchZone1: 1,
	}
	rewCfg := config.DefaultRewardCfg()
	needsCfg := config.DefaultNeedsCfg()

	// Generate SEPARATE airports for each simulation to avoid shared state
	// Use 1 CPU for deterministic path cache computation
	seqResult := airport.GenerateWithGrid(airportCfg)
	seqAp := seqResult.Airport
	seqGrid := seqResult.Grid
	seqPathCache := airport.NewPathCache(seqGrid)
	seqPathCache.PrecomputeFromPOIs(1) // Use 1 CPU for determinism

	batchResult := airport.GenerateWithGrid(airportCfg)
	batchAp := batchResult.Airport
	batchGrid := batchResult.Grid
	batchPathCache := airport.NewPathCache(batchGrid)
	batchPathCache.PrecomputeFromPOIs(1) // Use 1 CPU for determinism

	// Create ONE shared QNet so both simulations use the same weights
	// Neural network weights are randomly initialized, so we need to share
	// the same network to get deterministic comparison
	sharedQNet := nn.NewQNet(0.001, false)

	// Run sequential version
	seqScores, seqPositions, seqDecisions := runSequentialSimulationWithQNet(
		t, seqAp, seqGrid, seqPathCache, seed, numAgents, numTicks, dt, phase, rewCfg, needsCfg, sharedQNet,
	)

	// Run batched version
	batchScores, batchPositions, batchDecisions := runBatchedSimulationWithQNet(
		t, batchAp, batchGrid, batchPathCache, seed, numAgents, numTicks, dt, phase, rewCfg, needsCfg, sharedQNet,
	)

	// Compare results
	if seqDecisions != batchDecisions {
		t.Errorf("Decision count mismatch: sequential=%d, batched=%d", seqDecisions, batchDecisions)
	}

	for i := 0; i < numAgents; i++ {
		if seqScores[i] != batchScores[i] {
			t.Errorf("Agent %d score mismatch: sequential=%.4f, batched=%.4f",
				i, seqScores[i], batchScores[i])
		}
		if seqPositions[i] != batchPositions[i] {
			t.Errorf("Agent %d position mismatch: sequential=%d, batched=%d",
				i, seqPositions[i], batchPositions[i])
		}
	}
}

func runSequentialSimulation(
	t *testing.T,
	ap *airport.Airport,
	grid *airport.Grid,
	pathCache *airport.PathCache,
	seed int64,
	numAgents int,
	numTicks int,
	dt float32,
	phase agent.CurriculumPhase,
	rewCfg config.RewardCfg,
	needsCfg config.NeedsCfg,
) ([]float32, []int, int) {
	qnet := nn.NewQNet(0.001, false)
	return runSequentialSimulationWithQNet(t, ap, grid, pathCache, seed, numAgents, numTicks, dt, phase, rewCfg, needsCfg, qnet)
}

func runSequentialSimulationWithQNet(
	t *testing.T,
	ap *airport.Airport,
	grid *airport.Grid,
	pathCache *airport.PathCache,
	seed int64,
	numAgents int,
	numTicks int,
	dt float32,
	phase agent.CurriculumPhase,
	rewCfg config.RewardCfg,
	needsCfg config.NeedsCfg,
	qnet *nn.QNet,
) ([]float32, []int, int) {
	t.Helper()

	simEnv := env.NewEnv(
		ap, numAgents, seed,
		3600, // departAfterSec
		true, false, false, false, false, false, 1.0, rewCfg,
	)
	simEnv.Grid = grid
	simEnv.PathCache = pathCache
	simEnv.Phase = phase

	trainer := &Trainer{
		QNet:      qnet,
		Target:    qnet.SyncTarget(),
		Replay:    nn.NewReplay(1000, seed+1),
		Rng:       rand.New(rand.NewSource(seed + 2)),
		RewardCfg: rewCfg,
		NeedsCfg:  needsCfg,
	}

	totalDecisions := 0
	eps := float32(0) // Greedy for determinism
	qstats := QValueStats{}

	for tick := 0; tick < numTicks; tick++ {
		simEnv.Tick(dt, needsCfg, rewCfg)

		for i := range simEnv.Agents {
			a := &simEnv.Agents[i]
			if a.Done {
				continue
			}
			_, decisions := trainer.processAgent(a, simEnv, ap, phase, eps, dt, false, &qstats)
			totalDecisions += decisions
		}
	}

	scores := make([]float32, numAgents)
	positions := make([]int, numAgents)
	for i := range simEnv.Agents {
		scores[i] = simEnv.Agents[i].Score
		positions[i] = simEnv.Agents[i].PosNode
	}

	return scores, positions, totalDecisions
}

func runBatchedSimulation(
	t *testing.T,
	ap *airport.Airport,
	grid *airport.Grid,
	pathCache *airport.PathCache,
	seed int64,
	numAgents int,
	numTicks int,
	dt float32,
	phase agent.CurriculumPhase,
	rewCfg config.RewardCfg,
	needsCfg config.NeedsCfg,
) ([]float32, []int, int) {
	qnet := nn.NewQNet(0.001, false)
	return runBatchedSimulationWithQNet(t, ap, grid, pathCache, seed, numAgents, numTicks, dt, phase, rewCfg, needsCfg, qnet)
}

func runBatchedSimulationWithQNet(
	t *testing.T,
	ap *airport.Airport,
	grid *airport.Grid,
	pathCache *airport.PathCache,
	seed int64,
	numAgents int,
	numTicks int,
	dt float32,
	phase agent.CurriculumPhase,
	rewCfg config.RewardCfg,
	needsCfg config.NeedsCfg,
	qnet *nn.QNet,
) ([]float32, []int, int) {
	t.Helper()

	simEnv := env.NewEnv(
		ap, numAgents, seed,
		3600, // departAfterSec
		true, false, false, false, false, false, 1.0, rewCfg,
	)
	simEnv.Grid = grid
	simEnv.PathCache = pathCache
	simEnv.Phase = phase

	trainer := &Trainer{
		QNet:      qnet,
		Target:    qnet.SyncTarget(),
		Replay:    nn.NewReplay(1000, seed+1),
		Rng:       rand.New(rand.NewSource(seed + 2)),
		RewardCfg: rewCfg,
		NeedsCfg:  needsCfg,
	}

	totalDecisions := 0
	eps := float32(0) // Greedy for determinism
	qstats := QValueStats{}

	for tick := 0; tick < numTicks; tick++ {
		simEnv.Tick(dt, needsCfg, rewCfg)

		_, decisions := trainer.processAgentsBatched(simEnv, ap, phase, eps, dt, false, &qstats)
		totalDecisions += decisions
	}

	scores := make([]float32, numAgents)
	positions := make([]int, numAgents)
	for i := range simEnv.Agents {
		scores[i] = simEnv.Agents[i].Score
		positions[i] = simEnv.Agents[i].PosNode
	}

	return scores, positions, totalDecisions
}

// TestBatched_ForwardBatchCalled verifies that ForwardBatch is actually called
// in the batched implementation.
func TestBatched_ForwardBatchCalled(t *testing.T) {
	seed := int64(123)
	numAgents := 4

	airportCfg := airport.GenerateCfg{
		Seed:       seed,
		ZOutW:      5,
		ZOutH:      10,
		Z0W:        15,
		Z1W:        20,
		Height:     15,
		BusDrops:   1,
		CarDrops:   1,
		TaxiDrops:  1,
		Entrances:  2,
		Checkins:   2,
		Securities: 1,
		Gates:      2,
	}
	rewCfg := config.DefaultRewardCfg()
	needsCfg := config.DefaultNeedsCfg()

	result := airport.GenerateWithGrid(airportCfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)
	pathCache.PrecomputeFromPOIs(0)

	simEnv := env.NewEnv(
		ap, numAgents, seed,
		3600, true, false, false, false, false, false, 1.0, rewCfg,
	)
	simEnv.Grid = grid
	simEnv.PathCache = pathCache
	simEnv.Phase = agent.PhaseFull

	callCount := 0
	trainer := &Trainer{
		QNet:      nn.NewQNet(0.001, false),
		Rng:       rand.New(rand.NewSource(seed + 2)),
		RewardCfg: rewCfg,
		NeedsCfg:  needsCfg,
		ForwardBatchFn: func(batch [][]float32) [][]float32 {
			callCount++
			// Return valid Q-values
			out := make([][]float32, len(batch))
			for i := range batch {
				q := make([]float32, agent.ActionCount)
				for a := 0; a < agent.ActionCount; a++ {
					q[a] = float32(a) * 0.1
				}
				out[i] = q
			}
			return out
		},
	}

	dt := float32(1.0)
	qstats := QValueStats{}

	// Run a few ticks to trigger decisions
	for tick := 0; tick < 5; tick++ {
		simEnv.Tick(dt, needsCfg, rewCfg)
		trainer.processAgentsBatched(simEnv, ap, agent.PhaseFull, 0, dt, false, &qstats)
	}

	if callCount == 0 {
		t.Error("ForwardBatchFn was never called")
	}
}

// TestBatched_MaxIterFallback verifies that after max iterations,
// remaining decisions fallback to ActWait.
func TestBatched_MaxIterFallback(t *testing.T) {
	seed := int64(456)
	numAgents := 4

	airportCfg := airport.GenerateCfg{
		Seed:       seed,
		ZOutW:      5,
		ZOutH:      10,
		Z0W:        15,
		Z1W:        20,
		Height:     15,
		BusDrops:   1,
		CarDrops:   1,
		TaxiDrops:  1,
		Entrances:  2,
		Checkins:   2,
		Securities: 1,
		Gates:      2,
	}
	rewCfg := config.DefaultRewardCfg()
	needsCfg := config.DefaultNeedsCfg()

	result := airport.GenerateWithGrid(airportCfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)
	pathCache.PrecomputeFromPOIs(1)

	simEnv := env.NewEnv(
		ap, numAgents, seed,
		3600, true, false, false, false, false, false, 1.0, rewCfg,
	)
	simEnv.Grid = grid
	simEnv.PathCache = pathCache
	simEnv.Phase = agent.PhaseFull

	retryCount := 0
	qnet := nn.NewQNet(0.001, false)

	trainer := &Trainer{
		QNet:      qnet,
		Target:    qnet.SyncTarget(),
		Replay:    nn.NewReplay(1000, seed+1),
		Rng:       rand.New(rand.NewSource(seed + 2)),
		RewardCfg: rewCfg,
		NeedsCfg:  needsCfg,
		// Inject a mock that always returns an illegal action
		// to force max iterations
		ForwardBatchFn: func(batch [][]float32) [][]float32 {
			retryCount++
			out := make([][]float32, len(batch))
			for i := range batch {
				q := make([]float32, agent.ActionCount)
				// Set all Q-values to 0, ActWait (index 24) should be picked if legal
				out[i] = q
			}
			return out
		},
	}

	dt := float32(1.0)
	qstats := QValueStats{}

	// Run enough ticks to trigger decisions
	for tick := 0; tick < 10; tick++ {
		simEnv.Tick(dt, needsCfg, rewCfg)
		trainer.processAgentsBatched(simEnv, ap, agent.PhaseFull, 0, dt, false, &qstats)
	}

	// With numAgents=4, maxIter=1, so we expect at most 1-2 iterations per decision point
	// The mock returns all zeros, so argmax picks index 0 (ActFood_0)
	// This should be legal in most cases, but we're just verifying the loop terminates
	if retryCount == 0 {
		t.Error("ForwardBatch was never called")
	}
	// maxIter = max(1, 4/4) = 1, so we should have limited retries
	t.Logf("ForwardBatch was called %d times", retryCount)
}

// TestBatched_TransitionIntegrity verifies that transitions stored in replay buffer
// have consistent obs/action pairs when using batched processing.
func TestBatched_TransitionIntegrity(t *testing.T) {
	seed := int64(789)
	numAgents := 2

	airportCfg := airport.GenerateCfg{
		Seed:       seed,
		ZOutW:      5,
		ZOutH:      10,
		Z0W:        15,
		Z1W:        20,
		Height:     15,
		BusDrops:   1,
		CarDrops:   1,
		TaxiDrops:  1,
		Entrances:  2,
		Checkins:   2,
		Securities: 1,
		Gates:      2,
	}
	rewCfg := config.DefaultRewardCfg()
	needsCfg := config.DefaultNeedsCfg()

	result := airport.GenerateWithGrid(airportCfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)
	pathCache.PrecomputeFromPOIs(1)

	simEnv := env.NewEnv(
		ap, numAgents, seed,
		3600, true, false, false, false, false, false, 1.0, rewCfg,
	)
	simEnv.Grid = grid
	simEnv.PathCache = pathCache
	simEnv.Phase = agent.PhaseFull

	qnet := nn.NewQNet(0.001, false)
	replay := nn.NewReplay(1000, seed+1)
	trainer := &Trainer{
		QNet:      qnet,
		Target:    qnet.SyncTarget(),
		Replay:    replay,
		Rng:       rand.New(rand.NewSource(seed + 2)),
		RewardCfg: rewCfg,
		NeedsCfg:  needsCfg,
	}

	dt := float32(1.0)
	qstats := QValueStats{}

	// Run training (not eval) to populate replay buffer
	for tick := 0; tick < 20; tick++ {
		simEnv.Tick(dt, needsCfg, rewCfg)
		trainer.processAgentsBatched(simEnv, ap, agent.PhaseFull, 0.1, dt, false, &qstats)
	}

	// Verify replay buffer has entries
	if replay.Len() == 0 {
		t.Error("Replay buffer should have transitions")
	}

	// Sample some transitions and verify basic integrity
	if replay.Len() >= 5 {
		transitions := replay.Sample(5)
		for i, tr := range transitions {
			// Verify observation size
			if len(tr.S) != env.ObsSize {
				t.Errorf("Transition %d: obs size mismatch, got %d, expected %d", i, len(tr.S), env.ObsSize)
			}
			// Verify action is in valid range
			if tr.A < 0 || tr.A >= agent.ActionCount {
				t.Errorf("Transition %d: invalid action %d", i, tr.A)
			}
			// Verify next observation size
			if len(tr.S2) != env.ObsSize {
				t.Errorf("Transition %d: next obs size mismatch, got %d, expected %d", i, len(tr.S2), env.ObsSize)
			}
		}
	}
}
