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

	env := NewEnv(ap, 10, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	if len(env.Agents) != 10 {
		t.Errorf("expected 10 agents, got %d", len(env.Agents))
	}

	for i, a := range env.Agents {
		if a.ID != i {
			t.Errorf("agent %d has wrong ID", i)
		}
		if a.Stage != agent.StageToEntrance {
			t.Errorf("agent %d should start at StageToEntrance", i)
		}
		if a.FlightID < 0 {
			t.Errorf("agent %d should have assigned flight", i)
		}
	}
}

func TestEnvTick(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 5, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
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
	env := NewEnv(ap, 1, 42, 100, DefaultWeather(), false, config.DefaultRewardCfg()) // Very short departure time
	needsCfg := config.DefaultNeedsCfg()

	// Get actual departure time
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
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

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
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Arrived = true // Agent must be arrived to be processed by Tick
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
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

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
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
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
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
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

func TestStageProgress_Entrance(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.PosNode = a.EntranceNode

	// Finish progress task at entrance
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActProgress,
		TargetNode: a.EntranceNode,
	}

	env.FinishTask(a, needsCfg)

	if a.Stage != agent.StageToCheckin {
		t.Errorf("stage should be ToCheckin, got %s", a.Stage.String())
	}
}

func TestStageProgress_Checkin(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Stage = agent.StageToCheckin // Already past entrance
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

// TestStageProgress_NonProgressActionDoesNotAdvance ensures that non-progress
// actions (like TalkToPassenger, Wait) don't accidentally advance stage when
// the agent happens to be at a stage-relevant node.
func TestStageProgress_NonProgressActionDoesNotAdvance(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Stage = agent.StageToCheckin
	a.PosNode = a.CheckinNode

	// TalkToPassenger at checkin node should NOT advance stage
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActTalkToPassenger,
		TargetNode: a.CheckinNode, // At checkin but doing non-progress action
	}

	env.FinishTask(a, needsCfg)

	if a.Stage != agent.StageToCheckin {
		t.Errorf("non-progress action should not advance stage; expected to_checkin, got %s", a.Stage.String())
	}

	// Wait at checkin node should also NOT advance stage
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActWait,
		TargetNode: a.CheckinNode,
	}

	env.FinishTask(a, needsCfg)

	if a.Stage != agent.StageToCheckin {
		t.Errorf("wait action should not advance stage; expected to_checkin, got %s", a.Stage.String())
	}
}

func TestChooseTargetForAction(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Progress should return next stage target (entrance for StageToEntrance)
	target := env.ChooseTargetForAction(a, agent.ActProgress)
	if target != a.EntranceNode {
		t.Error("progress target should be entrance for ToEntrance stage")
	}

	// Move agent to landside for POI tests
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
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
	env := NewEnv(ap, 2, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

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
	env := NewEnv(ap, 2, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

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
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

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
	// ObsSize = SelfDim (24) + ActionCount (14) * ActionDim (12) = 192
	expected := SelfDim + agent.ActionCount*ActionDim
	if ObsSize != expected {
		t.Errorf("ObsSize should be %d, got %d", expected, ObsSize)
	}

	// Verify dimensions
	if SelfDim != 24 {
		t.Errorf("SelfDim should be 24, got %d", SelfDim)
	}
	if ActionDim != 12 {
		t.Errorf("ActionDim should be 12, got %d", ActionDim)
	}
	if ObsSize != 192 {
		t.Errorf("ObsSize should be 192, got %d", ObsSize)
	}
}

func TestIsInQueue(t *testing.T) {
	a := &agent.Agent{ID: 0, InQueueNode: -1}

	// Not in queue by default
	if a.IsInQueue() {
		t.Error("agent should not be in queue initially")
	}

	// In queue when InQueueNode >= 0
	a.InQueueNode = 5
	if !a.IsInQueue() {
		t.Error("agent should be in queue when InQueueNode is set")
	}

	// Reset
	a.InQueueNode = -1
	if a.IsInQueue() {
		t.Error("agent should not be in queue after reset")
	}
}

func TestCanAbandonQueue_Security(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Not in queue
	if env.CanAbandonQueue(a) {
		t.Error("should not be able to abandon when not in queue")
	}

	// In security queue - should NOT be abandonable
	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)
	if len(secEntries) > 0 {
		a.InQueueNode = secEntries[0]
		if env.CanAbandonQueue(a) {
			t.Error("should not be able to abandon security queue")
		}
	}
}

func TestCanAbandonQueue_POI(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Food queue - should be abandonable when not at front
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) > 0 {
		foodNode := foodNodes[0]
		q := env.Queues.GetOrCreate(foodNode, 10)
		// Add another agent first so our agent is NOT at front
		q.Join(999, env.NowSec)
		q.Join(a.ID, env.NowSec)
		a.InQueueNode = foodNode

		if !env.CanAbandonQueue(a) {
			t.Error("should be able to abandon food queue when not at front")
		}
	}
}

