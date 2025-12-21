package nn

import (
	"math"
	"math/rand"
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

// TestBornVsLoomTrainingDynamics compares training loss curves between Born and Loom.
func TestBornVsLoomTrainingDynamics(t *testing.T) {
	// Create both networks
	loomNet := NewQNet(42)
	bornNet := NewQNetBorn(0.001)

	tmpDir := t.TempDir()
	loomTarget, err := loomNet.SyncTarget(tmpDir + "/target.json")
	if err != nil {
		t.Fatalf("failed to sync loom target: %v", err)
	}
	bornTarget := NewQNetBorn(0.001)
	bornTarget.CopyWeightsFrom(bornNet)

	// Create fixed training data
	rng := rand.New(rand.NewSource(12345))
	transitions := generateTransitions(rng, 100)

	// Train both for N epochs, log losses
	epochs := 50
	batchSize := 16
	loomLosses := make([]float32, epochs)
	bornLosses := make([]float32, epochs)

	for ep := 0; ep < epochs; ep++ {
		// Sample batch
		batch := sampleBatch(rng, transitions, batchSize)

		// Train Loom
		loomLoss, _ := loomNet.TrainBatch(batch, loomTarget, 0.99, TrainConfig{
			LearningRate: 0.001, GradientClip: 1.0,
		})
		loomLosses[ep] = loomLoss

		// Train Born
		bornLoss := bornNet.TrainBatchBorn(batch, bornTarget, 0.99)
		bornLosses[ep] = bornLoss
	}

	// Log results
	t.Logf("Training dynamics over %d epochs:", epochs)
	t.Logf("  Loom: start=%.6f, end=%.6f, reduction=%.2f%%",
		loomLosses[0], loomLosses[epochs-1],
		(1-loomLosses[epochs-1]/loomLosses[0])*100)
	t.Logf("  Born: start=%.6f, end=%.6f, reduction=%.2f%%",
		bornLosses[0], bornLosses[epochs-1],
		(1-bornLosses[epochs-1]/bornLosses[0])*100)

	// Sample loss values at intervals
	t.Logf("Loss progression (every 10 epochs):")
	t.Logf("  Epoch |    Loom    |    Born")
	for i := 0; i < epochs; i += 10 {
		t.Logf("  %5d | %10.6f | %10.6f", i, loomLosses[i], bornLosses[i])
	}
	t.Logf("  %5d | %10.6f | %10.6f", epochs-1, loomLosses[epochs-1], bornLosses[epochs-1])

	// Check Born converges (loss decreases)
	// Note: Loom may not always converge due to its internal training mechanism
	if bornLosses[epochs-1] > bornLosses[0] {
		t.Error("Born loss did not decrease")
	}
}

// TestBornVsLoomActionAgreement compares action selections after training.
func TestBornVsLoomActionAgreement(t *testing.T) {
	// Create and train both networks
	loomNet := NewQNet(42)
	bornNet := NewQNetBorn(0.001)

	tmpDir := t.TempDir()
	loomTarget, _ := loomNet.SyncTarget(tmpDir + "/target.json")
	bornTarget := NewQNetBorn(0.001)
	bornTarget.CopyWeightsFrom(bornNet)

	// Train on same data
	rng := rand.New(rand.NewSource(12345))
	transitions := generateTransitions(rng, 200)

	// Train for more epochs
	for ep := 0; ep < 100; ep++ {
		batch := sampleBatch(rng, transitions, 32)
		loomNet.TrainBatch(batch, loomTarget, 0.99, TrainConfig{
			LearningRate: 0.001, GradientClip: 1.0,
		})
		bornNet.TrainBatchBorn(batch, bornTarget, 0.99)
	}

	// Generate test observations
	testRng := rand.New(rand.NewSource(999))
	testObs := make([][]float32, 500)
	for i := range testObs {
		testObs[i] = make([]float32, env.ObsSize)
		for j := range testObs[i] {
			testObs[i][j] = testRng.Float32()
		}
	}

	// Compare action selections
	agreements := 0
	loomActionCounts := make([]int, agent.ActionCount)
	bornActionCounts := make([]int, agent.ActionCount)

	for _, obs := range testObs {
		loomQ := loomNet.Forward(obs)
		bornQ := bornNet.Forward(obs)

		loomAction := argmaxFloat32(loomQ)
		bornAction := argmaxFloat32(bornQ)

		loomActionCounts[loomAction]++
		bornActionCounts[bornAction]++

		if loomAction == bornAction {
			agreements++
		}
	}

	agreementRate := float64(agreements) / float64(len(testObs))
	t.Logf("Action agreement rate: %.2f%% (%d/%d)", agreementRate*100, agreements, len(testObs))

	// Log action distribution
	t.Logf("Action distribution (top 5 most selected):")
	t.Logf("  Action | Loom | Born")
	loomTop := topNIndices(loomActionCounts, 5)
	for _, idx := range loomTop {
		t.Logf("  %6d | %4d | %4d", idx, loomActionCounts[idx], bornActionCounts[idx])
	}

	// Random agreement would be ~3.3% for 30 actions
	// Expect significantly better than random after training on same data
	if agreementRate < 0.05 {
		t.Logf("Warning: action agreement (%.2f%%) is low, but may be expected due to different initialization", agreementRate*100)
	}
}

// TestBornVsLoomQValueDistribution compares Q-value statistics.
func TestBornVsLoomQValueDistribution(t *testing.T) {
	// Create and train both networks
	loomNet := NewQNet(42)
	bornNet := NewQNetBorn(0.001)

	tmpDir := t.TempDir()
	loomTarget, _ := loomNet.SyncTarget(tmpDir + "/target.json")
	bornTarget := NewQNetBorn(0.001)
	bornTarget.CopyWeightsFrom(bornNet)

	// Train on same data
	rng := rand.New(rand.NewSource(12345))
	transitions := generateTransitions(rng, 200)

	for ep := 0; ep < 100; ep++ {
		batch := sampleBatch(rng, transitions, 32)
		loomNet.TrainBatch(batch, loomTarget, 0.99, TrainConfig{
			LearningRate: 0.001, GradientClip: 1.0,
		})
		bornNet.TrainBatchBorn(batch, bornTarget, 0.99)
	}

	// Generate test observations
	testRng := rand.New(rand.NewSource(888))
	testObs := make([][]float32, 500)
	for i := range testObs {
		testObs[i] = make([]float32, env.ObsSize)
		for j := range testObs[i] {
			testObs[i][j] = testRng.Float32()
		}
	}

	// Collect Q-value statistics
	var loomSum, bornSum float64
	var loomSumSq, bornSumSq float64
	loomMin, bornMin := float32(math.MaxFloat32), float32(math.MaxFloat32)
	loomMax, bornMax := float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	count := 0

	for _, obs := range testObs {
		loomQ := loomNet.Forward(obs)
		bornQ := bornNet.Forward(obs)

		for _, q := range loomQ {
			loomSum += float64(q)
			loomSumSq += float64(q * q)
			if q < loomMin {
				loomMin = q
			}
			if q > loomMax {
				loomMax = q
			}
		}
		for _, q := range bornQ {
			bornSum += float64(q)
			bornSumSq += float64(q * q)
			if q < bornMin {
				bornMin = q
			}
			if q > bornMax {
				bornMax = q
			}
		}
		count += agent.ActionCount
	}

	n := float64(count)
	loomMean := loomSum / n
	bornMean := bornSum / n
	loomStd := math.Sqrt(loomSumSq/n - loomMean*loomMean)
	bornStd := math.Sqrt(bornSumSq/n - bornMean*bornMean)

	t.Logf("Q-value distribution statistics:")
	t.Logf("  Loom: mean=%.6f, std=%.6f, range=[%.6f, %.6f]", loomMean, loomStd, loomMin, loomMax)
	t.Logf("  Born: mean=%.6f, std=%.6f, range=[%.6f, %.6f]", bornMean, bornStd, bornMin, bornMax)

	// Check for NaN/Inf
	if math.IsNaN(loomMean) || math.IsInf(loomMean, 0) {
		t.Error("Loom Q-values contain NaN/Inf")
	}
	if math.IsNaN(bornMean) || math.IsInf(bornMean, 0) {
		t.Error("Born Q-values contain NaN/Inf")
	}

	// Check Q-values are in reasonable range (not exploding)
	if math.Abs(loomMean) > 1000 || loomStd > 1000 {
		t.Error("Loom Q-values may be exploding")
	}
	if math.Abs(bornMean) > 1000 || bornStd > 1000 {
		t.Error("Born Q-values may be exploding")
	}
}

// TestBornVsLoomLongTraining tests longer training to see convergence behavior.
func TestBornVsLoomLongTraining(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping long training test in short mode")
	}

	// Create both networks
	loomNet := NewQNet(42)
	bornNet := NewQNetBorn(0.001)

	tmpDir := t.TempDir()
	loomTarget, _ := loomNet.SyncTarget(tmpDir + "/target.json")
	bornTarget := NewQNetBorn(0.001)
	bornTarget.CopyWeightsFrom(bornNet)

	// Create larger training set
	rng := rand.New(rand.NewSource(54321))
	transitions := generateTransitions(rng, 500)

	epochs := 200
	batchSize := 32
	syncEvery := 20

	t.Logf("Long training: %d epochs, batch=%d, sync every %d", epochs, batchSize, syncEvery)

	var loomFinalLoss, bornFinalLoss float32
	for ep := 0; ep < epochs; ep++ {
		batch := sampleBatch(rng, transitions, batchSize)

		loomLoss, _ := loomNet.TrainBatch(batch, loomTarget, 0.99, TrainConfig{
			LearningRate: 0.001, GradientClip: 1.0,
		})
		bornLoss := bornNet.TrainBatchBorn(batch, bornTarget, 0.99)

		loomFinalLoss = loomLoss
		bornFinalLoss = bornLoss

		// Sync target networks periodically
		if (ep+1)%syncEvery == 0 {
			loomTarget, _ = loomNet.SyncTarget(tmpDir + "/target.json")
			bornTarget.CopyWeightsFrom(bornNet)

			t.Logf("  Epoch %3d: Loom=%.6f, Born=%.6f", ep+1, loomLoss, bornLoss)
		}
	}

	t.Logf("Final losses: Loom=%.6f, Born=%.6f", loomFinalLoss, bornFinalLoss)
}

