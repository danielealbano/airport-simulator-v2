package nn

import (
	"math"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/env"
	"github.com/openfluke/loom/nn"
)

// QNet wraps a LOOM neural network for Q-value prediction.
type QNet struct {
	Net *nn.Network
}

// NewQNet creates a new Q-network.
// Architecture: Dense(ObsSize→384) -> Dense(384→256) -> Dense(256→128) -> Dense(128→ActionCount)
// Input: 32 (self) + 30 actions × 5 dims = 182 floats
// Output: 30 Q-values (one per action)
func NewQNet(seed int64) *QNet {
	rand.Seed(seed)

	obsSize := env.ObsSize // 182
	actionCount := agent.ActionCount

	net := nn.NewNetwork(obsSize, 1, 1, 4)
	net.BatchSize = 1

	// Layer 0: Dense projection (wider for better feature extraction)
	net.SetLayer(0, 0, 0, nn.InitDenseLayer(obsSize, 384, nn.ActivationLeakyReLU))

	// Layer 1: Dense hidden
	net.SetLayer(0, 0, 1, nn.InitDenseLayer(384, 256, nn.ActivationLeakyReLU))

	// Layer 2: Dense hidden
	net.SetLayer(0, 0, 2, nn.InitDenseLayer(256, 128, nn.ActivationLeakyReLU))

	// Layer 3: Output Q-values
	net.SetLayer(0, 0, 3, nn.InitDenseLayer(128, actionCount, nn.ActivationScaledReLU))

	return &QNet{Net: net}
}

// Forward computes Q-values for the given observation.
func (q *QNet) Forward(obs []float32) []float32 {
	out, _ := q.Net.ForwardCPU(obs)
	return out
}

// Save saves the model to disk.
func (q *QNet) Save(path string, name string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	q.Net.SaveModel(path, name)
	return nil
}

// Load loads a model from disk.
func Load(path, name string) (*QNet, error) {
	net, err := nn.LoadModel(path, name)
	if err != nil {
		return nil, err
	}
	return &QNet{Net: net}, nil
}

// ArgmaxMasked returns the index of the maximum Q-value among legal actions.
func ArgmaxMasked(qvals []float32, legal []bool) int {
	best := -1
	bestV := float32(-math.MaxFloat32)
	for i := 0; i < len(qvals) && i < len(legal); i++ {
		if !legal[i] {
			continue
		}
		if best == -1 || qvals[i] > bestV {
			best = i
			bestV = qvals[i]
		}
	}
	if best == -1 {
		return int(agent.ActWait)
	}
	return best
}

// EpsilonGreedy selects an action using epsilon-greedy exploration.
func EpsilonGreedy(qvals []float32, legal []bool, eps float32, r *rand.Rand) int {
	if r.Float32() < eps {
		// Random legal action
		var opts []int
		for i := 0; i < len(legal); i++ {
			if legal[i] {
				opts = append(opts, i)
			}
		}
		if len(opts) == 0 {
			return int(agent.ActWait)
		}
		return opts[r.Intn(len(opts))]
	}
	return ArgmaxMasked(qvals, legal)
}

// TrainConfig holds configuration for a training step.
type TrainConfig struct {
	LearningRate float64
	GradientClip float64
}

// TrainBatch performs a single training step on a batch of transitions.
// Returns the loss value and any error that occurred.
func (q *QNet) TrainBatch(batch []Transition, target *QNet, gamma float64, cfg TrainConfig) (float32, error) {
	tb := make([]nn.TrainingBatch, 0, len(batch))

	for _, tr := range batch {
		qNow := q.Forward(tr.S)
		qNext := target.Forward(tr.S2)

		// Max over legal actions in s2
		maxNext := float32(0)
		found := false
		for i := 0; i < agent.ActionCount; i++ {
			if tr.Legal2 != nil && i < len(tr.Legal2) && !tr.Legal2[i] {
				continue
			}
			if !found || qNext[i] > maxNext {
				maxNext = qNext[i]
				found = true
			}
		}
		if !found {
			maxNext = 0
		}

		// Bellman target
		bellman := tr.R
		if !tr.Done {
			bellman = tr.R + tr.Discount*maxNext
		}

		// Build target vector
		targetVec := make([]float32, agent.ActionCount)
		copy(targetVec, qNow)
		targetVec[tr.A] = bellman

		tb = append(tb, nn.TrainingBatch{
			Input:  tr.S,
			Target: targetVec,
		})
	}

	trainCfg := &nn.TrainingConfig{
		Epochs:          1,
		LearningRate:    float32(cfg.LearningRate),
		UseGPU:          false,
		PrintEveryBatch: 0,
		GradientClip:    float32(cfg.GradientClip),
		LossType:        "mse",
		Verbose:         false,
	}

	result, err := q.Net.Train(tb, trainCfg)
	if err != nil {
		return 0, err
	}
	return float32(result.FinalLoss), nil
}

// SyncTarget saves the current network and loads it as a new target network.
func (q *QNet) SyncTarget(tmpPath string) (*QNet, error) {
	if err := q.Save(tmpPath, "qnet"); err != nil {
		return nil, err
	}
	return Load(tmpPath, "qnet")
}