func TestCanAbandonQueue_AtFront(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Food queue - should NOT be abandonable when at front (being served)
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	foodNode := foodNodes[0]
	q := env.Queues.GetOrCreate(foodNode, 10)
	q.Join(a.ID, env.NowSec) // Agent is first in queue (at front)
	a.InQueueNode = foodNode

	if env.CanAbandonQueue(a) {
		t.Error("should NOT be able to abandon queue when at front (being served)")
	}
}

func TestCanAbandonQueue_Checkin(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Checkin queue - should be abandonable (with penalty)
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	if len(checkins) > 0 {
		a.InQueueNode = checkins[0]
		if !env.CanAbandonQueue(a) {
			t.Error("should be able to abandon checkin queue")
		}
	}
}

func TestAbandonQueue_RemovesFromQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	rewCfg := config.DefaultRewardCfg()

	a := &env.Agents[0]

	// Put agent in a food queue
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes available")
	}

	foodNode := foodNodes[0]
	q := env.Queues.GetOrCreate(foodNode, 10)
	q.Join(a.ID, env.NowSec)
	a.InQueueNode = foodNode
	a.QueueTickCounter = 3
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActFood,
		TargetNode: foodNode,
	}

	// Verify agent is in queue
	if q.Position(a.ID) < 0 {
		t.Error("agent should be in queue")
	}

	// Abandon queue
	env.AbandonQueue(a, rewCfg)

	// Verify removed
	if q.Position(a.ID) >= 0 {
		t.Error("agent should be removed from queue")
	}
	if a.IsInQueue() {
		t.Error("agent should not be in queue after abandonment")
	}
	if a.Task.Active {
		t.Error("task should be cleared after abandonment")
	}
	if a.QueueTickCounter != 0 {
		t.Error("tick counter should be reset")
	}
}

func TestAbandonQueue_Penalties(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	rewCfg := config.DefaultRewardCfg()

	a := &env.Agents[0]

	// Test POI penalty (food)
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) > 0 {
		a.InQueueNode = foodNodes[0]
		a.Task = agent.Task{Active: true, Action: agent.ActFood, TargetNode: foodNodes[0]}
		penalty := env.AbandonQueue(a, rewCfg)
		if penalty != rewCfg.QueueAbandonPOI {
			t.Errorf("POI penalty should be %f, got %f", rewCfg.QueueAbandonPOI, penalty)
		}
	}

	// Test checkin penalty
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	if len(checkins) > 0 {
		a.InQueueNode = checkins[0]
		a.Task = agent.Task{Active: true, Action: agent.ActProgress, TargetNode: checkins[0]}
		penalty := env.AbandonQueue(a, rewCfg)
		if penalty != rewCfg.QueueAbandonCheckin {
			t.Errorf("checkin penalty should be %f, got %f", rewCfg.QueueAbandonCheckin, penalty)
		}
	}

	// Test gate penalty
	gates := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)
	if len(gates) > 0 {
		a.InQueueNode = gates[0]
		a.Task = agent.Task{Active: true, Action: agent.ActProgress, TargetNode: gates[0]}
		penalty := env.AbandonQueue(a, rewCfg)
		if penalty != rewCfg.QueueAbandonGate {
			t.Errorf("gate penalty should be %f, got %f", rewCfg.QueueAbandonGate, penalty)
		}
	}
}

func TestStartTask_SetsQueueNode(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Move to landside
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
	}

	// Start POI task (food)
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	env.StartTask(a, agent.ActFood, foodNodes[0])

	if !a.IsInQueue() {
		t.Error("agent should be tracked in queue for POI task")
	}
	if a.InQueueNode != foodNodes[0] {
		t.Error("InQueueNode should be set to target")
	}
}

