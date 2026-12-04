package nn

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/born-ml/born/autodiff"
	"github.com/born-ml/born/backend/cpu"
	born_nn "github.com/born-ml/born/nn"
	"github.com/born-ml/born/tensor"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

// BornBackend is the autodiff-enabled backend type.
type BornBackend = *autodiff.Backend[*cpu.Backend]

// QNet wraps a Born ML neural network for Q-value prediction.
type QNet struct {
	backend   BornBackend
	model     *born_nn.Sequential[BornBackend]
	optimizer *Adam[BornBackend]
	lr        float32
	useGPU    bool
}

// NewQNet creates a new Q-network using Born ML.
// Architecture: Linear(ObsSize→384) -> ReLU -> Linear(384→256) -> ReLU -> Linear(256→128) -> ReLU -> Linear(128→ActionCount)
func NewQNet(lr float32, useGPU bool) *QNet {
	obsSize := env.ObsSize
	actionCount := agent.ActionCount

	// Create backend with autodiff
	// Note: GPU support via WebGPU would require different backend type
	// For now, CPU backend is used; GPU flag is stored for future use
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	// Build model using Sequential
	model := born_nn.NewSequential[BornBackend](
		born_nn.NewLinear[BornBackend](obsSize, 384, backend),
		born_nn.NewReLU[BornBackend](),
		born_nn.NewLinear[BornBackend](384, 256, backend),
		born_nn.NewReLU[BornBackend](),
		born_nn.NewLinear[BornBackend](256, 128, backend),
		born_nn.NewReLU[BornBackend](),
		born_nn.NewLinear[BornBackend](128, actionCount, backend),
	)

	// Create optimizer
	optimizer := NewAdam(model.Parameters(), AdamConfig{
		LR:    lr,
		Betas: [2]float32{0.9, 0.999},
	}, backend)

	return &QNet{
		backend:   backend,
		model:     model,
		optimizer: optimizer,
		lr:        lr,
		useGPU:    useGPU,
	}
}

// Forward computes Q-values for the given observation (single sample).
func (q *QNet) Forward(obs []float32) []float32 {
	// Create input tensor [1, obsSize]
	input, err := tensor.FromSlice(obs, tensor.Shape{1, len(obs)}, q.backend)
	if err != nil {
		return make([]float32, agent.ActionCount)
	}

	// Forward pass
	output := q.model.Forward(input)

	// Extract output values using Data()
	return output.Data()
}

// ForwardBatch computes Q-values for a batch of observations.
func (q *QNet) ForwardBatch(batch [][]float32) [][]float32 {
	if len(batch) == 0 {
		return nil
	}

	batchSize := len(batch)
	obsSize := len(batch[0])

	// Flatten batch into single slice
	flat := make([]float32, batchSize*obsSize)
	for i, obs := range batch {
		copy(flat[i*obsSize:], obs)
	}

	// Create input tensor [batchSize, obsSize]
	input, err := tensor.FromSlice(flat, tensor.Shape{batchSize, obsSize}, q.backend)
	if err != nil {
		return nil
	}

	// Forward pass
	output := q.model.Forward(input)

	// Extract output values
	outFlat := output.Data()
	actionCount := agent.ActionCount

	// Reshape to batch
	result := make([][]float32, batchSize)
	for i := 0; i < batchSize; i++ {
		result[i] = make([]float32, actionCount)
		copy(result[i], outFlat[i*actionCount:(i+1)*actionCount])
	}

	return result
}

// TrainBatch performs Double DQN training with Pseudo-Huber loss.
// Online network selects the best action, target network evaluates it.
// Note: gamma is not passed here because tr.Discount already contains
// the pre-computed variable-time discount factor gamma^(dt/baseStep).
func (q *QNet) TrainBatch(batch []Transition, target *QNet, delta float32) float32 {
	if len(batch) == 0 {
		return 0
	}

	batchSize := len(batch)

	// Collect all states upfront for batch processing
	states := make([][]float32, batchSize)
	nextStates := make([][]float32, batchSize)
	for i, tr := range batch {
		states[i] = tr.S
		nextStates[i] = tr.S2
	}

	// 3 batch forwards total instead of O(batch) individual forwards
	qNowBatch := q.ForwardBatch(states)
	qNextOnlineBatch := q.ForwardBatch(nextStates)
	qNextTargetBatch := target.ForwardBatch(nextStates)

	inputs := make([][]float32, batchSize)
	targets := make([][]float32, batchSize)

	for i, tr := range batch {
		inputs[i] = tr.S
		qNow := qNowBatch[i]

		bellman := tr.R
		if !tr.Done {
			// Online network selects the best action
			qNextOnline := qNextOnlineBatch[i]
			bestAction := -1
			bestQ := float32(-3.4e38)
			for a := 0; a < agent.ActionCount; a++ {
				if tr.Legal2 != nil && a < len(tr.Legal2) && !tr.Legal2[a] {
					continue
				}
				if qNextOnline[a] > bestQ {
					bestQ = qNextOnline[a]
					bestAction = a
				}
			}
			// Target network evaluates that action
			if bestAction >= 0 {
				qNextTarget := qNextTargetBatch[i]
				bellman = tr.R + tr.Discount*qNextTarget[bestAction]
			}
		}

		targetVec := make([]float32, agent.ActionCount)
		copy(targetVec, qNow)
		targetVec[tr.A] = bellman
		targets[i] = targetVec
	}

	return q.trainStepHuber(inputs, targets, delta)
}

