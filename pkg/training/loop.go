package training

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/env"
	"github.com/danielealbano/airport-simulator/pkg/nn"
	"github.com/danielealbano/airport-simulator/pkg/server"
)

// NewTrainer creates a new Trainer instance.
func NewTrainer(
	qnet *nn.QNet,
	replayCap int,
	seed int64,
	trainCfg TrainerCfg,
	rewardCfg config.RewardCfg,
	needsCfg config.NeedsCfg,
	airportCfg airport.GenerateCfg,
	startEpisode int,
) *Trainer {
	// Create output dir
	_ = os.MkdirAll(trainCfg.OutDir, 0o755)

	// Save initial model for target network
	tmpTargetPath := filepath.Join(trainCfg.OutDir, "tmp_target.json")
	_ = qnet.Save(tmpTargetPath, "qnet")
	target, _ := nn.Load(tmpTargetPath, "qnet")

	return &Trainer{
		QNet:          qnet,
		Target:        target,
		Replay:        nn.NewReplay(replayCap, seed+1),
		Rng:           rand.New(rand.NewSource(seed + 2)),
		TrainCfg:      trainCfg,
		RewardCfg:     rewardCfg,
		NeedsCfg:      needsCfg,
		AirportCfg:    airportCfg,
		StartEpisode:  startEpisode,
		tmpTargetPath: tmpTargetPath,
		outDir:        trainCfg.OutDir,
		seed:          seed,
	}
}

// SetVisualization configures optional visualization server.
func (t *Trainer) SetVisualization(vizServer *server.Server, paused *int32, speedMult *float64) {
	t.VizServer = vizServer
	t.Paused = paused
	t.SpeedMult = speedMult
}

// Run executes the full training loop for the specified number of episodes.
func (t *Trainer) Run(episodes int, phase agent.CurriculumPhase) {
	for ep := 1; ep <= episodes; ep++ {
		result := t.runEpisode(ep, phase)

		fmt.Printf("ep=%d (total=%d) return=%.3f decisions=%d replay=%d eps=%.3f avgLoss=%.6f duration=%.1fs\n",
			ep, result.Episode, result.Return, result.Decisions, result.ReplaySize, result.Epsilon, result.AvgLoss, result.Duration)

		// Save checkpoint
		if t.TrainCfg.SaveEvery > 0 && ep%t.TrainCfg.SaveEvery == 0 {
			t.saveCheckpoint(result.Episode, ep, phase)
		}
	}
}

// runEpisode executes a single training episode.
func (t *Trainer) runEpisode(ep int, phase agent.CurriculumPhase) EpisodeResult {
	episodeStart := time.Now()
	totalEp := t.StartEpisode + ep

	// Reset tick accumulator for new episode
	t.tickAccum = 0

	// Generate airport with random orientation
	ap, grid, pathCache, apCfg := t.generateAirport(totalEp)

	// Create environment
	simEnv := env.NewEnv(
		ap, t.TrainCfg.NumAgents, t.seed+int64(totalEp*1337),
		float32(t.TrainCfg.DepartAfterSec),
		t.TrainCfg.WalkPath, t.RewardCfg,
	)
	// Attach grid and path cache to environment
	simEnv.Grid = grid
	simEnv.PathCache = pathCache
	simEnv.Phase = phase

	// Broadcast airport to visualization
	if t.VizServer != nil {
		airportDTO := server.ConvertAirportWithGridToDTO(ap, grid, apCfg)
		t.VizServer.SetAirport(airportDTO)
		t.VizServer.GetHub().BroadcastAirport(airportDTO)
		t.VizServer.GetHub().BroadcastSettings(t.VizServer.GetSettings())
	}

	// Calculate epsilon
	eps := t.calculateEpsilon(totalEp)

	// Run simulation loop
	epReturn, epDecisions, episodeLosses := t.runSimulationLoop(simEnv, ap, phase, eps, totalEp)

	// Broadcast episode completion
	if t.VizServer != nil {
		summary := server.BuildEpisodeSummary(simEnv, ap, totalEp, epReturn, phase.String())
		t.VizServer.GetHub().BroadcastEpisode(summary)
	}

	return EpisodeResult{
		Episode:    totalEp,
		Return:     epReturn,
		Decisions:  epDecisions,
		ReplaySize: t.Replay.Len(),
		Epsilon:    eps,
		AvgLoss:    computeAvgLoss(episodeLosses),
		TrainSteps: t.GlobalTrainSteps,
		Duration:   time.Since(episodeStart).Seconds(),
	}
}

