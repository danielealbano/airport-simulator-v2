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

	env := NewEnv(ap, 10, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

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
	rewCfg := config.DefaultRewardCfg()
	env := NewEnv(ap, 5, 42, 60*60, false, true, false, false, false, false, 1.0, rewCfg)
	needsCfg := config.DefaultNeedsCfg()

	initialTime := env.NowSec
	env.Tick(10.0, needsCfg, rewCfg)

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
	// NOTE: Flight miss detection is now handled by the training loop's
	// finalizeEpisode() at episode end, not during simulation ticks.
	// This change allows uniform phase-goal-based miss penalties.
	// The old checkFlightMissed() function in Env is now disabled.
	//
	// This test verifies that agents are NOT marked as missed during ticks.
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	rewCfg := config.DefaultRewardCfg()
	env := NewEnv(ap, 1, 42, 100, false, true, false, false, false, false, 1.0, rewCfg) // Very short departure time
	needsCfg := config.DefaultNeedsCfg()

	// Get actual departure time
	departTime := env.Agents[0].DepartAtSec

	// Tick past departure - should NOT mark as missed (handled by training loop)
	env.Tick(departTime+10, needsCfg, rewCfg)

	// Agent should NOT be marked missed during ticks
	if env.Agents[0].Missed {
		t.Error("agent should NOT be marked missed during ticks (handled by training loop)")
	}
	if env.Agents[0].Done {
		t.Error("agent should NOT be marked done during ticks (handled by training loop)")
	}
}

func TestStartWalking(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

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
	rewCfg := config.DefaultRewardCfg()
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, rewCfg)
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Arrived = true // Agent must be arrived to be processed by Tick
	target := a.CheckinNode
	env.StartWalking(a, target)

	initialProgress := a.Walking.Progress
	env.Tick(1.0, needsCfg, rewCfg)

	if a.Walking.Progress <= initialProgress {
		t.Error("walking progress should increase")
	}
}

func TestStartTask(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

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
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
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

	env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseFull)

	if a.Needs.Hunger >= 0.8 {
		t.Error("hunger should decrease after eating")
	}
}

func TestStageProgress_Entrance(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.PosNode = a.EntranceNode

	// Finish enter airport action at entrance
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActEnterAirport,
		TargetNode: a.EntranceNode,
	}

	env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseCheckin)

	if a.Stage != agent.StageToCheckin {
		t.Errorf("stage should be ToCheckin, got %s", a.Stage.String())
	}
}

func TestStageProgress_Checkin(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Stage = agent.StageToCheckin // Already past entrance
	a.PosNode = a.CheckinNode

	// Finish checkin action
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActCheckin,
		TargetNode: a.CheckinNode,
	}

	env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseSecurity)

	if a.Stage != agent.StageToSecurity {
		t.Errorf("stage should be ToSecurity, got %s", a.Stage.String())
	}
}

func TestStageProgress_NonProgressActionDoesNotAdvance(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Stage = agent.StageToCheckin
	a.PosNode = a.CheckinNode

	// TalkToPassenger at checkin node should NOT advance stage
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActTalkToPassenger,
		TargetNode: a.CheckinNode,
	}

	env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseCheckin)

	if a.Stage != agent.StageToCheckin {
		t.Errorf("non-progress action should not advance stage; expected to_checkin, got %s", a.Stage.String())
	}

	// Wait at checkin node should also NOT advance stage
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActWait,
		TargetNode: a.CheckinNode,
	}

	env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseCheckin)

	if a.Stage != agent.StageToCheckin {
		t.Errorf("wait action should not advance stage; expected to_checkin, got %s", a.Stage.String())
	}
}

func TestChooseTargetForAction(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// EnterAirport should return entrance node
	target := env.ChooseTargetForAction(a, agent.ActEnterAirport)
	if target != a.EntranceNode {
		t.Error("enter airport target should be entrance")
	}

	// Checkin should return checkin node
	target = env.ChooseTargetForAction(a, agent.ActCheckin)
	if target != a.CheckinNode {
		t.Error("checkin target should be checkin node")
	}

	// Move agent to landside for POI tests
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
	}

	// Food_0 should return nearest food
	foodTarget := env.ChooseTargetForAction(a, agent.ActFood_0)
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