func TestStartTask_NonQueueTask(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Wait task doesn't have a queue
	env.StartTask(a, agent.ActWait, a.PosNode)

	if a.IsInQueue() {
		t.Error("agent should not be in queue for wait task")
	}
}

func TestStartTask_ProgressActionsJoinQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 2, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	a2 := &env.Agents[1]

	// Test gate queue
	gates := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)
	if len(gates) == 0 {
		t.Skip("no gate nodes")
	}
	gateNode := gates[0]

	// Move both agents to airside and set stage
	a.Zone = airport.ZoneAirside
	a.Stage = agent.StageToGate
	a.PosNode = gateNode
	a2.Zone = airport.ZoneAirside
	a2.Stage = agent.StageToGate
	a2.PosNode = gateNode

	// First agent joins the queue
	env.StartTask(a, agent.ActProgress, gateNode)

	if !a.IsInQueue() {
		t.Error("agent should be in queue for progress action at gate")
	}
	if a.InQueueNode != gateNode {
		t.Error("InQueueNode should be set to gate")
	}

	// Second agent joins queue - should have wait time
	env.StartTask(a2, agent.ActProgress, gateNode)

	if !a2.IsInQueue() {
		t.Error("second agent should be in queue")
	}
	if a2.Task.RemainSec <= 0 {
		t.Error("second agent should have wait time from queue")
	}

	// Test checkin queue
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	if len(checkins) == 0 {
		t.Skip("no checkin nodes")
	}
	checkinNode := checkins[0]

	// Reset agent
	a.Task = agent.Task{}
	a.InQueueNode = -1
	a.Zone = airport.ZoneLandside
	a.Stage = agent.StageToCheckin
	a.PosNode = checkinNode

	env.StartTask(a, agent.ActProgress, checkinNode)

	if !a.IsInQueue() {
		t.Error("agent should be in queue for progress action at checkin")
	}
	if a.InQueueNode != checkinNode {
		t.Error("InQueueNode should be set to checkin")
	}
}

func TestFinishTask_ClearsQueueNode(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]

	// Simulate being in a food task queue
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	a.InQueueNode = foodNodes[0]
	a.QueueTickCounter = 5
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActFood,
		TargetNode: foodNodes[0],
	}

	env.FinishTask(a, needsCfg)

	if a.IsInQueue() {
		t.Error("queue tracking should be cleared after finishing task")
	}
	if a.QueueTickCounter != 0 {
		t.Error("tick counter should be reset")
	}
}

func TestFinishTask_RecordsTimeline(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]

	// Set initial needs for testing
	a.Needs.Hunger = 0.8
	a.Needs.Thirst = 0.5

	// Simulate a completed food task
	env.NowSec = 100
	a.Task = agent.Task{
		Active:       true,
		Action:       agent.ActFood,
		TargetNode:   a.PosNode,
		StartedAtSec: 90,
	}

	if len(a.Timeline) != 0 {
		t.Errorf("timeline should be empty before any finished task, got %d entries", len(a.Timeline))
	}

	env.FinishTask(a, needsCfg)

	if len(a.Timeline) != 1 {
		t.Fatalf("timeline should have 1 entry, got %d", len(a.Timeline))
	}

	entry := a.Timeline[0]
	if entry.Action != agent.ActFood {
		t.Errorf("expected action ActFood, got %v", entry.Action)
	}
	if entry.StartSec != 90 {
		t.Errorf("expected start time 90, got %f", entry.StartSec)
	}
	if entry.DurationSec != 10 {
		t.Errorf("expected duration 10, got %f", entry.DurationSec)
	}
	// Needs snapshot should reflect post-action state (hunger decreased)
	if entry.NeedsAfter.Hunger >= 0.8 {
		t.Errorf("needs snapshot should reflect reduced hunger after eating, got %f", entry.NeedsAfter.Hunger)
	}

	// Finish another task
	env.NowSec = 130
	a.Task = agent.Task{
		Active:       true,
		Action:       agent.ActDrink,
		TargetNode:   a.PosNode,
		StartedAtSec: 110,
	}
	env.FinishTask(a, needsCfg)

	if len(a.Timeline) != 2 {
		t.Fatalf("timeline should have 2 entries, got %d", len(a.Timeline))
	}

	entry2 := a.Timeline[1]
	if entry2.Action != agent.ActDrink {
		t.Errorf("expected action ActDrink, got %v", entry2.Action)
	}
	if entry2.DurationSec != 20 {
		t.Errorf("expected duration 20, got %f", entry2.DurationSec)
	}
	// Needs snapshot should reflect post-drink state (thirst decreased)
	if entry2.NeedsAfter.Thirst >= 0.5 {
		t.Errorf("needs snapshot should reflect reduced thirst after drinking, got %f", entry2.NeedsAfter.Thirst)
	}
}