// runSimulationLoop runs the inner simulation tick loop.
func (t *Trainer) runSimulationLoop(
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
	totalEp int,
) (float32, int, []float32) {
	dt := float32(t.TrainCfg.DtSec)
	maxT := float32(t.TrainCfg.MaxSimSec)

	epReturn := float32(0)
	epDecisions := 0
	episodeLosses := make([]float32, 0)

	// Visualization throttling: position updates every 50ms, full state every 500ms
	lastPositionUpdate := time.Now()
	lastFullUpdate := time.Now()
	positionUpdateInterval := time.Millisecond * 50
	fullUpdateInterval := time.Millisecond * 500
	lastTickTime := time.Now()

	for simEnv.NowSec < maxT {
		// Handle pause
		t.handlePause(&lastTickTime)

		// Run multiple ticks based on speed multiplier (for faster training with viz)
		ticksToRun := t.getTicksToRun()
		for tick := 0; tick < ticksToRun; tick++ {
			// Tick environment with consistent dt
			simEnv.Tick(dt, t.NeedsCfg, t.RewardCfg)

			// Process all agents
			for i := range simEnv.Agents {
				a := &simEnv.Agents[i]
				if a.Done {
					continue
				}

				ret, decisions := t.processAgent(a, simEnv, ap, phase, eps, dt)
				epReturn += ret
				epDecisions += decisions
			}

			if simEnv.AllDone() || simEnv.NowSec >= maxT {
				break
			}

			// Training step
			if loss, trained := t.maybeTrainStep(); trained {
				episodeLosses = append(episodeLosses, loss)
			}

			// Broadcast updates mid-batch if enough time has passed
			if t.VizServer != nil {
				now := time.Now()
				avgLoss := computeAvgLoss(episodeLosses)

				// Full state update (every 500ms)
				if now.Sub(lastFullUpdate) >= fullUpdateInterval {
					state := server.BuildStateDTO(
						simEnv, ap, totalEp, t.StartEpisode+t.TrainCfg.Episodes,
						phase, eps, epReturn, epDecisions,
						t.Replay.Len(), t.GlobalTrainSteps, float32(t.TrainCfg.MaxSimSec), avgLoss,
					)
					t.VizServer.GetHub().BroadcastState(state)
					simEnv.MarkAgentDebugLogsSent() // Mark as sent (logs retained for history)
					lastFullUpdate = now
					lastPositionUpdate = now // Reset position timer too
				} else if now.Sub(lastPositionUpdate) >= positionUpdateInterval {
					// Lightweight position update (every 50ms)
					posUpdate := server.BuildPositionUpdateDTO(
						simEnv, ap, totalEp, t.StartEpisode+t.TrainCfg.Episodes,
						phase, eps, epReturn, epDecisions,
						t.Replay.Len(), t.GlobalTrainSteps, avgLoss,
					)
					t.VizServer.GetHub().BroadcastPositions(posUpdate)
					lastPositionUpdate = now
				}
			}
		}

		if simEnv.AllDone() {
			break
		}

		// Real-time pacing for visualization (only delay between frames, not between ticks)
		t.handleVizPacing(&lastTickTime)
	}

	// Episode end finalization: apply miss penalty to agents who didn't reach phase goal
	missRet := t.finalizeEpisode(simEnv, ap, phase)
	epReturn += missRet

	return epReturn, epDecisions, episodeLosses
}

