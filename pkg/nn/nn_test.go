package nn

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

func TestReplay_Add(t *testing.T) {
	r := NewReplay(10, 42)

	for i := 0; i < 5; i++ {
		r.Add(Transition{A: i})
	}

	if r.Len() != 5 {
		t.Errorf("expected 5 transitions, got %d", r.Len())
	}
}

func TestReplay_Overflow(t *testing.T) {
	r := NewReplay(5, 42)

	for i := 0; i < 10; i++ {
		r.Add(Transition{A: i})
	}

	if r.Len() != 5 {
		t.Errorf("should not exceed capacity, got %d", r.Len())
	}
	if !r.IsFull() {
		t.Error("buffer should be full")
	}
}

func TestReplay_Sample(t *testing.T) {
	r := NewReplay(100, 42)

	for i := 0; i < 50; i++ {
		r.Add(Transition{A: i})
	}

	sample := r.Sample(10)
	if len(sample) != 10 {
		t.Errorf("expected 10 samples, got %d", len(sample))
	}
}

func TestReplay_Clear(t *testing.T) {
	r := NewReplay(10, 42)

	for i := 0; i < 5; i++ {
		r.Add(Transition{A: i})
	}

	r.Clear()

	if r.Len() != 0 {
		t.Error("buffer should be empty after clear")
	}
}

func TestArgmaxMasked(t *testing.T) {
	qvals := []float32{0.1, 0.5, 0.3, 0.8, 0.2}
	legal := []bool{true, false, true, true, false}

	best := ArgmaxMasked(qvals, legal)

	if best != 3 {
		t.Errorf("expected action 3 (highest legal), got %d", best)
	}
}

func TestArgmaxMasked_AllIllegal(t *testing.T) {
	qvals := []float32{0.1, 0.5, 0.3}
	legal := []bool{false, false, false}

	best := ArgmaxMasked(qvals, legal)

	if best != int(agent.ActWait) {
		t.Errorf("should return ActWait when no legal actions")
	}
}

func TestEpsilonGreedy_Exploration(t *testing.T) {
	qvals := make([]float32, agent.ActionCount)
	qvals[0] = 100.0 // Make ActProgress clearly best

	legal := make([]bool, agent.ActionCount)
	for i := range legal {
		legal[i] = true
	}

	// With eps=1.0, should always explore
	counts := make(map[int]int)
	r := NewReplay(1, 12345).rand

	for i := 0; i < 1000; i++ {
		a := EpsilonGreedy(qvals, legal, 1.0, r)
		counts[a]++
	}

	// Should have selected multiple actions
	if len(counts) < 5 {
		t.Error("exploration should select various actions")
	}
}

func TestEpsilonGreedy_Exploitation(t *testing.T) {
	qvals := make([]float32, agent.ActionCount)
	qvals[2] = 100.0 // Make action 2 clearly best

	legal := make([]bool, agent.ActionCount)
	for i := range legal {
		legal[i] = true
	}

	// With eps=0.0, should always exploit
	r := NewReplay(1, 12345).rand

	for i := 0; i < 100; i++ {
		a := EpsilonGreedy(qvals, legal, 0.0, r)
		if a != 2 {
			t.Error("exploitation should always select best action")
		}
	}
}

func TestNewQNet(t *testing.T) {
	q := NewQNet(42)

	if q.Net == nil {
		t.Fatal("network should not be nil")
	}
}

func TestQNet_Forward(t *testing.T) {
	q := NewQNet(42)

	obs := make([]float32, env.ObsSize)
	for i := range obs {
		obs[i] = 0.5
	}

	out := q.Forward(obs)

	if len(out) != agent.ActionCount {
		t.Errorf("expected %d outputs, got %d", agent.ActionCount, len(out))
	}
}

func TestQNet_SaveLoad(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "model.json")

	q := NewQNet(42)
	obs := make([]float32, env.ObsSize)
	for i := range obs {
		obs[i] = 0.5
	}
	original := q.Forward(obs)

	// Save
	if err := q.Save(path, "qnet"); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("model file should exist")
	}

	// Load
	loaded, err := Load(path, "qnet")
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	// Compare outputs
	loaded_out := loaded.Forward(obs)

	for i := range original {
		if original[i] != loaded_out[i] {
			t.Errorf("loaded model output differs at index %d", i)
		}
	}
}

func TestQNet_SyncTarget(t *testing.T) {
	tmpDir := t.TempDir()
	tmpPath := filepath.Join(tmpDir, "target.json")

	q := NewQNet(42)

	target, err := q.SyncTarget(tmpPath)
	if err != nil {
		t.Fatalf("sync target failed: %v", err)
	}

	if target == nil {
		t.Fatal("target should not be nil")
	}

	// Outputs should match
	obs := make([]float32, env.ObsSize)
	for i := range obs {
		obs[i] = 0.5
	}

	qOut := q.Forward(obs)
	targetOut := target.Forward(obs)

	for i := range qOut {
		if qOut[i] != targetOut[i] {
			t.Errorf("target output differs at index %d", i)
		}
	}
}

func TestObsSize(t *testing.T) {
	// Verify observation size matches plan: 15 entities × 24 dims = 360 (1 self + 14 actions including smoke)
	expected := 15 * 24
	if env.ObsSize != expected {
		t.Errorf("ObsSize should be %d, got %d", expected, env.ObsSize)
	}
}

