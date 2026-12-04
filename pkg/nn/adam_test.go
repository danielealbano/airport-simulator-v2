package nn

import (
	"testing"

	"github.com/born-ml/born/autodiff"
	"github.com/born-ml/born/backend/cpu"
	"github.com/born-ml/born/nn"
	"github.com/born-ml/born/tensor"
)

func TestAdamConfig_Defaults(t *testing.T) {
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	// Create a simple parameter for testing
	paramTensor := tensor.Zeros[float32](tensor.Shape{2, 2}, backend)
	param := nn.NewParameter("test", paramTensor)
	params := []*nn.Parameter[BornBackend]{param}

	// Create Adam with zero config (should use defaults)
	adam := NewAdam(params, AdamConfig{}, backend)

	if adam.GetLR() != 0.001 {
		t.Errorf("expected default LR 0.001, got %f", adam.GetLR())
	}
	if adam.beta1 != 0.9 {
		t.Errorf("expected default beta1 0.9, got %f", adam.beta1)
	}
	if adam.beta2 != 0.999 {
		t.Errorf("expected default beta2 0.999, got %f", adam.beta2)
	}
	if adam.eps != 1e-8 {
		t.Errorf("expected default eps 1e-8, got %f", adam.eps)
	}
	if adam.GetTimestep() != 0 {
		t.Errorf("expected initial timestep 0, got %d", adam.GetTimestep())
	}
}

func TestAdamConfig_Custom(t *testing.T) {
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	paramTensor := tensor.Zeros[float32](tensor.Shape{2, 2}, backend)
	param := nn.NewParameter("test", paramTensor)
	params := []*nn.Parameter[BornBackend]{param}

	config := AdamConfig{
		LR:    0.01,
		Betas: [2]float32{0.8, 0.99},
		Eps:   1e-6,
	}
	adam := NewAdam(params, config, backend)

	if adam.GetLR() != 0.01 {
		t.Errorf("expected LR 0.01, got %f", adam.GetLR())
	}
	if adam.beta1 != 0.8 {
		t.Errorf("expected beta1 0.8, got %f", adam.beta1)
	}
	if adam.beta2 != 0.99 {
		t.Errorf("expected beta2 0.99, got %f", adam.beta2)
	}
	if adam.eps != 1e-6 {
		t.Errorf("expected eps 1e-6, got %f", adam.eps)
	}
}

func TestAdam_SetLR(t *testing.T) {
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	paramTensor := tensor.Zeros[float32](tensor.Shape{2, 2}, backend)
	param := nn.NewParameter("test", paramTensor)
	params := []*nn.Parameter[BornBackend]{param}

	adam := NewAdam(params, AdamConfig{LR: 0.001}, backend)

	adam.SetLR(0.0001)
	if adam.GetLR() != 0.0001 {
		t.Errorf("expected LR 0.0001 after SetLR, got %f", adam.GetLR())
	}
}

func TestAdam_SetTimestep(t *testing.T) {
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	paramTensor := tensor.Zeros[float32](tensor.Shape{2, 2}, backend)
	param := nn.NewParameter("test", paramTensor)
	params := []*nn.Parameter[BornBackend]{param}

	adam := NewAdam(params, AdamConfig{}, backend)

	if adam.GetTimestep() != 0 {
		t.Errorf("expected initial timestep 0, got %d", adam.GetTimestep())
	}

	adam.SetTimestep(100)
	if adam.GetTimestep() != 100 {
		t.Errorf("expected timestep 100 after SetTimestep, got %d", adam.GetTimestep())
	}

	adam.SetTimestep(500)
	if adam.GetTimestep() != 500 {
		t.Errorf("expected timestep 500 after SetTimestep, got %d", adam.GetTimestep())
	}
}