// finalizeEpisode applies miss penalty to agents who didn't reach the phase goal by episode end.
// This is Option A from the curriculum design: episode end (maxSimSec) as the deadline.
func (t *Trainer) finalizeEpisode(
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
) float32 {
	missRet := float32(0)
	penalty := t.RewardCfg.MissFlightPenalty

	for i := range simEnv.Agents {
		a := &simEnv.Agents[i]
		if a.Done {
			continue // Already done (achieved goal or missed earlier)
		}

		// Check if phase goal was NOT reached
		if !phaseGoalReached(a, phase) {
			a.Missed = true
			a.Done = true
			a.Score += penalty
			missRet += penalty

			// Record terminal transition if there's a pending one
			if a.HasPending {
				a.PendingR += penalty
				t.addTransition(a, simEnv, ap, phase, true)
			}
		}
	}

	return missRet
}

// RewardScale normalizes rewards before storing in replay buffer.
// Dividing by 100 keeps values in a reasonable range for training stability.
const RewardScale = 100.0

// processAgent handles a single agent's tick: rewards, task completion, decisions.
func (t *Trainer) processAgent(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
	dt float32,
) (float32, int) {
	ret := float32(0)
	decisions := 0

	// Reward tick
	rt := simEnv.RewardTick(a, t.RewardCfg, dt, phase)
	ret += rt
	a.Score += rt
	if a.HasPending {
		a.PendingR += rt
		a.PendingT += dt
	}

	// Task completion
	if a.Task.Active && a.Task.RemainSec <= 0 && !a.Walking.Active {
		taskRet := t.handleTaskCompletion(a, simEnv, ap, phase)
		ret += taskRet
	}

	// Queue abandonment decision
	if a.IsInQueue() && simEnv.CanAbandonQueue(a) {
		if abandoned := t.handleQueueDecision(a, simEnv, ap, phase, eps); abandoned {
			decisions++
		}
	}

	// New decision if idle
	if a.IsIdle() {
		t.handleIdleDecision(a, simEnv, ap, phase, eps)
		decisions++
	}

	return ret, decisions
}

// handleTaskCompletion processes task completion and builds transition.
func (t *Trainer) handleTaskCompletion(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
) float32 {
	ret := float32(0)

	// Capture need value BEFORE task completion for satisfaction bonus
	needBefore := getNeedValueForAction(a, a.Task.Action)
	completedAction := a.Task.Action

	stageBonus := simEnv.FinishTask(a, t.NeedsCfg)

	// Apply satisfaction bonus for need-satisfying actions (in full phase only)
	if phase == agent.PhaseFull && completedAction.IsNeedSatisfying() {
		satBonus := env.SatisfactionBonus(completedAction, needBefore, t.RewardCfg)
		ret += satBonus
		a.Score += satBonus
		if a.HasPending {
			a.PendingR += satBonus
		}
	}

	if stageBonus > 0 {
		bonus := env.StageBonus(a.Stage, phase, t.RewardCfg)
		ret += bonus
		a.Score += bonus
		if a.HasPending {
			a.PendingR += bonus
		}

		// Apply final state penalty when boarding (high needs at end = bad)
		if a.Boarded && phase == agent.PhaseFull {
			finalPenalty := env.FinalStatePenalty(a, t.RewardCfg)
			ret += finalPenalty
			a.Score += finalPenalty
			if a.HasPending {
				a.PendingR += finalPenalty
			}
		}

		// End agent immediately upon reaching phase goal
		// PhaseCheckin goal: reached StageToSecurity (completed checkin)
		// PhaseSecurity goal: reached StageToGate (passed security)
		// PhaseGate/PhaseFull goal: handled by Boarded flag in FinishTask
		if !a.Done && phaseGoalReached(a, phase) {
			a.Done = true
		}
	}

	doneNow := a.Done

	if a.HasPending {
		t.addTransition(a, simEnv, ap, phase, doneNow)
	}

	return ret
}