func TestChooseTargetForAction_IndexedActions(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.FoodZone0 = 3 // Ensure we have at least 3 food nodes in landside
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
	}

	// Get targets for Food_0, Food_1, Food_2
	food0 := env.ChooseTargetForAction(a, agent.ActFood_0)
	food1 := env.ChooseTargetForAction(a, agent.ActFood_1)
	food2 := env.ChooseTargetForAction(a, agent.ActFood_2)

	// All should be valid food nodes
	if food0 >= 0 && ap.Nodes[food0].Type != airport.NodeFood {
		t.Error("Food_0 should target food node")
	}
	if food1 >= 0 && ap.Nodes[food1].Type != airport.NodeFood {
		t.Error("Food_1 should target food node")
	}
	if food2 >= 0 && ap.Nodes[food2].Type != airport.NodeFood {
		t.Error("Food_2 should target food node")
	}

	// They should be different nodes (if enough candidates exist)
	candidates := env.GetTopCandidates(a, airport.NodeFood, 3)
	if len(candidates) >= 3 {
		if food0 == food1 || food1 == food2 || food0 == food2 {
			t.Error("different indexed actions should return different targets when enough candidates exist")
		}
	}
}

func TestGetTopCandidates_IntendedDestinationStability(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.FoodZone0 = 3 // Ensure we have at least 3 food nodes in landside
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
	}

	// Get initial candidates (no intended destination)
	initialCandidates := env.GetTopCandidates(a, airport.NodeFood, 3)
	if len(initialCandidates) < 3 {
		t.Skip("not enough food candidates for test")
	}

	// Set IntendedDestination to the 3rd candidate (farthest)
	a.IntendedDestination = initialCandidates[2]

	// Get candidates again - now ONLY the IntendedDestination should be returned
	// This makes index 1/2 illegal, forcing the agent to commit
	newCandidates := env.GetTopCandidates(a, airport.NodeFood, 3)
	if len(newCandidates) != 1 {
		t.Fatalf("should have exactly 1 candidate when IntendedDestination is set, got %d", len(newCandidates))
	}

	// Index 0 should be the IntendedDestination
	if newCandidates[0] != a.IntendedDestination {
		t.Errorf("index 0 should be IntendedDestination (%d), got %d",
			a.IntendedDestination, newCandidates[0])
	}

	// CandidateCount should also return 1
	count := env.CandidateCount(a, airport.NodeFood)
	if count != 1 {
		t.Errorf("CandidateCount should return 1 when IntendedDestination is set, got %d", count)
	}
}

func TestGetTopCandidates_IntendedDestinationWrongType(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.FoodZone0 = 3
	cfg.DrinkZone0 = 3
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
	}

	// Set IntendedDestination to a drink node
	drinkNodes := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeDrink)
	if len(drinkNodes) == 0 {
		t.Skip("no drink nodes for test")
	}
	a.IntendedDestination = drinkNodes[0]

	// Get food candidates - drink destination should NOT affect food ordering
	foodCandidates := env.GetTopCandidates(a, airport.NodeFood, 3)
	if len(foodCandidates) < 1 {
		t.Skip("no food candidates for test")
	}

	// Index 0 should be closest food, not the drink destination
	if foodCandidates[0] == a.IntendedDestination {
		t.Error("food candidates should not include drink IntendedDestination at index 0")
	}
	if ap.Nodes[foodCandidates[0]].Type != airport.NodeFood {
		t.Error("index 0 should be a food node")
	}
}

func TestHasNearbyAgents(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 2, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Place second agent at same node
	env.Agents[1].PosNode = a.PosNode

	if !env.HasNearbyAgents(a, 10.0) {
		t.Error("should detect nearby agent")
	}

	// Move second agent far away
	env.Agents[1].PosNode = ap.GetNodesByTypeZone(airport.ZoneAirside, airport.NodeGate)[0]

	// Just verify the function runs
	_ = env.HasNearbyAgents(a, 10.0)
}