// trainStepHuber performs a training step using Pseudo-Huber loss.
func (q *QNet) trainStepHuber(inputs [][]float32, targets [][]float32, delta float32) float32 {
	if len(inputs) == 0 {
		return 0
	}

	batchSize := len(inputs)
	obsSize := len(inputs[0])
	actionCount := len(targets[0])

	// Flatten inputs
	flatInputs := make([]float32, batchSize*obsSize)
	for i, inp := range inputs {
		copy(flatInputs[i*obsSize:], inp)
	}

	// Flatten targets
	flatTargets := make([]float32, batchSize*actionCount)
	for i, tgt := range targets {
		copy(flatTargets[i*actionCount:], tgt)
	}

	// Create tensors
	inputTensor, err := tensor.FromSlice(flatInputs, tensor.Shape{batchSize, obsSize}, q.backend)
	if err != nil {
		return 0
	}
	targetTensor, err := tensor.FromSlice(flatTargets, tensor.Shape{batchSize, actionCount}, q.backend)
	if err != nil {
		return 0
	}

	// Start recording for gradient computation
	q.backend.Tape().StartRecording()

	// Forward pass
	output := q.model.Forward(inputTensor)

	// Compute Pseudo-Huber loss
	loss := q.pseudoHuberLoss(output, targetTensor, delta)

	// Backward pass (must happen while tape is still recording)
	grads := autodiff.Backward(loss, q.backend)

	// Clear tape for next iteration (StopRecording not needed before Clear)
	q.backend.Tape().Clear()

	// Optimizer step
	q.optimizer.Step(grads)

	// Return loss value
	lossData := loss.Data()
	if len(lossData) > 0 {
		return lossData[0]
	}
	return 0
}

// pseudoHuberLoss computes Pseudo-Huber loss between predictions and targets.
// NOTE: Born's DivScalar/AddScalar/MulScalar break gradient tracking.
// This implementation avoids scalar ops by using tensor ops with broadcast.
func (q *QNet) pseudoHuberLoss(predictions, targets *tensor.Tensor[float32, BornBackend], delta float32) *tensor.Tensor[float32, BornBackend] {
	// Guard against zero/tiny delta
	if delta < 1e-6 {
		delta = 1e-6
	}

	// diff = predictions - targets
	diff := predictions.Sub(targets)

	// Create scalar tensors for delta operations
	shape := predictions.Shape()
	numElements := 1
	for _, d := range shape {
		numElements *= d
	}

	// invDelta tensor (1/delta for each element)
	invDeltaData := make([]float32, numElements)
	invDelta := float32(1.0) / delta
	for i := range invDeltaData {
		invDeltaData[i] = invDelta
	}
	invDeltaTensor, _ := tensor.FromSlice(invDeltaData, shape, q.backend)

	// ones tensor
	onesData := make([]float32, numElements)
	for i := range onesData {
		onesData[i] = 1.0
	}
	onesTensor, _ := tensor.FromSlice(onesData, shape, q.backend)

	// deltaSquared tensor
	deltaSqData := make([]float32, numElements)
	deltaSq := delta * delta
	for i := range deltaSqData {
		deltaSqData[i] = deltaSq
	}
	deltaSqTensor, _ := tensor.FromSlice(deltaSqData, shape, q.backend)

	// scaled = diff * (1/delta)
	scaled := diff.Mul(invDeltaTensor)

	// squared = scaled^2
	squared := scaled.Mul(scaled)

	// inner = 1 + squared
	inner := squared.Add(onesTensor)

	// sqrt_inner = sqrt(1 + (x/delta)^2)
	sqrtInner := inner.Sqrt()

	// (sqrt(...) - 1)
	sqrtMinusOne := sqrtInner.Sub(onesTensor)

	// loss_per_element = delta^2 * (sqrt(...) - 1)
	lossPerElement := sqrtMinusOne.Mul(deltaSqTensor)

	// Mean over all elements (reduce all dims)
	result := lossPerElement
	for dim := len(shape) - 1; dim >= 0; dim-- {
		result = result.MeanDim(dim, false)
	}

	return result
}

// SyncTarget creates a copy of the network for use as a target network.
// This is an in-memory operation without file I/O.
// Deprecated: Use NewQNet once + SyncWeightsTo for better performance.
func (q *QNet) SyncTarget() *QNet {
	target := NewQNet(q.lr, q.useGPU)
	target.copyWeightsFrom(q)
	return target
}