// getNeedValueForAction returns the current need value that the action will satisfy.
func getNeedValueForAction(a *agent.Agent, act agent.Action) float32 {
	switch act.TargetNeedIndex() {
	case agent.NeedIdxHunger:
		return a.Needs.Hunger
	case agent.NeedIdxThirst:
		return a.Needs.Thirst
	case agent.NeedIdxPee:
		return a.Needs.Pee
	case agent.NeedIdxPoo:
		return a.Needs.Poo
	case agent.NeedIdxTired:
		return a.Needs.Tired
	case agent.NeedIdxSocial:
		return a.Needs.Social
	case agent.NeedIdxPanic:
		return a.Needs.Panic
	case agent.NeedIdxSmoke:
		return a.Needs.Smoke
	default:
		return 0
	}
}

// phaseGoalReached checks if the agent has achieved the goal for the current phase.
// - PhaseCheckin: goal is reaching StageToSecurity (completed checkin)
// - PhaseSecurity: goal is reaching StageToGate (passed security)
// - PhaseGate/PhaseFull: goal is boarding (handled via Boarded flag, returns false here)
func phaseGoalReached(a *agent.Agent, phase agent.CurriculumPhase) bool {
	switch phase {
	case agent.PhaseCheckin:
		return a.Stage >= agent.StageToSecurity
	case agent.PhaseSecurity:
		return a.Stage >= agent.StageToGate
	default:
		// PhaseGate and PhaseFull: goal is boarding, which sets a.Done in FinishTask
		return a.Boarded
	}
}

// handleQueueDecision handles periodic queue abandonment decisions.
func (t *Trainer) handleQueueDecision(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
) bool {
	a.QueueTickCounter++
	if a.QueueTickCounter < agent.QueueDecisionInterval {
		return false
	}
	a.QueueTickCounter = 0

	checker := t.makeChecker(a, simEnv, ap, phase)
	legal := agent.LegalActions(a, checker)
	obs := simEnv.Observe(a, legal)

	qvals := t.QNet.Forward(obs)
	newAct := nn.EpsilonGreedy(qvals, legal, eps, t.Rng)

	if agent.Action(newAct) == a.Task.Action {
		return false
	}

	// Log queue abandonment
	abandonedAction := a.Task.Action
	abandonedNode := a.Task.TargetNode
	waitedSec := simEnv.NowSec - a.Task.StartedAtSec

	// Abandon queue (applies penalty to a.Score internally)
	penalty := simEnv.AbandonQueue(a, t.RewardCfg)

	a.LogDebug(simEnv.NowSec, fmt.Sprintf("⚠ ABANDONED %s@%d after %.0fs in queue → switching to %s",
		abandonedAction.String(), abandonedNode, waitedSec, agent.Action(newAct).String()))

	if a.HasPending {
		a.PendingR += penalty
		t.addTransition(a, simEnv, ap, phase, false)
	}

	// Track consecutive waits and apply penalty if threshold exceeded
	if agent.Action(newAct) == agent.ActWait {
		a.ConsecutiveWaits++
		if a.ConsecutiveWaits > t.RewardCfg.ConsecutiveWaitThreshold {
			waitPenalty := t.RewardCfg.WaitPenalty
			a.Score += waitPenalty
			if a.HasPending {
				a.PendingR += waitPenalty
			}
		}
	} else {
		a.ConsecutiveWaits = 0
	}

	// Start new task
	t.startNewTask(a, simEnv, ap, agent.Action(newAct), obs, legal)
	t.GlobalDecisions++

	return true
}