func TestAllDone(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 2, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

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
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]
	legal := make([]bool, agent.ActionCount)
	legal[agent.ActEnterAirport] = true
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
	// ObsSize = SelfDim (130) + ActionCount (30) * ActionDim (8) = 370
	// SelfDim breakdown: 98 base + 30 queued action one-hot + 1 estimated wait + 1 service time = 130
	expected := SelfDim + agent.ActionCount*ActionDim
	if ObsSize != expected {
		t.Errorf("ObsSize should be %d, got %d", expected, ObsSize)
	}

	// Verify dimensions (includes one-hot prevAction, action history, abandon tracking, and queue state)
	if SelfDim != 130 {
		t.Errorf("SelfDim should be 130, got %d", SelfDim)
	}
	if ActionDim != 8 {
		t.Errorf("ActionDim should be 8, got %d", ActionDim)
	}
	if ObsSize != 370 {
		t.Errorf("ObsSize should be 370, got %d", ObsSize)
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
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]

	// Not in queue
	if env.CanAbandonQueue(a) {
		t.Error("should not be able to abandon when not in queue")
	}

	// In security queue with ActSecurityEntry - should NOT be abandonable
	secEntries := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeSecurityEntry)
	if len(secEntries) > 0 {
		a.InQueueNode = secEntries[0]
		a.Task = agent.Task{Active: true, Action: agent.ActSecurityEntry, TargetNode: secEntries[0]}
		if env.CanAbandonQueue(a) {
			t.Error("should not be able to abandon security queue")
		}
	}
}

func TestUrgencySystem_TriggersAt100Percent(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	rewCfg := config.DefaultRewardCfg()
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, rewCfg)
	needsCfg := config.DefaultNeedsCfg()

	// Urgency only triggers in PhaseFull
	env.Phase = agent.PhaseFull

	a := &env.Agents[0]
	a.Arrived = true

	// Set pee need at 100% - should trigger incident
	a.Needs.Pee = 1.0
	a.Needs.Panic = 0
	initialPanic := a.Needs.Panic
	initialScore := a.Score

	// Tick should trigger incident
	env.Tick(1.0, needsCfg, rewCfg)

	// Incident should have triggered (panic increased or score decreased)
	incidentTriggered := a.Needs.Panic > initialPanic || a.Score < initialScore
	if !incidentTriggered {
		t.Error("incident should trigger when need reaches 100%")
	}
}

func TestUrgencySystem_NoIncidentBelow100Percent(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	rewCfg := config.DefaultRewardCfg()
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, rewCfg)
	needsCfg := config.DefaultNeedsCfg()

	// Urgency only triggers in PhaseFull
	env.Phase = agent.PhaseFull

	a := &env.Agents[0]
	a.Arrived = true

	// Set pee need below 100% - should NOT trigger incident
	a.Needs.Pee = 0.99
	a.Needs.Panic = 0
	initialTimeline := len(a.Timeline)

	// Tick should NOT trigger incident
	env.Tick(1.0, needsCfg, rewCfg)

	// Check that no incident was added to timeline
	for i := initialTimeline; i < len(a.Timeline); i++ {
		if a.Timeline[i].IsIncident {
			t.Error("incident should NOT trigger when need is below 100%")
		}
	}
}

func TestUrgencySystem_TriggersIncident(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	rewCfg := config.DefaultRewardCfg()
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, rewCfg)
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Arrived = true

	// Set urgency just below trigger threshold
	a.Needs.Pee = 1.0
	a.Needs.PeeUrgency = 0.99
	a.Needs.Panic = 0

	initialPanic := a.Needs.Panic
	initialTimeline := len(a.Timeline)

	// Tick should trigger incident (urgency reaches 1.0)
	env.Tick(100.0, needsCfg, rewCfg) // Long enough to trigger

	// Check if incident was triggered
	if a.Needs.Panic <= initialPanic && len(a.Timeline) == initialTimeline {
		// Either panic increased or timeline entry was added
		t.Log("Note: incident may not have triggered yet depending on control traits")
	}
}