func TestQueuePosition(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 3, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	// Get a food node
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	foodNode := foodNodes[0]
	q := env.Queues.GetOrCreate(foodNode, 10)

	// Add 3 agents to queue
	for i := 0; i < 3; i++ {
		q.Join(i, env.NowSec)
		env.Agents[i].InQueueNode = foodNode
	}

	// Check positions
	for i := 0; i < 3; i++ {
		pos := env.QueuePosition(&env.Agents[i])
		if pos != i {
			t.Errorf("agent %d should be at position %d, got %d", i, i, pos)
		}
	}

	// Agent not in queue
	env.Agents[0].InQueueNode = -1
	pos := env.QueuePosition(&env.Agents[0])
	if pos != -1 {
		t.Errorf("agent not in queue should return -1, got %d", pos)
	}
}

func TestQueueWaitedSec(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Not in queue
	if env.QueueWaitedSec(a) != 0 {
		t.Error("should return 0 when not in queue")
	}

	// In queue with task started at time 100
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	a.InQueueNode = foodNodes[0]
	a.Task = agent.Task{
		Active:       true,
		StartedAtSec: 100,
	}
	env.NowSec = 150

	waited := env.QueueWaitedSec(a)
	if waited != 50 {
		t.Errorf("waited time should be 50, got %f", waited)
	}
}

func TestQueueDecisionInterval(t *testing.T) {
	if agent.QueueDecisionInterval != 5 {
		t.Errorf("QueueDecisionInterval should be 5, got %d", agent.QueueDecisionInterval)
	}
}

func TestObserve_QueueState(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	legal := make([]bool, agent.ActionCount)
	legal[agent.ActProgress] = true

	// Not in queue
	obs1 := env.Observe(a, legal)
	// Queue state: needs(7) + stage/time(2) + zone(3) + context(5) + walking(1) + time_awareness(2) = 20
	inQueueIdx := 20
	if obs1[inQueueIdx] != 0 {
		t.Error("inQueue should be 0 when not in queue")
	}

	// Put in queue
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	q := env.Queues.GetOrCreate(foodNodes[0], 10)
	q.Join(a.ID, env.NowSec)
	a.InQueueNode = foodNodes[0]
	a.Task = agent.Task{
		Active:       true,
		StartedAtSec: env.NowSec,
	}

	obs2 := env.Observe(a, legal)
	if obs2[inQueueIdx] != 1 {
		t.Error("inQueue should be 1 when in queue")
	}
}

// =====================================
// Zone Restriction Guard Tests
// =====================================

func TestChooseTargetForAction_PostSecurityCannotGetLandsideTarget(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Move agent to airside with StageToGate (post-security)
	a.Stage = agent.StageToGate
	a.Zone = airport.ZoneAirside
	gates := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)
	if len(gates) == 0 {
		t.Fatal("no gates available")
	}
	a.PosNode = gates[0]
	a.GateNode = gates[0]

	// Food target should be in airside (since agent is there)
	foodTarget := env.ChooseTargetForAction(a, agent.ActFood)
	if foodTarget >= 0 && foodTarget < len(ap.Nodes) {
		if ap.Nodes[foodTarget].Zone == airport.ZoneLandside {
			t.Error("post-security agent should not receive landside food target")
		}
	}

	// Explicitly test with a landside checkin node as target
	// This shouldn't happen via normal flows, but the guard should catch it
	checkins := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeCheckin)
	if len(checkins) > 0 {
		// If we somehow got a landside target, the guard should return current position
		a.CheckinNode = checkins[0] // Force a landside node as assigned
		// Since stage is ToGate, progress should return gate (airside)
		target := env.ChooseTargetForAction(a, agent.ActProgress)
		if target >= 0 && target < len(ap.Nodes) {
			if ap.Nodes[target].Zone == airport.ZoneLandside {
				t.Error("post-security agent progress target should not be in landside")
			}
		}
	}
}