// handleIdleDecision makes a decision for an idle agent.
// Records a transition for every decision point (including intermediate waypoints)
// so the model learns the value of continuing toward a destination from each state.
func (t *Trainer) handleIdleDecision(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
) {
	checker := t.makeChecker(a, simEnv, ap, phase)
	legal := agent.LegalActions(a, checker)
	obs := simEnv.Observe(a, legal)

	qvals := t.QNet.Forward(obs)
	act := nn.EpsilonGreedy(qvals, legal, eps, t.Rng)
	targetNode := simEnv.ChooseTargetForAction(a, agent.Action(act))

	// Check if destination changed (for penalty and logging)
	destinationChanged := a.IntendedDestination != -1 &&
		a.IntendedDestination != targetNode

	if destinationChanged {
		a.LogDebug(simEnv.NowSec, fmt.Sprintf("decision: changed to %s → node %d (at node %d)",
			agent.Action(act).String(), targetNode, a.PosNode))
		// Apply action change penalty
		penalty := t.RewardCfg.ActionChangePenalty
		a.Score += penalty
		if a.HasPending {
			a.PendingR += penalty
		}
	} else {
		// Apply continuation bonus when maintaining same destination
		if a.IntendedDestination != -1 && targetNode != a.PosNode {
			bonus := t.RewardCfg.ContinuationBonus
			a.Score += bonus
			if a.HasPending {
				a.PendingR += bonus
			}
		}
		a.LogDebug(simEnv.NowSec, fmt.Sprintf("decision: %s → node %d (at node %d)",
			agent.Action(act).String(), targetNode, a.PosNode))
	}

	// Track consecutive waits and apply penalty if threshold exceeded
	if agent.Action(act) == agent.ActWait {
		a.ConsecutiveWaits++
		if a.ConsecutiveWaits > t.RewardCfg.ConsecutiveWaitThreshold {
			penalty := t.RewardCfg.WaitPenalty
			a.Score += penalty
			if a.HasPending {
				a.PendingR += penalty
			}
		}
	} else {
		// Reset consecutive wait counter when any other action is chosen
		a.ConsecutiveWaits = 0
	}

	// Record transition for every decision point (including continuations)
	// This ensures the model learns the value of each state-action pair
	if a.HasPending {
		t.addTransition(a, simEnv, ap, phase, false)
	}

	t.startNewTask(a, simEnv, ap, agent.Action(act), obs, legal)
	t.GlobalDecisions++
}

// startNewTask initiates a task for an agent.
// If walking is required, the task (and queue join) is deferred until arrival.
func (t *Trainer) startNewTask(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	act agent.Action,
	obs []float32,
	legal []bool,
) {
	targetNode := simEnv.ChooseTargetForAction(a, act)

	// If walking is required, defer task start until arrival
	if !act.IsGroundAction() && targetNode != a.PosNode {
		simEnv.StartWalkingWithPending(a, targetNode, act)
	} else {
		// Ground action or already at target: start task immediately
		// Clear intended destination since agent is no longer walking toward it
		// This prevents stale IntendedDestination from causing false "destination changed" penalties
		a.IntendedDestination = -1
		a.IntendedAction = agent.ActNone
		a.IntendedDistance = 0
		a.IntendedQueueLen = 0

		// If task fails (e.g., queue full), fall back to waiting
		if !simEnv.StartTask(a, act, targetNode) {
			a.LogDebug(simEnv.NowSec, fmt.Sprintf("⚠ %s@%d FAILED (queue full?) → fallback to WAIT", act.String(), targetNode))
			// Record incomplete event for queue full
			a.IncompleteEvents = append(a.IncompleteEvents, agent.IncompleteEvent{
				Action:     act,
				TargetNode: targetNode,
				AtSec:      simEnv.NowSec,
				WaitedSec:  0,
				Reason:     agent.ReasonQueueFull,
				NeedsAt:    a.Needs,
				ScoreAfter: a.Score,
			})
			simEnv.StartTask(a, agent.ActWait, a.PosNode)
			act = agent.ActWait
		} else {
			a.LogDebug(simEnv.NowSec, fmt.Sprintf("task started: %s@%d (immediate)", act.String(), targetNode))
		}
	}

	a.LastObs = obs
	a.LastAct = act
	a.LastLegal = legal
	a.HasPending = true
	a.PendingR = 0
	a.PendingT = 0
}