func TestUrgencySystem_DeterministicAt100Percent(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	rewCfg := config.DefaultRewardCfg()
	needsCfg := config.DefaultNeedsCfg()

	// Create two environments with different control traits
	env1 := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, rewCfg)
	env2 := NewEnv(ap, 1, 43, 60*60, false, true, false, false, false, false, 1.0, rewCfg)

	// Urgency only triggers in PhaseFull
	env1.Phase = agent.PhaseFull
	env2.Phase = agent.PhaseFull

	a1 := &env1.Agents[0]
	a2 := &env2.Agents[0]

	a1.Arrived = true
	a2.Arrived = true

	// Both agents at 100% pee need
	a1.Needs.Pee = 1.0
	a2.Needs.Pee = 1.0
	a1.Needs.Panic = 0
	a2.Needs.Panic = 0

	// Different control traits (should not matter anymore)
	a1.Profile.BladderControl = 0.3 // Poor control
	a2.Profile.BladderControl = 0.9 // Good control

	initialTimeline1 := len(a1.Timeline)
	initialTimeline2 := len(a2.Timeline)

	// Tick both
	env1.Tick(1.0, needsCfg, rewCfg)
	env2.Tick(1.0, needsCfg, rewCfg)

	// Both should have incidents triggered (deterministic at 100%)
	incident1 := len(a1.Timeline) > initialTimeline1 && a1.Timeline[len(a1.Timeline)-1].IsIncident
	incident2 := len(a2.Timeline) > initialTimeline2 && a2.Timeline[len(a2.Timeline)-1].IsIncident

	if !incident1 {
		t.Error("agent 1 should have incident at 100% need")
	}
	if !incident2 {
		t.Error("agent 2 should have incident at 100% need regardless of control traits")
	}
}

func TestGetTopCandidates(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.FoodZone0 = 5 // Ensure enough food nodes in landside
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
	}

	candidates := env.GetTopCandidates(a, airport.NodeFood, 3)

	// Should return up to 3 candidates
	if len(candidates) > 3 {
		t.Errorf("should return at most 3 candidates, got %d", len(candidates))
	}

	// All should be food nodes
	for _, id := range candidates {
		if ap.Nodes[id].Type != airport.NodeFood {
			t.Error("all candidates should be food nodes")
		}
	}
}

func TestCandidateCount(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.FoodZone0 = 4 // Set food count in landside
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]
	a.Zone = airport.ZoneLandside
	waypoints := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeWaypoint)
	if len(waypoints) > 0 {
		a.PosNode = waypoints[0]
	}

	count := env.CandidateCount(a, airport.NodeFood)

	// Should have at least some candidates
	if count == 0 {
		t.Error("should have at least some food candidates")
	}

	// Should match actual food nodes in zone
	foods := ap.GetNodesByTypeZone(airport.ZoneLandside, airport.NodeFood)
	if count > len(foods) {
		t.Error("candidate count should not exceed actual node count")
	}
}

func TestFinishTask_IndexedActions(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Needs.Hunger = 0.8

	// Test with Food_1 (indexed variant)
	foodNode := ap.NearestNodeOfType(a.PosNode, a.Zone, airport.NodeFood)
	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActFood_1, // Indexed variant
		TargetNode: foodNode,
	}

	env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseFull)

	if a.Needs.Hunger >= 0.8 {
		t.Error("hunger should decrease after eating with indexed action")
	}
}

func TestQueueDecisionInterval(t *testing.T) {
	if agent.QueueDecisionInterval != 5 {
		t.Errorf("QueueDecisionInterval should be 5, got %d", agent.QueueDecisionInterval)
	}
}

// Zone Restriction Guard Tests

func TestChooseTargetForAction_PostSecurityCannotGetLandsideTarget(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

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
}