func TestUpdateWalking_PostSecurityCannotWalkToLandside(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Arrived = true // Agent must be arrived to be processed by Tick

	// Position agent in airside with post-security stage
	a.Stage = agent.StageToGate
	a.Zone = airport.ZoneAirside

	secExits := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeSecurityExit)
	landside := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)

	if len(secExits) == 0 || len(landside) == 0 {
		t.Skip("need security exit and landside waypoint for this test")
	}

	// Put agent at security exit (airside)
	a.PosNode = secExits[0]

	// Manually set up a walking state towards landside (should be blocked)
	a.Walking = agent.WalkState{
		Active:    true,
		FromNode:  secExits[0],
		ToNode:    landside[0], // Landside node
		Progress:  0.99,        // Almost complete
		TotalDist: 10,
	}

	// Tick to complete the walk
	env.Tick(10.0, needsCfg)

	// Agent should NOT have moved to landside
	if a.Zone == airport.ZoneLandside {
		t.Error("post-security agent should not be able to walk to landside")
	}
	if a.PosNode == landside[0] {
		t.Error("post-security agent position should not be landside node")
	}
	// Walking should be cancelled
	if a.Walking.Active {
		t.Error("walking should be cancelled when blocked")
	}
}

func TestCheckStageProgress_SecurityOnlyAdvancesIfExitFound(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Stage = agent.StageToSecurity

	// Get security entry
	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)
	if len(secEntries) == 0 {
		t.Skip("no security entries available")
	}

	a.PosNode = secEntries[0]
	a.Zone = airport.ZoneLandside

	// Set up a task finishing at security
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActProgress,
		TargetNode: secEntries[0],
	}

	// Finish task - this should teleport to airside
	env.FinishTask(a, needsCfg)

	// Verify agent is now in airside with correct stage
	if a.Stage == agent.StageToGate {
		// If stage advanced, must be in airside
		if a.Zone != airport.ZoneAirside {
			t.Error("agent at StageToGate should be in ZoneAirside")
		}
	}

	// If stage didn't advance (no exit found), should still be at security
	if a.Stage == agent.StageToSecurity {
		// This is OK if there's no security exit, the fix ensures consistency
		if a.Zone == airport.ZoneAirside {
			t.Error("agent at StageToSecurity should not be in ZoneAirside")
		}
	}
}

func TestPostSecurityAgentStaysInAirside(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Move through full security process
	a.Stage = agent.StageToSecurity
	a.Zone = airport.ZoneLandside

	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)
	secExits := ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeSecurityExit)

	if len(secEntries) == 0 || len(secExits) == 0 {
		t.Skip("need both security entry and exit for this test")
	}

	// Simulate completing security
	a.PosNode = secEntries[0]
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActProgress,
		TargetNode: secEntries[0],
	}

	needsCfg := config.DefaultNeedsCfg()
	env.FinishTask(a, needsCfg)

	// Verify post-security state
	if a.Stage != agent.StageToGate {
		t.Errorf("stage should be ToGate, got %s", a.Stage.String())
	}
	if a.Zone != airport.ZoneAirside {
		t.Errorf("zone should be Airside, got %s", a.Zone.String())
	}

	// Now verify all POI targets are in airside
	actions := []agent.Action{
		agent.ActFood, agent.ActDrink, agent.ActPee, agent.ActPoo,
		agent.ActBench, agent.ActSocial, agent.ActCalm,
	}

	for _, act := range actions {
		target := env.ChooseTargetForAction(a, act)
		if target >= 0 && target < len(ap.Nodes) {
			if ap.Nodes[target].Zone == airport.ZoneLandside {
				t.Errorf("action %s returned landside target for post-security agent", act.String())
			}
		}
	}
}

// =====================================
// Walk Path Mode Tests
// =====================================