// addTransition builds and adds a transition to the replay buffer.
func (t *Trainer) addTransition(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	done bool,
) {
	checker := t.makeChecker(a, simEnv, ap, phase)
	legal2 := agent.LegalActions(a, checker)
	s2 := simEnv.Observe(a, legal2)

	discSteps := a.PendingT / float32(config.BaseStepSec)
	disc := powf(float32(t.TrainCfg.Gamma), discSteps)

	// Scale reward to keep values in a reasonable range for training stability
	scaledR := a.PendingR / RewardScale

	t.Replay.Add(nn.Transition{
		S:        a.LastObs,
		A:        int(a.LastAct),
		R:        scaledR,
		S2:       s2,
		Done:     done,
		Legal2:   legal2,
		Discount: disc,
	})

	a.HasPending = false
	a.PendingR = 0
	a.PendingT = 0
}

// makeChecker creates a LegalActionsChecker for the agent.
func (t *Trainer) makeChecker(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
) *agent.LegalActionsChecker {
	return &agent.LegalActionsChecker{
		Airport:         ap,
		Phase:           phase,
		OtherAgentsNear: simEnv.HasNearbyAgents(a, 20),
		IsBoardingOpen:  simEnv.IsBoardingOpen(a),
		IsQueueFull: func(nodeID int) bool {
			if nodeID < 0 || nodeID >= len(ap.Nodes) {
				return false
			}
			capacity := ap.Nodes[nodeID].Capacity
			if capacity <= 0 {
				return false // No capacity limit
			}
			return simEnv.Queues.IsQueueFull(nodeID, capacity)
		},
		CandidateCount: func(nodeType airport.NodeType) int {
			return simEnv.CandidateCount(a, nodeType)
		},
	}
}

// maybeTrainStep performs a training step if conditions are met.
func (t *Trainer) maybeTrainStep() (float32, bool) {
	if t.Replay.Len() < t.TrainCfg.Warmup {
		return 0, false
	}
	if t.GlobalDecisions-t.LastTrainDecision < t.TrainCfg.TrainEvery {
		return 0, false
	}
	t.LastTrainDecision = t.GlobalDecisions

	batch := t.Replay.Sample(t.TrainCfg.BatchSize)
	trainCfg := nn.TrainConfig{
		LearningRate: t.TrainCfg.LearningRate,
		GradientClip: t.TrainCfg.GradientClip,
	}

	loss, err := t.QNet.TrainBatch(batch, t.Target, t.TrainCfg.Gamma, trainCfg)
	if err != nil {
		fmt.Println("train error:", err)
		return 0, false
	}

	t.GlobalTrainSteps++

	// Sync target network
	if t.GlobalTrainSteps%t.TrainCfg.TargetEvery == 0 {
		_ = t.QNet.Save(t.tmpTargetPath, "qnet")
		t.Target, _ = nn.Load(t.tmpTargetPath, "qnet")
	}

	return loss, true
}

// generateAirport creates an airport with random orientation for the episode.
// Returns the airport, grid, path cache, and the config used (with transforms applied).
func (t *Trainer) generateAirport(totalEp int) (*airport.Airport, *airport.Grid, *airport.PathCache, airport.GenerateCfg) {
	orientRng := rand.New(rand.NewSource(t.seed + int64(totalEp*77777)))
	flipH := orientRng.Float32() < 0.5
	flipV := orientRng.Float32() < 0.5
	swapXY := orientRng.Float32() < 0.5

	cfg := t.AirportCfg
	cfg.Seed = t.seed + int64(totalEp*99991)
	cfg.FlipHorizontal = flipH
	cfg.FlipVertical = flipV
	cfg.SwapXY = swapXY

	result := airport.GenerateWithGrid(cfg)

	// Create and precompute path cache for POIs only (fast startup)
	pathCache := airport.NewPathCache(result.Grid)
	pathCache.PrecomputeFromPOIs(0) // 0 = use all CPUs

	return result.Airport, result.Grid, pathCache, cfg
}