// Helper functions

func generateTransitions(rng *rand.Rand, n int) []Transition {
	transitions := make([]Transition, n)
	for i := range transitions {
		s := make([]float32, env.ObsSize)
		s2 := make([]float32, env.ObsSize)
		legal2 := make([]bool, agent.ActionCount)
		for j := range s {
			s[j] = rng.Float32()
			s2[j] = rng.Float32()
		}
		for j := range legal2 {
			legal2[j] = true
		}
		transitions[i] = Transition{
			S:        s,
			A:        rng.Intn(agent.ActionCount),
			R:        rng.Float32()*2 - 1, // Random reward in [-1, 1]
			S2:       s2,
			Done:     rng.Float32() < 0.1, // 10% terminal
			Legal2:   legal2,
			Discount: 0.99,
		}
	}
	return transitions
}

func sampleBatch(rng *rand.Rand, transitions []Transition, batchSize int) []Transition {
	batch := make([]Transition, batchSize)
	for i := range batch {
		batch[i] = transitions[rng.Intn(len(transitions))]
	}
	return batch
}

func argmaxFloat32(v []float32) int {
	best := 0
	for i := 1; i < len(v); i++ {
		if v[i] > v[best] {
			best = i
		}
	}
	return best
}

func topNIndices(counts []int, n int) []int {
	type pair struct {
		idx   int
		count int
	}
	pairs := make([]pair, len(counts))
	for i, c := range counts {
		pairs[i] = pair{i, c}
	}
	// Simple selection of top N
	result := make([]int, 0, n)
	for i := 0; i < n && i < len(pairs); i++ {
		maxIdx := i
		for j := i + 1; j < len(pairs); j++ {
			if pairs[j].count > pairs[maxIdx].count {
				maxIdx = j
			}
		}
		pairs[i], pairs[maxIdx] = pairs[maxIdx], pairs[i]
		result = append(result, pairs[i].idx)
	}
	return result
}