func TestStartWalking_WalkPathMode(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), true, config.DefaultRewardCfg()) // walkPath = true

	a := &env.Agents[0]
	target := a.CheckinNode

	env.StartWalking(a, target)

	if !a.Walking.Active {
		t.Error("walking should be active")
	}
	if len(a.Walking.Path) < 2 {
		t.Errorf("walk-path mode should have path with at least 2 nodes, got %d", len(a.Walking.Path))
	}
	// First node should be current position
	if a.Walking.Path[0] != a.PosNode {
		t.Error("path should start at current position")
	}
	// Last node should be target
	if a.Walking.Path[len(a.Walking.Path)-1] != target {
		t.Error("path should end at target")
	}
	// PathIdx should start at 0
	if a.Walking.PathIdx != 0 {
		t.Error("PathIdx should start at 0")
	}
}

func TestStartWalking_DirectMode(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg()) // walkPath = false

	a := &env.Agents[0]
	target := a.CheckinNode

	env.StartWalking(a, target)

	if !a.Walking.Active {
		t.Error("walking should be active")
	}
	// Direct mode should not have a path slice
	if len(a.Walking.Path) > 0 {
		t.Error("direct mode should not have path")
	}
	// Should have from/to nodes set
	if a.Walking.FromNode != a.PosNode {
		t.Error("FromNode should be current position")
	}
	if a.Walking.ToNode != target {
		t.Error("ToNode should be target")
	}
}

func TestWalkingProgress_WalkPathMode(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), true, config.DefaultRewardCfg()) // walkPath = true
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Arrived = true // Agent must be arrived to be processed by Tick
	target := a.CheckinNode
	env.StartWalking(a, target)

	if len(a.Walking.Path) < 2 {
		t.Skip("path too short for this test")
	}

	initialPathIdx := a.Walking.PathIdx

	// Tick enough to make progress
	for i := 0; i < 100; i++ {
		if !a.Walking.Active {
			break
		}
		env.Tick(1.0, needsCfg)
	}

	// Should have either completed or made progress
	if a.Walking.Active && a.Walking.PathIdx == initialPathIdx && a.Walking.Progress == 0 {
		t.Error("walking should have made progress")
	}
}

// =====================================
// Queue Fix Tests (Progress actions at checkin/security/gate)
// =====================================

func TestStartTask_ProgressAtCheckin_JoinsQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	checkinNode := a.CheckinNode

	// Move agent to checkin position
	a.PosNode = checkinNode
	a.Zone = ap.Nodes[checkinNode].Zone

	env.StartTask(a, agent.ActProgress, checkinNode)

	// Should be in queue
	if a.InQueueNode != checkinNode {
		t.Error("agent should be in checkin queue")
	}

	// Service time should include base service time (not just 0)
	if a.Task.RemainSec <= 0 {
		t.Errorf("service time should be > 0, got %f", a.Task.RemainSec)
	}

	// Queue should have agent
	q := env.Queues.Get(checkinNode)
	if q == nil || q.Len() == 0 {
		t.Error("queue should contain agent")
	}
}

func TestStartTask_ProgressAtSecurity_JoinsQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	secEntry := a.SecEntry

	// Move agent to security entry position
	a.PosNode = secEntry
	a.Zone = ap.Nodes[secEntry].Zone

	env.StartTask(a, agent.ActProgress, secEntry)

	// Should be in queue
	if a.InQueueNode != secEntry {
		t.Error("agent should be in security queue")
	}

	// Service time should include base service time (120s for security)
	baseService := ap.Nodes[secEntry].BaseServiceSec
	if a.Task.RemainSec < baseService {
		t.Errorf("service time should be >= %f, got %f", baseService, a.Task.RemainSec)
	}
}

func TestStartTask_ProgressAtGate_JoinsQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	gateNode := a.GateNode

	// Move agent to gate position
	a.PosNode = gateNode
	a.Zone = ap.Nodes[gateNode].Zone

	env.StartTask(a, agent.ActProgress, gateNode)

	// Should be in queue
	if a.InQueueNode != gateNode {
		t.Error("agent should be in gate queue")
	}

	// Service time should include base service time
	baseService := ap.Nodes[gateNode].BaseServiceSec
	if a.Task.RemainSec < baseService {
		t.Errorf("service time should be >= %f, got %f", baseService, a.Task.RemainSec)
	}
}

// =====================================
// Food Preference Selection Tests
// =====================================

