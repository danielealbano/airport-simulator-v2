package nn

import (
	"github.com/born-ml/born/autodiff"
	"github.com/born-ml/born/backend/cpu"
	"github.com/born-ml/born/nn"
	"github.com/born-ml/born/optim"
	"github.com/born-ml/born/tensor"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/env"
)

// BornBackend is the autodiff-enabled CPU backend type.
type BornBackend = *autodiff.Backend[*cpu.Backend]

// QNetBorn wraps a Born ML neural network for Q-value prediction.
type QNetBorn struct {
	backend   BornBackend
	model     *nn.Sequential[BornBackend]
	criterion *nn.MSELoss[BornBackend]
	optimizer *optim.Adam[BornBackend]
}

// NewQNetBorn creates a new Q-network using Born ML.
// Architecture: Linear(ObsSize→384) -> ReLU -> Linear(384→256) -> ReLU -> Linear(256→128) -> ReLU -> Linear(128→ActionCount)
func NewQNetBorn(lr float32) *QNetBorn {
	obsSize := env.ObsSize
	actionCount := agent.ActionCount

	// Create backend with autodiff
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	// Build model using Sequential
	model := nn.NewSequential[BornBackend](
		nn.NewLinear[BornBackend](obsSize, 384, backend),
		nn.NewReLU[BornBackend](),
		nn.NewLinear[BornBackend](384, 256, backend),
		nn.NewReLU[BornBackend](),
		nn.NewLinear[BornBackend](256, 128, backend),
		nn.NewReLU[BornBackend](),
		nn.NewLinear[BornBackend](128, actionCount, backend),
	)

	// Create loss function
	criterion := nn.NewMSELoss[BornBackend](backend)

	// Create optimizer
	optimizer := optim.NewAdam(model.Parameters(), optim.AdamConfig{
		LR:    lr,
		Betas: [2]float32{0.9, 0.999},
	}, backend)

	return &QNetBorn{
		backend:   backend,
		model:     model,
		criterion: criterion,
		optimizer: optimizer,
	}
}