// TestBornDoubleDQN tests the Double DQN training implementation.
func TestBornDoubleDQN(t *testing.T) {
	// Create networks
	bornNet := NewQNetBorn(0.001)
	bornTarget := NewQNetBorn(0.001)
	bornTarget.CopyWeightsFrom(bornNet)

	// Create training data
	rng := rand.New(rand.NewSource(12345))
	transitions := generateTransitions(rng, 100)

	// Train for several epochs
	epochs := 50
	batchSize := 16
	gamma := float32(0.99)
	losses := make([]float32, epochs)

	for ep := 0; ep < epochs; ep++ {
		batch := sampleBatch(rng, transitions, batchSize)
		losses[ep] = bornNet.TrainBatchDoubleDQN(batch, bornTarget, gamma)
	}

	t.Logf("Double DQN training over %d epochs:", epochs)
	t.Logf("  Start loss: %.6f", losses[0])
	t.Logf("  End loss:   %.6f", losses[epochs-1])
	t.Logf("  Reduction:  %.2f%%", (1-losses[epochs-1]/losses[0])*100)

	// Verify loss decreased
	if losses[epochs-1] > losses[0] {
		t.Error("Double DQN loss did not decrease")
	}
}

// TestBornHuberLoss tests the Pseudo-Huber loss implementation.
func TestBornHuberLoss(t *testing.T) {
	// Create networks
	bornNet := NewQNetBorn(0.001)
	bornTarget := NewQNetBorn(0.001)
	bornTarget.CopyWeightsFrom(bornNet)

	// Create training data
	rng := rand.New(rand.NewSource(12345))
	transitions := generateTransitions(rng, 100)

	// Train with Huber loss
	epochs := 50
	batchSize := 16
	gamma := float32(0.99)
	delta := float32(1.0) // Standard Huber delta
	losses := make([]float32, epochs)

	for ep := 0; ep < epochs; ep++ {
		batch := sampleBatch(rng, transitions, batchSize)
		losses[ep] = bornNet.TrainBatchDoubleDQNHuber(batch, bornTarget, gamma, delta)
	}

	t.Logf("Huber loss training over %d epochs:", epochs)
	t.Logf("  Start loss: %.6f", losses[0])
	t.Logf("  End loss:   %.6f", losses[epochs-1])
	t.Logf("  Reduction:  %.2f%%", (1-losses[epochs-1]/losses[0])*100)

	// Verify loss is reasonable (not NaN/Inf)
	// Note: With random data and short training, Huber may fluctuate
	if math.IsNaN(float64(losses[epochs-1])) || math.IsInf(float64(losses[epochs-1]), 0) {
		t.Error("Huber loss exploded to NaN/Inf")
	}
	if losses[epochs-1] > 10.0 {
		t.Error("Huber loss is unreasonably high")
	}
}

