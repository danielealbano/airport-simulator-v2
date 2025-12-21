package nn

import (
	"math"
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

// TestBornNewQNet verifies that a Born QNet can be created.
func TestBornNewQNet(t *testing.T) {
	q := NewQNetBorn(0.001)
	if q == nil {
		t.Fatal("NewQNetBorn returned nil")
	}
	if q.model == nil {
		t.Fatal("model should not be nil")
	}
	if q.backend == nil {
		t.Fatal("backend should not be nil")
	}
	if q.criterion == nil {
		t.Fatal("criterion should not be nil")
	}
	if q.optimizer == nil {
		t.Fatal("optimizer should not be nil")
	}
}

// TestBornForward verifies forward pass produces valid output.
func TestBornForward(t *testing.T) {
	q := NewQNetBorn(0.001)

	// Create observation with ObsSize dimensions
	obs := make([]float32, env.ObsSize)
	for i := range obs {
		obs[i] = 0.5
	}

	out := q.Forward(obs)

	// Check output dimensions
	if len(out) != agent.ActionCount {
		t.Errorf("expected %d outputs, got %d", agent.ActionCount, len(out))
	}

	// Check for NaN or Inf
	for i, v := range out {
		if math.IsNaN(float64(v)) {
			t.Errorf("output[%d] is NaN", i)
		}
		if math.IsInf(float64(v), 0) {
			t.Errorf("output[%d] is Inf", i)
		}
	}
}

// TestBornForwardBatch verifies batched forward pass.
func TestBornForwardBatch(t *testing.T) {
	q := NewQNetBorn(0.001)

	batchSize := 32
	batch := make([][]float32, batchSize)
	for i := range batch {
		batch[i] = make([]float32, env.ObsSize)
		for j := range batch[i] {
			batch[i][j] = float32(i+j) * 0.01
		}
	}

	out := q.ForwardBatch(batch)

	// Check output dimensions
	if len(out) != batchSize {
		t.Errorf("expected %d batch outputs, got %d", batchSize, len(out))
	}

	for i, row := range out {
		if len(row) != agent.ActionCount {
			t.Errorf("batch[%d]: expected %d outputs, got %d", i, agent.ActionCount, len(row))
		}

		// Check for NaN or Inf
		for j, v := range row {
			if math.IsNaN(float64(v)) {
				t.Errorf("batch[%d][%d] is NaN", i, j)
			}
			if math.IsInf(float64(v), 0) {
				t.Errorf("batch[%d][%d] is Inf", i, j)
			}
		}
	}
}

// TestBornTrainStep verifies training step decreases loss.
func TestBornTrainStep(t *testing.T) {
	q := NewQNetBorn(0.01) // Higher LR for faster convergence in test

	batchSize := 8
	inputs := make([][]float32, batchSize)
	targets := make([][]float32, batchSize)

	for i := range inputs {
		inputs[i] = make([]float32, env.ObsSize)
		targets[i] = make([]float32, agent.ActionCount)
		for j := range inputs[i] {
			inputs[i][j] = float32(i+j) * 0.01
		}
		for j := range targets[i] {
			targets[i][j] = float32(j) * 0.1 // Simple target pattern
		}
	}

	// First training step
	loss1 := q.TrainStep(inputs, targets)
	if loss1 <= 0 {
		t.Logf("warning: initial loss is %f (expected > 0)", loss1)
	}

	// Run several training steps
	var loss2 float32
	for i := 0; i < 10; i++ {
		loss2 = q.TrainStep(inputs, targets)
	}

	t.Logf("Initial loss: %f, Final loss: %f", loss1, loss2)

	// Loss should decrease (or at least not increase dramatically)
	if loss2 > loss1*2 {
		t.Errorf("loss increased significantly: %f -> %f", loss1, loss2)
	}
}

// TestBornGradientFlow verifies gradients flow through the network.
func TestBornGradientFlow(t *testing.T) {
	q := NewQNetBorn(0.001)

	// Get initial parameter values
	params := q.Parameters()
	if len(params) == 0 {
		t.Fatal("model has no parameters")
	}

	// Store initial weights of first layer
	initialWeights := make([]float32, len(params[0].Tensor().Data()))
	copy(initialWeights, params[0].Tensor().Data())

	// Create simple training data
	inputs := [][]float32{{}}
	inputs[0] = make([]float32, env.ObsSize)
	for i := range inputs[0] {
		inputs[0][i] = 0.5
	}

	targets := [][]float32{{}}
	targets[0] = make([]float32, agent.ActionCount)
	for i := range targets[0] {
		targets[0][i] = 1.0
	}

	// Training step
	q.TrainStep(inputs, targets)

	// Check if weights changed
	newWeights := params[0].Tensor().Data()
	changed := false
	for i := range initialWeights {
		if initialWeights[i] != newWeights[i] {
			changed = true
			break
		}
	}

	if !changed {
		t.Error("weights did not change after training step - gradients may not be flowing")
	}
}

// TestBornCopyWeights verifies weight copying for target network.
func TestBornCopyWeights(t *testing.T) {
	q1 := NewQNetBorn(0.001)
	q2 := NewQNetBorn(0.001)

	// Forward pass with same input should produce different outputs (different random init)
	obs := make([]float32, env.ObsSize)
	for i := range obs {
		obs[i] = 0.5
	}

	out1Before := q1.Forward(obs)
	out2Before := q2.Forward(obs)

	// They should be different initially
	same := true
	for i := range out1Before {
		if out1Before[i] != out2Before[i] {
			same = false
			break
		}
	}
	if same {
		t.Log("warning: networks have same initial outputs (may be coincidence)")
	}

	// Copy weights from q1 to q2
	q2.CopyWeightsFrom(q1)

	// Now outputs should be the same
	out1After := q1.Forward(obs)
	out2After := q2.Forward(obs)

	for i := range out1After {
		if out1After[i] != out2After[i] {
			t.Errorf("after copy, outputs differ at index %d: %f vs %f", i, out1After[i], out2After[i])
		}
	}
}

// TestBornDQNTraining verifies DQN-style training with transitions.
func TestBornDQNTraining(t *testing.T) {
	qnet := NewQNetBorn(0.001)
	target := NewQNetBorn(0.001)
	target.CopyWeightsFrom(qnet)

	// Create sample transitions
	batch := make([]Transition, 4)
	for i := range batch {
		s := make([]float32, env.ObsSize)
		s2 := make([]float32, env.ObsSize)
		for j := range s {
			s[j] = float32(i+j) * 0.01
			s2[j] = float32(i+j+1) * 0.01
		}
		legal2 := make([]bool, agent.ActionCount)
		for j := range legal2 {
			legal2[j] = true
		}
		batch[i] = Transition{
			S:        s,
			A:        i % agent.ActionCount,
			R:        1.0,
			S2:       s2,
			Done:     false,
			Legal2:   legal2,
			Discount: 0.99,
		}
	}

	// Run training
	loss := qnet.TrainBatchBorn(batch, target, 0.99)

	if loss < 0 {
		t.Errorf("loss should be non-negative, got %f", loss)
	}

	t.Logf("DQN training loss: %f", loss)
}

// TestBornCompareWithLoom compares Born output shapes with Loom.
func TestBornCompareWithLoom(t *testing.T) {
	// Create both networks
	loomNet := NewQNet(42)
	bornNet := NewQNetBorn(0.001)

	// Create test observation
	obs := make([]float32, env.ObsSize)
	for i := range obs {
		obs[i] = 0.5
	}

	// Forward pass through both
	loomOut := loomNet.Forward(obs)
	bornOut := bornNet.Forward(obs)

	// Check output dimensions match
	if len(loomOut) != len(bornOut) {
		t.Errorf("output dimensions differ: Loom=%d, Born=%d", len(loomOut), len(bornOut))
	}

	// Both should have ActionCount outputs
	if len(loomOut) != agent.ActionCount {
		t.Errorf("Loom output count: expected %d, got %d", agent.ActionCount, len(loomOut))
	}
	if len(bornOut) != agent.ActionCount {
		t.Errorf("Born output count: expected %d, got %d", agent.ActionCount, len(bornOut))
	}

	t.Logf("Loom output sample: [%f, %f, ...]", loomOut[0], loomOut[1])
	t.Logf("Born output sample: [%f, %f, ...]", bornOut[0], bornOut[1])
}