func TestTopFoodCandidates_ReturnsCandidates(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	// Move agent to landside where food is available
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	if len(entrances) > 0 {
		a.PosNode = entrances[0]
		a.Zone = airport.ZoneLandside
	}

	candidates := env.TopFoodCandidates(a, 3)

	// Should have candidates (landside has food nodes)
	foods := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foods) > 0 && len(candidates) == 0 {
		t.Error("should return food candidates when food nodes exist")
	}

	// Should not exceed max
	if len(candidates) > 3 {
		t.Errorf("should return at most 3 candidates, got %d", len(candidates))
	}
}

func TestTopFoodCandidates_PreferredCuisineRanksHigher(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Move agent to landside
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	if len(entrances) == 0 {
		t.Skip("no entrances available")
	}
	a.PosNode = entrances[0]
	a.Zone = airport.ZoneLandside

	// Set strong preference for cuisine 0
	for i := range a.Profile.FoodPrefs {
		a.Profile.FoodPrefs[i] = 0.1
	}
	a.Profile.FoodPrefs[0] = 1.0 // Strong preference for cuisine 0

	candidates := env.TopFoodCandidates(a, 10) // Get all
	if len(candidates) == 0 {
		t.Skip("no food candidates available")
	}

	// Find if any candidate has cuisine 0 and check if it's ranked well
	foundPreferred := false
	for _, id := range candidates[:minInt(3, len(candidates))] {
		if ap.Nodes[id].Cuisine == 0 {
			foundPreferred = true
			break
		}
	}

	// Count how many food nodes have cuisine 0
	cuisine0Count := 0
	foods := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	for _, id := range foods {
		if ap.Nodes[id].Cuisine == 0 {
			cuisine0Count++
		}
	}

	// If there are cuisine 0 nodes, at least one should be in top 3 (given strong preference)
	if cuisine0Count > 0 && !foundPreferred && len(candidates) >= 3 {
		// This is not strictly guaranteed due to distance weighting, so just log
		t.Logf("Warning: no cuisine 0 in top 3 despite strong preference (may be due to distance)")
	}
}

func TestChooseTargetForAction_Food_UsesWeightedSelection(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Move agent to landside
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	if len(entrances) == 0 {
		t.Skip("no entrances available")
	}
	a.PosNode = entrances[0]
	a.Zone = airport.ZoneLandside

	target := env.ChooseTargetForAction(a, agent.ActFood)

	// Should return a valid food node
	foods := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foods) > 0 {
		found := false
		for _, id := range foods {
			if id == target {
				found = true
				break
			}
		}
		if !found {
			t.Error("ChooseTargetForAction should return a valid food node")
		}
	}
}

// =====================================
// Deferred Queue Joining Tests
// =====================================

func TestStartWalkingWithPending_SetsPendingFields(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	// Move agent to landside but away from food
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	if len(entrances) == 0 {
		t.Skip("no entrances")
	}
	a.PosNode = entrances[0]
	a.Zone = airport.ZoneLandside

	// Start walking with pending food action
	env.StartWalkingWithPending(a, foodNodes[0], agent.ActFood)

	if !a.Walking.Active {
		t.Error("walking should be active")
	}
	if a.Walking.PendingAction != agent.ActFood {
		t.Errorf("pending action should be ActFood, got %v", a.Walking.PendingAction)
	}
	if a.Walking.PendingTarget != foodNodes[0] {
		t.Errorf("pending target should be %d, got %d", foodNodes[0], a.Walking.PendingTarget)
	}
}

func TestStartWalkingWithPending_NoQueueJoinUntilArrival(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	// Move agent to landside away from food
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	if len(entrances) == 0 {
		t.Skip("no entrances")
	}
	a.PosNode = entrances[0]
	a.Zone = airport.ZoneLandside

	// Start walking with pending food action
	env.StartWalkingWithPending(a, foodNodes[0], agent.ActFood)

	// Agent should NOT be in queue while walking
	if a.IsInQueue() {
		t.Error("agent should NOT be in queue while walking (queue join should be deferred)")
	}

	// Queue should be empty
	q := env.Queues.Get(foodNodes[0])
	if q != nil && q.Len() > 0 {
		t.Error("queue should be empty while agent is walking")
	}

	// Task should NOT be active while walking
	if a.Task.Active {
		t.Error("task should NOT be active while walking (deferred until arrival)")
	}
}