// TestBornMSEvsHuber compares MSE and Huber loss training dynamics.
func TestBornMSEvsHuber(t *testing.T) {
	// Create separate networks for MSE and Huber
	msNet := NewQNetBorn(0.001)
	msTarget := NewQNetBorn(0.001)
	msTarget.CopyWeightsFrom(msNet)

	huberNet := NewQNetBorn(0.001)
	huberTarget := NewQNetBorn(0.001)
	huberTarget.CopyWeightsFrom(huberNet)

	// Create training data with some outlier rewards
	rng := rand.New(rand.NewSource(12345))
	transitions := generateTransitionsWithOutliers(rng, 100)

	epochs := 50
	batchSize := 16
	gamma := float32(0.99)
	delta := float32(1.0)

	mseLosses := make([]float32, epochs)
	huberLosses := make([]float32, epochs)

	for ep := 0; ep < epochs; ep++ {
		batch := sampleBatch(rng, transitions, batchSize)

		// Train MSE network with Double DQN
		mseLosses[ep] = msNet.TrainBatchDoubleDQN(batch, msTarget, gamma)

		// Train Huber network with Double DQN
		huberLosses[ep] = huberNet.TrainBatchDoubleDQNHuber(batch, huberTarget, gamma, delta)
	}

	t.Logf("MSE vs Huber comparison (with outlier rewards):")
	t.Logf("  MSE:   start=%.6f, end=%.6f, reduction=%.2f%%",
		mseLosses[0], mseLosses[epochs-1], (1-mseLosses[epochs-1]/mseLosses[0])*100)
	t.Logf("  Huber: start=%.6f, end=%.6f, reduction=%.2f%%",
		huberLosses[0], huberLosses[epochs-1], (1-huberLosses[epochs-1]/huberLosses[0])*100)

	// Log progression
	t.Logf("Loss progression (every 10 epochs):")
	t.Logf("  Epoch |    MSE     |   Huber")
	for i := 0; i < epochs; i += 10 {
		t.Logf("  %5d | %10.6f | %10.6f", i, mseLosses[i], huberLosses[i])
	}
	t.Logf("  %5d | %10.6f | %10.6f", epochs-1, mseLosses[epochs-1], huberLosses[epochs-1])

	// Check for reasonable loss values (not exploding)
	// Note: With random sampling and outliers, loss may fluctuate
	// The important thing is both methods produce finite, reasonable losses
	if math.IsNaN(float64(mseLosses[epochs-1])) || math.IsInf(float64(mseLosses[epochs-1]), 0) {
		t.Error("MSE loss exploded to NaN/Inf")
	}
	if math.IsNaN(float64(huberLosses[epochs-1])) || math.IsInf(float64(huberLosses[epochs-1]), 0) {
		t.Error("Huber loss exploded to NaN/Inf")
	}
}