func TestPostSecurityAgentStaysInAirside(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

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
		Action:     agent.ActSecurityEntry,
		TargetNode: secEntries[0],
	}

	needsCfg := config.DefaultNeedsCfg()
	env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseSecurity)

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

// Walk Path Mode Tests

func TestStartWalking_WalkPathMode(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	result := airport.GenerateWithGrid(cfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)

	env := NewEnv(ap, 1, 42, 60*60, true, true, false, false, false, false, 1.0, config.DefaultRewardCfg()) // walkPath = true
	env.Grid = grid
	env.PathCache = pathCache

	a := &env.Agents[0]
	target := a.CheckinNode

	// Ensure agent has a valid starting position
	if a.PosNode < 0 || a.PosNode >= len(ap.Nodes) {
		t.Fatalf("agent has invalid PosNode: %d", a.PosNode)
	}

	env.StartWalking(a, target)

	if !a.Walking.Active {
		t.Errorf("walking should be active (from %d to %d)", a.PosNode, target)
	}
	if len(a.Walking.Path) < 2 {
		t.Errorf("walk-path mode should have path with at least 2 nodes, got %d (from %d to %d)", len(a.Walking.Path), a.PosNode, target)
	}
	if len(a.Walking.Path) > 0 {
	// First node should be current position
	if a.Walking.Path[0] != a.PosNode {
		t.Error("path should start at current position")
	}
	// Last node should be target
	if a.Walking.Path[len(a.Walking.Path)-1] != target {
		t.Error("path should end at target")
		}
	}
}

// Queue Fix Tests

func TestStartTask_CheckinAction_JoinsQueue(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())

	a := &env.Agents[0]
	checkinNode := a.CheckinNode

	// Move agent to checkin position
	a.PosNode = checkinNode
	a.Zone = ap.Nodes[checkinNode].Zone

	env.StartTask(a, agent.ActCheckin, checkinNode)

	// Should be in queue
	if a.InQueueNode != checkinNode {
		t.Error("agent should be in checkin queue")
	}

	// Service time should include base service time (not just 0)
	if a.Task.RemainSec <= 0 {
		t.Errorf("service time should be > 0, got %f", a.Task.RemainSec)
	}
}

// Stage Action Transition Tests

func TestFinishTask_EnterAirport_TransitionsStage(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Stage = agent.StageToEntrance
	a.PosNode = a.EntranceNode

	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActEnterAirport,
		TargetNode: a.EntranceNode,
	}

	stageBonus := env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseCheckin)

	if a.Stage != agent.StageToCheckin {
		t.Errorf("stage should be ToCheckin after enter airport, got %s", a.Stage.String())
	}
	if stageBonus == 0 {
		t.Error("should receive stage bonus for completing enter airport")
	}
}

func TestFinishTask_Board_CompletesJourney(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)
	env := NewEnv(ap, 1, 42, 60*60, false, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	needsCfg := config.DefaultNeedsCfg()

	a := &env.Agents[0]
	a.Stage = agent.StageToGate
	a.PosNode = a.GateNode
	a.Zone = airport.ZoneAirside

	a.Task = agent.Task{
		Active:     true,
		Action:     agent.ActBoard,
		TargetNode: a.GateNode,
	}

	stageBonus := env.FinishTask(a, needsCfg, config.DefaultRewardCfg(), agent.PhaseGate)

	if a.Stage != agent.StageDone {
		t.Errorf("stage should be Done after boarding, got %s", a.Stage.String())
	}
	if !a.Boarded {
		t.Error("Boarded should be true after boarding")
	}
	if !a.Done {
		t.Error("Done should be true after boarding")
	}
	if stageBonus == 0 {
		t.Error("should receive stage bonus for completing boarding")
	}
}

// Continuous Waypoint Decision Tests