func TestAdam_StateDict_Timestep(t *testing.T) {
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	// Create parameter
	paramData := []float32{1.0, 2.0, 3.0, 4.0}
	paramTensor, _ := tensor.FromSlice(paramData, tensor.Shape{2, 2}, backend)
	param := nn.NewParameter("test", paramTensor)
	params := []*nn.Parameter[BornBackend]{param}

	// Create Adam and set timestep
	adam := NewAdam(params, AdamConfig{LR: 0.001}, backend)
	adam.SetTimestep(42)

	// Get state dict
	stateDict := adam.StateDict()

	// Check timestep is saved
	tRaw, exists := stateDict["t"]
	if !exists {
		t.Fatal("expected 't' key in state dict")
	}
	tVal := int(tRaw.AsFloat32()[0])
	if tVal != 42 {
		t.Errorf("expected timestep 42 in state dict, got %d", tVal)
	}
}

func TestAdam_LoadStateDict_Timestep(t *testing.T) {
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	// Create parameter
	paramData := []float32{1.0, 2.0, 3.0, 4.0}
	paramTensor, _ := tensor.FromSlice(paramData, tensor.Shape{2, 2}, backend)
	param := nn.NewParameter("test", paramTensor)
	params := []*nn.Parameter[BornBackend]{param}

	// Create first Adam with timestep 42
	adam1 := NewAdam(params, AdamConfig{LR: 0.001}, backend)
	adam1.SetTimestep(42)

	// Get state dict
	stateDict := adam1.StateDict()

	// Create second Adam and load state
	adam2 := NewAdam(params, AdamConfig{LR: 0.001}, backend)
	if adam2.GetTimestep() != 0 {
		t.Errorf("expected initial timestep 0, got %d", adam2.GetTimestep())
	}

	err := adam2.LoadStateDict(stateDict)
	if err != nil {
		t.Fatalf("LoadStateDict failed: %v", err)
	}

	if adam2.GetTimestep() != 42 {
		t.Errorf("expected timestep 42 after LoadStateDict, got %d", adam2.GetTimestep())
	}
}

func TestAdam_StateDict_RoundTrip(t *testing.T) {
	cpuBackend := cpu.New()
	backend := autodiff.New(cpuBackend)

	// Create parameters
	paramData := []float32{1.0, 2.0, 3.0, 4.0}
	paramTensor, _ := tensor.FromSlice(paramData, tensor.Shape{2, 2}, backend)
	param := nn.NewParameter("test", paramTensor)
	params := []*nn.Parameter[BornBackend]{param}

	// Create Adam
	adam1 := NewAdam(params, AdamConfig{LR: 0.001}, backend)
	adam1.SetTimestep(100)

	// Manually initialize m and v by calling Step with fake gradients
	gradData := []float32{0.1, 0.2, 0.3, 0.4}
	grad, _ := tensor.FromSlice(gradData, tensor.Shape{2, 2}, backend)
	grads := map[*tensor.RawTensor]*tensor.RawTensor{
		param.Tensor().Raw(): grad.Raw(),
	}
	adam1.Step(grads)

	// Now timestep should be 101
	if adam1.GetTimestep() != 101 {
		t.Errorf("expected timestep 101 after Step, got %d", adam1.GetTimestep())
	}

	// Get state dict
	stateDict := adam1.StateDict()

	// Create second Adam and load state
	adam2 := NewAdam(params, AdamConfig{LR: 0.001}, backend)
	err := adam2.LoadStateDict(stateDict)
	if err != nil {
		t.Fatalf("LoadStateDict failed: %v", err)
	}

	// Verify timestep restored
	if adam2.GetTimestep() != 101 {
		t.Errorf("expected timestep 101 after LoadStateDict, got %d", adam2.GetTimestep())
	}

	// Verify m and v keys exist
	if _, exists := stateDict["m.0"]; !exists {
		t.Error("expected 'm.0' key in state dict")
	}
	if _, exists := stateDict["v.0"]; !exists {
		t.Error("expected 'v.0' key in state dict")
	}
}