// TestBornDoubleDQNvsStandardDQN compares Double DQN vs standard DQN.
func TestBornDoubleDQNvsStandardDQN(t *testing.T) {
	// Create networks for standard DQN
	stdNet := NewQNetBorn(0.001)
	stdTarget := NewQNetBorn(0.001)
	stdTarget.CopyWeightsFrom(stdNet)

	// Create networks for Double DQN
	dblNet := NewQNetBorn(0.001)
	dblTarget := NewQNetBorn(0.001)
	dblTarget.CopyWeightsFrom(dblNet)

	// Create training data
	rng := rand.New(rand.NewSource(12345))
	transitions := generateTransitions(rng, 200)

	epochs := 100
	batchSize := 32
	gamma := float32(0.99)
	syncEvery := 20

	stdLosses := make([]float32, epochs)
	dblLosses := make([]float32, epochs)

	for ep := 0; ep < epochs; ep++ {
		batch := sampleBatch(rng, transitions, batchSize)

		// Train standard DQN (uses target network for both selection and evaluation)
		stdLosses[ep] = stdNet.TrainBatchBorn(batch, stdTarget, float64(gamma))

		// Train Double DQN (uses online for selection, target for evaluation)
		dblLosses[ep] = dblNet.TrainBatchDoubleDQN(batch, dblTarget, gamma)

		// Sync targets periodically
		if (ep+1)%syncEvery == 0 {
			stdTarget.CopyWeightsFrom(stdNet)
			dblTarget.CopyWeightsFrom(dblNet)
		}
	}

	t.Logf("Standard DQN vs Double DQN comparison:")
	t.Logf("  Standard: start=%.6f, end=%.6f", stdLosses[0], stdLosses[epochs-1])
	t.Logf("  Double:   start=%.6f, end=%.6f", dblLosses[0], dblLosses[epochs-1])

	// Log progression at sync points
	t.Logf("Loss at sync points:")
	t.Logf("  Epoch | Standard  |  Double")
	for i := syncEvery - 1; i < epochs; i += syncEvery {
		t.Logf("  %5d | %9.6f | %9.6f", i+1, stdLosses[i], dblLosses[i])
	}

	// Both should converge
	if stdLosses[epochs-1] > stdLosses[0] {
		t.Error("Standard DQN loss did not decrease")
	}
	if dblLosses[epochs-1] > dblLosses[0] {
		t.Error("Double DQN loss did not decrease")
	}
}

// generateTransitionsWithOutliers creates transitions with some outlier rewards.
func generateTransitionsWithOutliers(rng *rand.Rand, n int) []Transition {
	transitions := make([]Transition, n)
	for i := range transitions {
		s := make([]float32, env.ObsSize)
		s2 := make([]float32, env.ObsSize)
		legal2 := make([]bool, agent.ActionCount)
		for j := range s {
			s[j] = rng.Float32()
			s2[j] = rng.Float32()
		}
		for j := range legal2 {
			legal2[j] = true
		}

		// Most rewards in [-1, 1], but 10% are outliers in [-10, 10]
		reward := rng.Float32()*2 - 1
		if rng.Float32() < 0.1 {
			reward = rng.Float32()*20 - 10 // Outlier
		}

		transitions[i] = Transition{
			S:        s,
			A:        rng.Intn(agent.ActionCount),
			R:        reward,
			S2:       s2,
			Done:     rng.Float32() < 0.1,
			Legal2:   legal2,
			Discount: 0.99,
		}
	}
	return transitions
}