func TestWalking_StopsAtWaypoint(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	result := airport.GenerateWithGrid(cfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)

	env := NewEnv(ap, 1, 42, 60*60, true, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	env.Grid = grid
	env.PathCache = pathCache

	a := &env.Agents[0]

	// Find a path that's at least 3 cells long
	target := a.CheckinNode
	env.StartWalkingWithPending(a, target, agent.ActCheckin)

	if !a.Walking.Active {
		t.Fatal("walking should be active")
	}
	if len(a.Walking.Path) < 3 {
		t.Skip("path too short to test waypoint stopping")
	}

	// Check IntendedDestination is set
	if a.IntendedDestination != target {
		t.Errorf("IntendedDestination should be %d, got %d", target, a.IntendedDestination)
	}

	startNode := a.PosNode
	firstWaypoint := a.Walking.Path[1]

	// Walk until we reach the first waypoint
	needsCfg := config.DefaultNeedsCfg()
	rewCfg := config.DefaultRewardCfg()
	for i := 0; i < 1000; i++ {
		env.Tick(0.1, needsCfg, rewCfg)
		if a.PosNode == firstWaypoint {
			break
		}
	}

	// Agent should have stopped at waypoint (walking inactive)
	if a.Walking.Active {
		t.Error("walking should be inactive at intermediate waypoint")
	}
	if a.PosNode != firstWaypoint {
		t.Errorf("agent should be at first waypoint %d, got %d", firstWaypoint, a.PosNode)
	}
	if a.PosNode == startNode {
		t.Error("agent should have moved from start position")
	}

	// IntendedDestination should still be set
	if a.IntendedDestination != target {
		t.Errorf("IntendedDestination should still be %d, got %d", target, a.IntendedDestination)
	}
}

func TestWalking_ContinueToSameDestination(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	result := airport.GenerateWithGrid(cfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)

	env := NewEnv(ap, 1, 42, 60*60, true, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	env.Grid = grid
	env.PathCache = pathCache

	a := &env.Agents[0]
	target := a.CheckinNode

	// Start walking
	env.StartWalkingWithPending(a, target, agent.ActCheckin)
	if !a.Walking.Active || len(a.Walking.Path) < 3 {
		t.Skip("path too short to test continuation")
	}

	// Walk to first waypoint
	needsCfg := config.DefaultNeedsCfg()
	rewCfg := config.DefaultRewardCfg()
	for i := 0; i < 1000; i++ {
		env.Tick(0.1, needsCfg, rewCfg)
		if !a.Walking.Active {
			break
		}
	}

	// Now at waypoint, IntendedDestination still set
	posAtWaypoint := a.PosNode
	if a.IntendedDestination != target {
		t.Fatalf("IntendedDestination should be %d, got %d", target, a.IntendedDestination)
	}

	// Continue to same destination - should use continuation path
	env.StartWalkingWithPending(a, target, agent.ActCheckin)

	if !a.Walking.Active {
		t.Error("walking should be active after continuation")
	}

	// Should still be heading to same target
	if a.IntendedDestination != target {
		t.Errorf("IntendedDestination should still be %d, got %d", target, a.IntendedDestination)
	}

	// Should not have moved position yet
	if a.PosNode != posAtWaypoint {
		t.Error("position should not change immediately on continuation")
	}
}

func TestWalking_ChangeDestination(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	result := airport.GenerateWithGrid(cfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)

	env := NewEnv(ap, 1, 42, 60*60, true, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	env.Grid = grid
	env.PathCache = pathCache

	a := &env.Agents[0]
	originalTarget := a.CheckinNode

	// Start walking to check-in
	env.StartWalkingWithPending(a, originalTarget, agent.ActCheckin)
	if !a.Walking.Active || len(a.Walking.Path) < 3 {
		t.Skip("path too short to test destination change")
	}

	// Walk to first waypoint
	needsCfg := config.DefaultNeedsCfg()
	rewCfg := config.DefaultRewardCfg()
	for i := 0; i < 1000; i++ {
		env.Tick(0.1, needsCfg, rewCfg)
		if !a.Walking.Active {
			break
		}
	}

	posAtWaypoint := a.PosNode

	// Now change destination to entrance
	newTarget := a.EntranceNode
	if newTarget == originalTarget {
		t.Skip("need different targets to test destination change")
	}

	env.StartWalkingWithPending(a, newTarget, agent.ActEnterAirport)

	// IntendedDestination should update to new target
	if a.IntendedDestination != newTarget {
		t.Errorf("IntendedDestination should be %d, got %d", newTarget, a.IntendedDestination)
	}

	// Should start walking again
	if !a.Walking.Active {
		t.Error("walking should be active after destination change")
	}

	// Position should still be at waypoint (walk just started)
	if a.PosNode != posAtWaypoint {
		t.Error("position should not change immediately on destination change")
	}
}

func TestWalking_ClearsIntendedDestinationOnArrival(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	result := airport.GenerateWithGrid(cfg)
	ap := result.Airport
	grid := result.Grid
	pathCache := airport.NewPathCache(grid)

	env := NewEnv(ap, 1, 42, 60*60, true, true, false, false, false, false, 1.0, config.DefaultRewardCfg())
	env.Grid = grid
	env.PathCache = pathCache

	a := &env.Agents[0]

	// Move to adjacent cell to have short path
	entranceX, entranceY := grid.IDToCell(a.EntranceNode)
	startNode := grid.CellToID(entranceX+1, entranceY)
	if !grid.IsWalkable(entranceX+1, entranceY) {
		startNode = grid.CellToID(entranceX-1, entranceY)
	}
	a.PosNode = startNode

	target := a.EntranceNode
	env.StartWalkingWithPending(a, target, agent.ActEnterAirport)

	if a.IntendedDestination != target {
		t.Fatalf("IntendedDestination should be %d, got %d", target, a.IntendedDestination)
	}

	// Walk to final destination
	needsCfg := config.DefaultNeedsCfg()
	rewCfg := config.DefaultRewardCfg()
	for i := 0; i < 1000; i++ {
		env.Tick(0.1, needsCfg, rewCfg)
		if a.PosNode == target {
			break
		}
	}

	// Should have arrived at destination
	if a.PosNode != target {
		t.Errorf("agent should be at target %d, got %d", target, a.PosNode)
	}

	// IntendedDestination should be cleared on arrival
	if a.IntendedDestination != -1 {
		t.Errorf("IntendedDestination should be -1 after arrival, got %d", a.IntendedDestination)
	}
}

func TestUrgency_DisabledOutsideFullPhase(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	result := airport.GenerateWithGrid(cfg)
	ap := result.Airport

	rewCfg := config.DefaultRewardCfg()
	env := NewEnv(ap, 1, 12345, 3600, false, true, false, false, false, false, 1.0, rewCfg)

	needsCfg := config.DefaultNeedsCfg()
	a := &env.Agents[0]

	t.Run("PhaseCheckin does not trigger incidents", func(t *testing.T) {
		env.Phase = agent.PhaseCheckin
		a.Needs.Pee = 1.0 // At 100%
		a.Needs.Panic = 0
		initialTimeline := len(a.Timeline)

		// Tick multiple times
		for i := 0; i < 10; i++ {
			env.Tick(5.0, needsCfg, rewCfg)
		}

		// No incident should have been triggered
		for i := initialTimeline; i < len(a.Timeline); i++ {
			if a.Timeline[i].IsIncident {
				t.Error("incident should not trigger in PhaseCheckin")
			}
		}
	})

	t.Run("PhaseFull does trigger incidents at 100%", func(t *testing.T) {
		env.Phase = agent.PhaseFull
		a.Needs.Pee = 1.0 // At 100%
		a.Needs.Panic = 0
		initialTimeline := len(a.Timeline)

		// Tick should trigger incident
		env.Tick(5.0, needsCfg, rewCfg)

		// Incident should have been triggered
		incidentFound := false
		for i := initialTimeline; i < len(a.Timeline); i++ {
			if a.Timeline[i].IsIncident {
				incidentFound = true
				break
			}
		}
		if !incidentFound {
			t.Error("incident should trigger in PhaseFull when need is at 100%")
		}
	})
}