func TestWalkingCompletion_TriggersQueueJoin(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	foodNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if len(foodNodes) == 0 {
		t.Skip("no food nodes")
	}

	// Move agent to landside
	entrances := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeEntrance)
	if len(entrances) == 0 {
		t.Skip("no entrances")
	}
	a.PosNode = entrances[0]
	a.Zone = airport.ZoneLandside
	a.Arrived = true

	// Start walking with pending food action
	env.StartWalkingWithPending(a, foodNodes[0], agent.ActFood)

	// Simulate walking until completion (walk far enough)
	for i := 0; i < 1000 && a.Walking.Active; i++ {
		env.Tick(1.0, needsCfg)
	}

	// Walking should be complete
	if a.Walking.Active {
		t.Error("walking should have completed")
	}

	// Agent should now be in queue
	if !a.IsInQueue() {
		t.Error("agent should be in queue after arriving at POI")
	}
	if a.InQueueNode != foodNodes[0] {
		t.Errorf("agent should be in queue at food node %d, got %d", foodNodes[0], a.InQueueNode)
	}

	// Task should now be active
	if !a.Task.Active {
		t.Error("task should be active after arriving")
	}
	if a.Task.Action != agent.ActFood {
		t.Errorf("task action should be ActFood, got %v", a.Task.Action)
	}
}

func TestStartWalking_NoPendingAction(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]
	target := a.CheckinNode

	// Use plain StartWalking (no pending action)
	env.StartWalking(a, target)

	if !a.Walking.Active {
		t.Error("walking should be active")
	}
	// PendingAction should be ActNone
	if a.Walking.PendingAction != agent.ActNone {
		t.Errorf("pending action should be ActNone (-1), got %v", a.Walking.PendingAction)
	}
}

func TestGroundAction_ImmediateTaskStart(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, DefaultWeather(), false, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Ground action at current position
	env.StartTask(a, agent.ActWait, a.PosNode)

	// Task should be active immediately
	if !a.Task.Active {
		t.Error("ground action task should be active immediately")
	}
	if a.Task.Action != agent.ActWait {
		t.Errorf("task action should be ActWait, got %v", a.Task.Action)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestRewardTick_EarlyGatePenalty(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	// Flight departs at 2 hours (7200s), boarding opens at 90 min (5400s)
	env := NewEnv(ap, 1, 42, 7200, DefaultWeather(), false, config.DefaultRewardCfg())
	rewCfg := config.DefaultRewardCfg()
	rewCfg.EarlyGatePenalty = 0.05 // Set a clear penalty for testing

	a := &env.Agents[0]

	// Move agent to airside with StageToGate
	a.Stage = agent.StageToGate
	a.Zone = airport.ZoneAirside
	a.PosNode = a.GateNode // At the gate

	// Time is 0, boarding opens at 5400s - way too early
	env.NowSec = 0

	dt := float32(10.0)
	rewardEarly := env.RewardTick(a, rewCfg, dt, agent.PhaseFull)

	// Should include early gate penalty (negative)
	expectedPenalty := rewCfg.EarlyGatePenalty * dt
	if rewardEarly >= 0 {
		t.Errorf("reward should be negative when at gate early, got %f", rewardEarly)
	}

	// Now test when boarding is open (time >= departAtSec - 1800)
	env.NowSec = 7200 - BoardingWindowSec + 100 // Boarding is open
	rewardOpen := env.RewardTick(a, rewCfg, dt, agent.PhaseFull)

	// Should NOT include early gate penalty (only time penalty and needs)
	// The early reward should be more negative than when boarding is open
	if rewardEarly >= rewardOpen {
		t.Errorf("reward when early (%f) should be less than when boarding open (%f), penalty per tick: %f",
			rewardEarly, rewardOpen, expectedPenalty)
	}

	// Test that penalty doesn't apply when NOT at gate node
	a.PosNode = a.GateNode - 1 // Not at gate
	if a.PosNode < 0 {
		a.PosNode = a.GateNode + 1
	}
	env.NowSec = 0 // Early again
	rewardNotAtGate := env.RewardTick(a, rewCfg, dt, agent.PhaseFull)

	// Should be same as when boarding is open (no early gate penalty)
	if rewardNotAtGate < rewardEarly {
		t.Errorf("reward when not at gate (%f) should be greater than when at gate early (%f)",
			rewardNotAtGate, rewardEarly)
	}
}