// calculateEpsilon computes epsilon for exploration.
// Uses EpsOffset to control where epsilon decay starts:
//   - EpsOffset == -1: use totalEp as-is (legacy behavior, continues from checkpoint)
//   - EpsOffset >= 0: epsilon decays from this offset (0 = fresh start for new phase)
func (t *Trainer) calculateEpsilon(totalEp int) float32 {
	effectiveEp := totalEp
	if t.TrainCfg.EpsOffset >= 0 {
		// Fresh decay: subtract StartEpisode and add offset
		effectiveEp = totalEp - t.StartEpisode + t.TrainCfg.EpsOffset
		if effectiveEp < 0 {
			effectiveEp = 0
		}
	}

	if effectiveEp >= t.TrainCfg.EpsDecayEpisodes {
		return float32(t.TrainCfg.EpsEnd)
	}
	progress := float32(effectiveEp) / float32(maxInt(1, t.TrainCfg.EpsDecayEpisodes))
	return float32(t.TrainCfg.EpsStart)*(1-progress) + float32(t.TrainCfg.EpsEnd)*progress
}

// handlePause waits while paused.
func (t *Trainer) handlePause(lastTickTime *time.Time) {
	if t.Paused == nil {
		return
	}
	for atomic.LoadInt32(t.Paused) == 1 {
		time.Sleep(time.Millisecond * 100)
		*lastTickTime = time.Now()
	}
}

// handleVizPacing enforces real-time pacing for visualization.
func (t *Trainer) handleVizPacing(lastTickTime *time.Time) {
	if t.VizServer == nil {
		return
	}
	const tickDuration = time.Millisecond * 50
	elapsed := time.Since(*lastTickTime)
	if elapsed < tickDuration {
		time.Sleep(tickDuration - elapsed)
	}
	*lastTickTime = time.Now()
}

// getTicksToRun returns how many simulation ticks to run this frame.
// Uses an accumulator to support fractional speeds (< 1.0).
// When no viz, returns 1. With viz, uses speed multiplier.
func (t *Trainer) getTicksToRun() int {
	if t.SpeedMult == nil || t.VizServer == nil {
		return 1
	}
	t.tickAccum += *t.SpeedMult
	ticks := int(t.tickAccum)
	t.tickAccum -= float64(ticks) // keep fractional part
	return ticks
}

// saveCheckpoint saves model and metadata.
func (t *Trainer) saveCheckpoint(totalEp, sessionEp int, phase agent.CurriculumPhase) {
	path := filepath.Join(t.outDir, fmt.Sprintf("qnet_ep_%06d.json", totalEp))
	if err := t.QNet.Save(path, "qnet"); err != nil {
		fmt.Println("save error:", err)
		return
	}
	fmt.Println("saved:", path)

	meta := RunMetadata{
		Episode:      totalEp,
		SessionEp:    sessionEp,
		StartEpisode: t.StartEpisode,
		Phase:        phase.String(),
		Seed:         t.seed,
	}
	_ = SaveMetadata(t.outDir, meta)
}

// SaveFinal saves the final model.
func (t *Trainer) SaveFinal() error {
	path := filepath.Join(t.outDir, "qnet_final.json")
	if err := t.QNet.Save(path, "qnet"); err != nil {
		return err
	}
	fmt.Println("saved:", path)
	return nil
}

// Helper functions

func powf(a, b float32) float32 {
	return float32(math.Pow(float64(a), float64(b)))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func computeAvgLoss(losses []float32) float32 {
	if len(losses) == 0 {
		return 0
	}
	sum := float32(0)
	for _, l := range losses {
		sum += l
	}
	return sum / float32(len(losses))
}