// SyncWeightsTo copies weights to an existing target network.
// More efficient than SyncTarget() as it reuses the existing network.
func (q *QNet) SyncWeightsTo(target *QNet) {
	target.copyWeightsFrom(q)
}

// copyWeightsFrom copies weights from another QNet.
func (q *QNet) copyWeightsFrom(src *QNet) {
	srcParams := src.model.Parameters()
	dstParams := q.model.Parameters()

	for i := range srcParams {
		if i < len(dstParams) {
			srcData := srcParams[i].Tensor().Data()
			dstData := dstParams[i].Tensor().Data()
			copy(dstData, srcData)
		}
	}
}

// Save saves the model and Adam optimizer state to disk.
// Uses JSON format to serialize weights and optimizer state for portability.
func (q *QNet) Save(path string, epoch int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	// Extract all weights
	params := q.model.Parameters()
	weights := make([][]float32, len(params))
	for i, p := range params {
		weights[i] = make([]float32, len(p.Tensor().Data()))
		copy(weights[i], p.Tensor().Data())
	}

	// Extract Adam state (t, m, v)
	adamState := q.optimizer.StateDict()
	adamStateJSON := make(map[string]interface{})
	for k, raw := range adamState {
		shape := raw.Shape()
		shapeInts := make([]int, len(shape))
		copy(shapeInts, shape)
		data := raw.AsFloat32()
		dataCopy := make([]float32, len(data))
		copy(dataCopy, data)
		adamStateJSON[k] = map[string]interface{}{
			"shape": shapeInts,
			"data":  dataCopy,
		}
	}

	// Create checkpoint data
	checkpoint := map[string]interface{}{
		"epoch":      epoch,
		"lr":         q.lr,
		"use_gpu":    q.useGPU,
		"weights":    weights,
		"adam_state": adamStateJSON,
	}

	data, err := json.Marshal(checkpoint)
	if err != nil {
		return fmt.Errorf("failed to marshal checkpoint: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write checkpoint: %w", err)
	}

	return nil
}

// Load loads a model from disk.
// Returns the model, the epoch it was saved at, and any error.
// Backward compatible: if adam_state is missing (legacy checkpoint), Adam starts fresh.
func Load(path string, lr float32, useGPU bool) (*QNet, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to read checkpoint: %w", err)
	}

	var checkpoint map[string]interface{}
	if err := json.Unmarshal(data, &checkpoint); err != nil {
		return nil, 0, fmt.Errorf("failed to unmarshal checkpoint: %w", err)
	}

	// Create a new network
	q := NewQNet(lr, useGPU)

	// Load weights
	weightsRaw, ok := checkpoint["weights"].([]interface{})
	if !ok {
		return nil, 0, fmt.Errorf("invalid weights format in checkpoint")
	}

	params := q.model.Parameters()
	for i, p := range params {
		if i >= len(weightsRaw) {
			break
		}
		layerWeights, ok := weightsRaw[i].([]interface{})
		if !ok {
			continue
		}
		dstData := p.Tensor().Data()
		for j := range dstData {
			if j < len(layerWeights) {
				if v, ok := layerWeights[j].(float64); ok {
					dstData[j] = float32(v)
				}
			}
		}
	}

	// Restore Adam state if present (backward compatible with old checkpoints)
	if adamStateRaw, ok := checkpoint["adam_state"].(map[string]interface{}); ok {
		stateDict := parseAdamStateDict(adamStateRaw, q.backend)
		if len(stateDict) > 0 {
			_ = q.optimizer.LoadStateDict(stateDict)
		}
	}

	// Get epoch
	epoch := 0
	if e, ok := checkpoint["epoch"].(float64); ok {
		epoch = int(e)
	}

	return q, epoch, nil
}

// parseAdamStateDict converts JSON map back to map[string]*tensor.RawTensor.
func parseAdamStateDict(raw map[string]interface{}, backend BornBackend) map[string]*tensor.RawTensor {
	stateDict := make(map[string]*tensor.RawTensor)

	for k, v := range raw {
		m, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		shapeRaw, ok := m["shape"].([]interface{})
		if !ok {
			continue
		}
		dataRaw, ok := m["data"].([]interface{})
		if !ok {
			continue
		}

		shape := make(tensor.Shape, len(shapeRaw))
		for i, d := range shapeRaw {
			if f, ok := d.(float64); ok {
				shape[i] = int(f)
			}
		}

		data := make([]float32, len(dataRaw))
		for i, d := range dataRaw {
			if f, ok := d.(float64); ok {
				data[i] = float32(f)
			}
		}

		rawTensor, err := tensor.NewRaw(shape, tensor.Float32, tensor.CPU)
		if err != nil {
			continue
		}
		copy(rawTensor.AsFloat32(), data)
		stateDict[k] = rawTensor
	}

	return stateDict
}

// Parameters returns the model parameters.
func (q *QNet) Parameters() []*born_nn.Parameter[BornBackend] {
	return q.model.Parameters()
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
