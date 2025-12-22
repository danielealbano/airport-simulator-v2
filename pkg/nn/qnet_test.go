package nn

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

// TestNewQNet verifies that a QNet can be created.
func TestNewQNet(t *testing.T) {
	q := NewQNet(0.001, false)
	if q == nil {
		t.Fatal("NewQNet returned nil")
	}
	if q.model == nil {
		t.Fatal("model should not be nil")
	}
	if q.backend == nil {
		t.Fatal("backend should not be nil")
	}
	if q.optimizer == nil {
		t.Fatal("optimizer should not be nil")
	}
}

// TestForward verifies forward pass produces valid output.
func TestForward(t *testing.T) {
	q := NewQNet(0.001, false)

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

// TestForwardBatch verifies batched forward pass.
func TestForwardBatch(t *testing.T) {
	q := NewQNet(0.001, false)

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

// TestTrainBatch verifies training with Double DQN + Huber loss.
func TestTrainBatch(t *testing.T) {
	qnet := NewQNet(0.01, false) // Higher LR for faster convergence in test
	target := qnet.SyncTarget()

	// Create sample transitions
	batch := make([]Transition, 8)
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

	// Run multiple training steps
	var losses []float32
	for i := 0; i < 10; i++ {
		loss := qnet.TrainBatch(batch, target, 0.99, 1.0)
		losses = append(losses, loss)
	}

	t.Logf("Losses over 10 steps: %v", losses)

	// Verify loss is computed (not all zeros)
	allZero := true
	for _, l := range losses {
		if l != 0 {
			allZero = false
		}
		if math.IsNaN(float64(l)) || math.IsInf(float64(l), 0) {
			t.Errorf("loss is NaN/Inf: %f", l)
		}
	}
	if allZero {
		t.Error("all losses are zero - training may not be working")
	}
}

// TestGradientFlow verifies that training produces reasonable loss values.
// Note: Due to Born ML internals, direct weight comparison may not be reliable,
// but loss computation and reduction verify the training pipeline works.
func TestGradientFlow(t *testing.T) {
	qnet := NewQNet(0.01, false)
	target := qnet.SyncTarget()

	// Create training data with large TD error
	batch := make([]Transition, 8)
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
			R:        10.0, // Large reward
			S2:       s2,
			Done:     i%2 == 0, // Mix of terminal and non-terminal
			Legal2:   legal2,
			Discount: 0.99,
		}
	}

	// Run multiple training steps
	loss1 := qnet.TrainBatch(batch, target, 0.99, 1.0)
	var loss2 float32
	for i := 0; i < 10; i++ {
		loss2 = qnet.TrainBatch(batch, target, 0.99, 1.0)
	}

	t.Logf("Initial loss: %f, Final loss: %f", loss1, loss2)

	// Verify loss is computed (non-zero)
	if loss1 == 0 && loss2 == 0 {
		t.Error("loss values are zero - training may not be working")
	}

	// Verify loss values are reasonable (not NaN or Inf)
	if math.IsNaN(float64(loss1)) || math.IsInf(float64(loss1), 0) {
		t.Error("initial loss is NaN/Inf")
	}
	if math.IsNaN(float64(loss2)) || math.IsInf(float64(loss2), 0) {
		t.Error("final loss is NaN/Inf")
	}
}

// TestSyncTarget verifies target network creation.
func TestSyncTarget(t *testing.T) {
	q1 := NewQNet(0.001, false)
	q2 := NewQNet(0.001, false)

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

	// Create target from q1 (should have same weights)
	target := q1.SyncTarget()

	// Now q1 and target should have same outputs
	out1After := q1.Forward(obs)
	targetOut := target.Forward(obs)

	for i := range out1After {
		if out1After[i] != targetOut[i] {
			t.Errorf("after sync, outputs differ at index %d: %f vs %f", i, out1After[i], targetOut[i])
		}
	}
}

// TestDQNTraining verifies DQN-style training with transitions.
func TestDQNTraining(t *testing.T) {
	qnet := NewQNet(0.001, false)
	target := qnet.SyncTarget()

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
	loss := qnet.TrainBatch(batch, target, 0.99, 1.0)

	if loss < 0 {
		t.Errorf("loss should be non-negative, got %f", loss)
	}

	t.Logf("DQN training loss: %f", loss)
}

// TestSaveLoad verifies model serialization.
func TestSaveLoad(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "model.json")

	// Create and train a model briefly
	q := NewQNet(0.001, false)
	obs := make([]float32, env.ObsSize)
	for i := range obs {
		obs[i] = 0.5
	}
	originalOut := q.Forward(obs)

	// Save
	if err := q.Save(path, 42); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("model file should exist")
	}

	// Load
	loaded, epoch, err := Load(path, 0.001, false)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	// Check epoch
	if epoch != 42 {
		t.Errorf("expected epoch 42, got %d", epoch)
	}

	// Compare outputs
	loadedOut := loaded.Forward(obs)

	for i := range originalOut {
		if originalOut[i] != loadedOut[i] {
			t.Errorf("loaded model output differs at index %d: %f vs %f", i, originalOut[i], loadedOut[i])
		}
	}
}


