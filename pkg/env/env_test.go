package env

import (
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
)

func TestNewEnv(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	env := NewEnv(ap, 10, 42, 45*60, DefaultWeather())

	if len(env.Agents) != 10 {
		t.Errorf("expected 10 agents, got %d", len(env.Agents))
	}

	for i, a := range env.Agents {
		if a.ID != i {
			t.Errorf("agent %d has wrong ID", i)
		}
		if a.Stage != agent.StageToCheckin {
			t.Errorf("agent %d should start at StageToCheckin", i)
		}
		if a.FlightID < 0 {
			t.Errorf("agent %d should have assigned flight", i)
		}
	}
}

func TestEnvTick(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 5, 42, 45*60, DefaultWeather())
	needsCfg := config.DefaultNeedsCfg()

	initialTime := env.NowSec
	env.Tick(10.0, needsCfg)

	if env.NowSec != initialTime+10.0 {
		t.Errorf("time should advance by dt")
	}

	// Needs should grow
	for _, a := range env.Agents {
		if a.Needs.Hunger <= 0 && a.Needs.Thirst <= 0 {
			t.Error("needs should grow over time")
		}
	}
}

func TestEnvFlightMissed(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 100, DefaultWeather()) // Very short departure time
	needsCfg := config.DefaultNeedsCfg()

	// Get actual departure time (includes random spread)
	departTime := env.Agents[0].DepartAtSec

	// Tick past departure
	env.Tick(departTime+10, needsCfg)

	if !env.Agents[0].Missed {
		t.Error("agent should have missed flight")
	}
	if !env.Agents[0].Done {
		t.Error("agent should be done")
	}
}

func TestStartWalking(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())

	a := &env.Agents[0]
	target := a.CheckinNode

	env.StartWalking(a, target)

	if !a.Walking.Active {
		t.Error("walking should be active")
	}
	if a.Walking.ToNode != target {
		t.Error("walking target should be checkin")
	}
	if a.Walking.Progress != 0 {
		t.Error("walking progress should start at 0")
	}
}

func TestWalkingProgress(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	target := a.CheckinNode
	env.StartWalking(a, target)

	initialProgress := a.Walking.Progress
	env.Tick(1.0, needsCfg)

	if a.Walking.Progress <= initialProgress {
		t.Error("walking progress should increase")
	}
}

func TestStartTask(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())

	a := &env.Agents[0]
	env.StartTask(a, agent.ActWait, a.PosNode)

	if !a.Task.Active {
		t.Error("task should be active")
	}
	if a.Task.Action != agent.ActWait {
		t.Error("task action should be wait")
	}
}

func TestFinishTask_Food(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Needs.Hunger = 0.8

	// Start food task
	foodNode := ap.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeFood)
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActFood,
		TargetNode: foodNode,
	}

	env.FinishTask(a, needsCfg)

	if a.Needs.Hunger >= 0.8 {
		t.Error("hunger should decrease after eating")
	}
}

func TestFinishTask_PeeOnGround(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Needs.Pee = 0.9
	a.Needs.Panic = 0.1

	// Pee on ground task
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActPeeOnGround,
		TargetNode: a.PosNode,
	}

	env.FinishTask(a, needsCfg)

	if a.Needs.Pee >= 0.9 {
		t.Error("pee need should decrease")
	}
	if a.Needs.Panic <= 0.1 {
		t.Error("panic should increase from embarrassment")
	}
}

func TestStageProgress_Checkin(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.PosNode = a.CheckinNode

	// Finish progress task at checkin
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActProgress,
		TargetNode: a.CheckinNode,
	}

	env.FinishTask(a, needsCfg)

	if a.Stage != agent.StageToSecurity {
		t.Errorf("stage should be ToSecurity, got %s", a.Stage.String())
	}
}

func TestChooseTargetForAction(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())

	a := &env.Agents[0]

	// Progress should return next stage target
	target := env.ChooseTargetForAction(a, agent.ActProgress)
	if target != a.CheckinNode {
		t.Error("progress target should be checkin for ToCheckin stage")
	}

	// Food should return nearest food
	foodTarget := env.ChooseTargetForAction(a, agent.ActFood)
	if foodTarget < 0 {
		t.Error("should find food target")
	}
	if ap.Nodes[foodTarget].Type != airport.NodeFood {
		t.Error("food target should be food node")
	}

	// Wait should return current position
	waitTarget := env.ChooseTargetForAction(a, agent.ActWait)
	if waitTarget != a.PosNode {
		t.Error("wait target should be current position")
	}
}

func TestHasNearbyAgents(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 2, 42, 45*60, DefaultWeather())

	a := &env.Agents[0]

	// Place second agent at same node
	env.Agents[1].PosNode = a.PosNode

	if !env.HasNearbyAgents(a, 10.0) {
		t.Error("should detect nearby agent")
	}

	// Move second agent far away
	env.Agents[1].PosNode = ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)[0]

	// This may or may not be nearby depending on airport layout
	// Just verify the function runs
	_ = env.HasNearbyAgents(a, 10.0)
}

func TestAllDone(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 2, 42, 45*60, DefaultWeather())

	if env.AllDone() {
		t.Error("not all agents should be done initially")
	}

	for i := range env.Agents {
		env.Agents[i].Done = true
	}

	if !env.AllDone() {
		t.Error("all agents should be done")
	}
}

func TestObserve(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 45*60, DefaultWeather())

	a := &env.Agents[0]
	legal := make([]bool, agent.ActionCount)
	legal[agent.ActProgress] = true
	legal[agent.ActWait] = true

	obs := env.Observe(a, legal)

	if len(obs) != ObsSize {
		t.Errorf("expected obs size %d, got %d", ObsSize, len(obs))
	}

	// First entity should contain needs
	if obs[0] == 0 && obs[1] == 0 && obs[2] == 0 {
		t.Error("observation should contain non-zero needs")
	}
}

func TestObsSize(t *testing.T) {
	expected := EntCount * EntDim
	if ObsSize != expected {
		t.Errorf("ObsSize should be %d, got %d", expected, ObsSize)
	}

	// Verify dimensions match plan (14 actions + smoke)
	if EntCount != 15 {
		t.Errorf("EntCount should be 15 (1 self + 14 actions), got %d", EntCount)
	}
	if EntDim != 24 {
		t.Errorf("EntDim should be 24, got %d", EntDim)
	}
}