// Forward computes Q-values for the given observation (single sample).
func (q *QNetBorn) Forward(obs []float32) []float32 {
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
func (q *QNetBorn) ForwardBatch(batch [][]float32) [][]float32 {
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

// TrainStep performs a single training step on a batch.
// Returns the loss value.
func (q *QNetBorn) TrainStep(inputs [][]float32, targets [][]float32) float32 {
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

	// Compute loss
	loss := q.criterion.Forward(output, targetTensor)

	// Stop recording
	q.backend.Tape().StopRecording()

	// Backward pass using autodiff.Backward function
	grads := autodiff.Backward(loss, q.backend)

	// Clear tape for next iteration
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

// TrainBatchBorn performs a DQN training step on a batch of transitions.
// Similar to TrainBatch but using Born ML.
func (q *QNetBorn) TrainBatchBorn(batch []Transition, target *QNetBorn, gamma float64) float32 {
	if len(batch) == 0 {
		return 0
	}

	inputs := make([][]float32, len(batch))
	targets := make([][]float32, len(batch))

	for i, tr := range batch {
		inputs[i] = tr.S

		// Get current Q-values
		qNow := q.Forward(tr.S)

		// Get next state Q-values from target network
		qNext := target.Forward(tr.S2)

		// Max over legal actions in s2
		maxNext := float32(0)
		found := false
		for j := 0; j < agent.ActionCount; j++ {
			if tr.Legal2 != nil && j < len(tr.Legal2) && !tr.Legal2[j] {
				continue
			}
			if !found || qNext[j] > maxNext {
				maxNext = qNext[j]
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

		// Build target vector (copy current Q-values, update chosen action)
		targetVec := make([]float32, agent.ActionCount)
		copy(targetVec, qNow)
		targetVec[tr.A] = bellman

		targets[i] = targetVec
	}

	return q.TrainStep(inputs, targets)
}

// CopyWeightsFrom copies weights from another QNetBorn (for target network sync).
func (q *QNetBorn) CopyWeightsFrom(src *QNetBorn) {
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

// Parameters returns the model parameters.
func (q *QNetBorn) Parameters() []*nn.Parameter[BornBackend] {
	return q.model.Parameters()
}

// pseudoHuberLoss computes Pseudo-Huber loss between predictions and targets.
// delta controls the quadratic-to-linear transition. A common value is 1.0.
// Both tensors should have the same shape.
func (q *QNetBorn) pseudoHuberLoss(predictions, targets *tensor.Tensor[float32, BornBackend], delta float32) *tensor.Tensor[float32, BornBackend] {
	// Guard against zero/tiny delta
	if delta < 1e-6 {
		delta = 1e-6
	}

	// diff = predictions - targets
	diff := predictions.Sub(targets)

	// scaled = diff / delta
	scaled := diff.DivScalar(delta)

	// squared = scaled^2
	squared := scaled.Mul(scaled)

	// inner = 1 + squared
	inner := squared.AddScalar(float32(1.0))

	// sqrt_inner = sqrt(1 + (x/delta)^2)
	sqrtInner := inner.Sqrt()

	// loss_per_element = delta^2 * (sqrt(...) - 1)
	lossPerElement := sqrtInner.AddScalar(float32(-1.0)).MulScalar(delta * delta)

	// Mean over all elements (reduce all dims)
	shape := lossPerElement.Shape()
	result := lossPerElement
	for dim := len(shape) - 1; dim >= 0; dim-- {
		result = result.MeanDim(dim, false)
	}

	return result
}

// TrainStepHuber performs a training step using Pseudo-Huber loss.
// Returns the loss value.
func (q *QNetBorn) TrainStepHuber(inputs [][]float32, targets [][]float32, delta float32) float32 {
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

	// Stop recording
	q.backend.Tape().StopRecording()

	// Backward pass
	grads := autodiff.Backward(loss, q.backend)

	// Clear tape for next iteration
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

// TrainBatchDoubleDQN performs Double DQN training with MSE loss.
// Online network selects the best action, target network evaluates it.
func (q *QNetBorn) TrainBatchDoubleDQN(batch []Transition, target *QNetBorn, gamma float32) float32 {
	if len(batch) == 0 {
		return 0
	}

	inputs := make([][]float32, len(batch))
	targets := make([][]float32, len(batch))

	for i, tr := range batch {
		inputs[i] = tr.S
		qNow := q.Forward(tr.S)

		bellman := tr.R
		if !tr.Done {
			// Online network selects the best action
			qNextOnline := q.Forward(tr.S2)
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
				qNextTarget := target.Forward(tr.S2)
				bellman = tr.R + gamma*qNextTarget[bestAction]
			}
		}

		targetVec := make([]float32, agent.ActionCount)
		copy(targetVec, qNow)
		targetVec[tr.A] = bellman
		targets[i] = targetVec
	}

	return q.TrainStep(inputs, targets)
}

// TrainBatchDoubleDQNHuber performs Double DQN training with Pseudo-Huber loss.
// Online network selects the best action, target network evaluates it.
func (q *QNetBorn) TrainBatchDoubleDQNHuber(batch []Transition, target *QNetBorn, gamma float32, delta float32) float32 {
	if len(batch) == 0 {
		return 0
	}

	inputs := make([][]float32, len(batch))
	targets := make([][]float32, len(batch))

	for i, tr := range batch {
		inputs[i] = tr.S
		qNow := q.Forward(tr.S)

		bellman := tr.R
		if !tr.Done {
			// Online network selects the best action
			qNextOnline := q.Forward(tr.S2)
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
				qNextTarget := target.Forward(tr.S2)
				bellman = tr.R + gamma*qNextTarget[bestAction]
			}
		}

		targetVec := make([]float32, agent.ActionCount)
		copy(targetVec, qNow)
		targetVec[tr.A] = bellman
		targets[i] = targetVec
	}

	return q.TrainStepHuber(inputs, targets, delta)
}
