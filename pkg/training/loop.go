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

	// Create target network (in-memory copy)
	target := qnet.SyncTarget()

	return &Trainer{
		QNet:         qnet,
		Target:       target,
		Replay:       nn.NewReplay(replayCap, seed+1),
		Rng:          rand.New(rand.NewSource(seed + 2)),
		TrainCfg:     trainCfg,
		RewardCfg:    rewardCfg,
		NeedsCfg:     needsCfg,
		AirportCfg:   airportCfg,
		StartEpisode: startEpisode,
		outDir:       trainCfg.OutDir,
		seed:         seed,
	}
}

// SetVisualization configures optional visualization server.
func (t *Trainer) SetVisualization(vizServer *server.Server, paused *int32, speedMult *float64) {
	t.VizServer = vizServer
	t.Paused = paused
	t.SpeedMult = speedMult
}

// Run executes the full training loop for the specified number of episodes.
// Supports eval-only mode (EvalOnly), periodic eval (EvalEvery), and final eval.
func (t *Trainer) Run(episodes int, phase agent.CurriculumPhase) {
	for ep := 1; ep <= episodes; ep++ {
		// Run training episode (unless eval-only mode)
		if !t.TrainCfg.EvalOnly {
			result := t.runEpisode(ep, phase, false)
			t.logEpisodeResult(result)

			// Save checkpoint
			if t.TrainCfg.SaveEvery > 0 && ep%t.TrainCfg.SaveEvery == 0 {
				t.saveCheckpoint(result.Episode, ep, phase)
			}
		}

		// Run eval episode(s) if periodic eval enabled or eval-only mode
		shouldEval := t.TrainCfg.EvalOnly || (t.TrainCfg.EvalEvery > 0 && ep%t.TrainCfg.EvalEvery == 0)
		if shouldEval {
			evalEpisodes := t.TrainCfg.EvalEpisodes
			if evalEpisodes <= 0 {
				evalEpisodes = 1
			}
			for i := 0; i < evalEpisodes; i++ {
				evalResult := t.runEpisode(ep, phase, true)
				t.logEpisodeResult(evalResult)
			}
		}
	}

	// Final eval (if eval-every enabled and not in eval-only mode)
	if t.TrainCfg.EvalEvery > 0 && !t.TrainCfg.EvalOnly {
		evalEpisodes := t.TrainCfg.EvalEpisodes
		if evalEpisodes <= 0 {
			evalEpisodes = 1
		}
		for i := 0; i < evalEpisodes; i++ {
			evalResult := t.runEpisode(episodes, phase, true)
			t.logEpisodeResult(evalResult)
		}
	}
}

// logEpisodeResult prints episode results with appropriate formatting.
func (t *Trainer) logEpisodeResult(result EpisodeResult) {
	if result.IsEval {
		fmt.Printf("[EVAL] ep=%d (total=%d) return=%.3f decisions=%d qMin=%.3f qMax=%.3f qAvg=%.3f duration=%.1fs\n",
			result.Episode-t.StartEpisode, result.Episode, result.Return, result.Decisions,
			result.QValueMin, result.QValueMax, result.QValueAvg, result.Duration)
	} else {
		fmt.Printf("[TRAINING] ep=%d (total=%d) return=%.3f decisions=%d replay=%d eps=%.3f avgLoss=%.6f qMin=%.3f qMax=%.3f qAvg=%.3f duration=%.1fs\n",
			result.Episode-t.StartEpisode, result.Episode, result.Return, result.Decisions, result.ReplaySize,
			result.Epsilon, result.AvgLoss, result.QValueMin, result.QValueMax, result.QValueAvg, result.Duration)
	}
}

// runEpisode executes a single episode (training or eval).
// When isEval=true, epsilon=0 (greedy), no replay buffer updates, no training.
func (t *Trainer) runEpisode(ep int, phase agent.CurriculumPhase, isEval bool) EpisodeResult {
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
		t.TrainCfg.WalkPath, t.TrainCfg.WaypointDecisions,
		t.TrainCfg.EnableQueues, t.TrainCfg.EnableQueueWait,
		t.TrainCfg.AllowFullQueues, t.TrainCfg.DisableQueueAbandon,
		float32(t.TrainCfg.ServiceTimeMult),
		t.RewardCfg,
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

	// Calculate epsilon: training uses decay schedule, eval uses minimum epsilon
	// Setting eval epsilon to 0 gives fully greedy behavior
	var eps float32
	if isEval {
		eps = float32(t.TrainCfg.EvalMinEps)
	} else {
		eps = t.calculateEpsilon(totalEp)
	}

	// Run simulation loop
	epReturn, epDecisions, episodeLosses, qstats := t.runSimulationLoop(simEnv, ap, phase, eps, totalEp, isEval)

	// Broadcast episode completion
	if t.VizServer != nil {
		summary := server.BuildEpisodeSummary(simEnv, ap, totalEp, epReturn, phase.String(), isEval)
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
		QValueMin:  qstats.Min,
		QValueMax:  qstats.Max,
		QValueAvg:  qstats.Avg(),
		IsEval:     isEval,
	}
}

// runSimulationLoop runs the inner simulation tick loop.
// When isEval=true, skips training steps and replay buffer updates.
func (t *Trainer) runSimulationLoop(
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
	totalEp int,
	isEval bool,
) (float32, int, []float32, QValueStats) {
	dt := float32(t.TrainCfg.DtSec)
	maxT := float32(t.TrainCfg.MaxSimSec)

	epReturn := float32(0)
	epDecisions := 0
	episodeLosses := make([]float32, 0)
	qstats := QValueStats{}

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

			// Process all agents using batched inference for efficiency
			ret, decisions := t.processAgentsBatched(simEnv, ap, phase, eps, dt, isEval, &qstats)
			epReturn += ret
			epDecisions += decisions

			if simEnv.AllDone() || simEnv.NowSec >= maxT {
				break
			}

			// Training step (skip in eval mode)
			if !isEval {
				if loss, trained := t.maybeTrainStep(); trained {
					episodeLosses = append(episodeLosses, loss)
				}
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
	missRet := t.finalizeEpisode(simEnv, ap, phase, isEval)
	epReturn += missRet

	return epReturn, epDecisions, episodeLosses, qstats
}

// finalizeEpisode applies miss penalty to agents who didn't reach the phase goal by episode end.
// This is Option A from the curriculum design: episode end (maxSimSec) as the deadline.
// When isEval=true, skips replay buffer updates.
func (t *Trainer) finalizeEpisode(
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	isEval bool,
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

			// Record terminal transition if there's a pending one (skip in eval mode)
			if a.HasPending && !isEval {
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
// When isEval=true, skips replay buffer updates. Tracks Q-values in qstats.
func (t *Trainer) processAgent(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
	dt float32,
	isEval bool,
	qstats *QValueStats,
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
		taskRet := t.handleTaskCompletion(a, simEnv, ap, phase, isEval)
		ret += taskRet
	}

	// Queue abandonment decision
	if a.IsInQueue() && simEnv.CanAbandonQueue(a) {
		if abandoned := t.handleQueueDecision(a, simEnv, ap, phase, eps, isEval, qstats); abandoned {
			decisions++
		}
	}

	// New decision if idle
	if a.IsIdle() {
		t.handleIdleDecision(a, simEnv, ap, phase, eps, isEval, qstats)
		decisions++
	}

	return ret, decisions
}

// processAgentsBatched handles all agents' tick using batched NN inference.
// Uses iterative conflict resolution: if an action becomes illegal after
// earlier agents' decisions, the agent is re-evaluated with fresh obs/legal.
// This preserves sequential semantics while enabling batched forward passes.
func (t *Trainer) processAgentsBatched(
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
	dt float32,
	isEval bool,
	qstats *QValueStats,
) (float32, int) {
	ret := float32(0)
	decisions := 0

	// Phase 1: Non-NN processing (reward tick + task completion) for all agents
	for i := range simEnv.Agents {
		a := &simEnv.Agents[i]
		if a.Done {
			continue
		}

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
			taskRet := t.handleTaskCompletion(a, simEnv, ap, phase, isEval)
			ret += taskRet
		}
	}

	// Phase 2: Collect decision points in agent index order
	// Track which agents already have a pending decision to avoid duplicates
	pending := make([]*batchDecision, 0, len(simEnv.Agents))
	hasDecision := make(map[int]bool, len(simEnv.Agents))

	for i := range simEnv.Agents {
		a := &simEnv.Agents[i]
		if a.Done {
			continue
		}

		// Queue abandonment decision (check if due)
		// This mirrors the sequential flow: check queue first, then idle
		if a.IsInQueue() && simEnv.CanAbandonQueue(a) {
			a.QueueTickCounter++
			if a.QueueTickCounter >= agent.QueueDecisionInterval {
				a.QueueTickCounter = 0

				checker := t.makeChecker(a, simEnv, ap, phase)
				legal := agent.LegalActions(a, checker)
				obs := simEnv.Observe(a, legal)

				pending = append(pending, &batchDecision{
					agentIdx: i,
					kind:     decisionKindQueue,
					legal:    legal,
					obs:      obs,
				})
				hasDecision[i] = true
			}
		}

		// Idle decision - only if we didn't already collect a queue decision
		// In sequential mode, queue decision changes agent state before idle check,
		// so we skip idle check if queue decision was collected
		if !hasDecision[i] && a.IsIdle() {
			checker := t.makeChecker(a, simEnv, ap, phase)
			legal := agent.LegalActions(a, checker)
			obs := simEnv.Observe(a, legal)

			pending = append(pending, &batchDecision{
				agentIdx: i,
				kind:     decisionKindIdle,
				legal:    legal,
				obs:      obs,
			})
			hasDecision[i] = true
		}
	}

	if len(pending) == 0 {
		return ret, decisions
	}

	// Phase 3: Iterative batch loop with conflict resolution
	maxIter := maxInt(1, len(simEnv.Agents)/4)

	for iter := 0; iter < maxIter && len(pending) > 0; iter++ {
		// Batch forward for all pending decisions
		batch := make([][]float32, len(pending))
		for i, d := range pending {
			batch[i] = d.obs
		}
		qBatch := t.forwardBatch(batch)

		// Safety check
		if qBatch == nil || len(qBatch) != len(pending) {
			// Fallback: force ActWait for all remaining
			for _, d := range pending {
				a := &simEnv.Agents[d.agentIdx]
				a.LogDebug(simEnv.NowSec, "⚠ ForwardBatch failed, forcing WAIT")
			}
			break
		}

		// Assign Q-values and select actions
		for i, d := range pending {
			d.qvals = qBatch[i]
			d.act = nn.EpsilonGreedy(d.qvals, d.legal, eps, t.Rng)
		}

		// Apply decisions sequentially, collect conflicts for retry
		retry := make([]*batchDecision, 0, len(pending)/4)

		for _, d := range pending {
			a := &simEnv.Agents[d.agentIdx]

			// Revalidate legality against current env state
			curChecker := t.makeChecker(a, simEnv, ap, phase)
			curLegal := agent.LegalActions(a, curChecker)

			// Check if chosen action is still legal
			actionLegal := d.act >= 0 && d.act < len(curLegal) && curLegal[d.act]

			if !actionLegal {
				// Action became illegal - recompute obs and retry
				curObs := simEnv.Observe(a, curLegal)
				d.legal = curLegal
				d.obs = curObs
				retry = append(retry, d)
				continue
			}

			// Apply the decision
			switch d.kind {
			case decisionKindQueue:
				if t.applyQueueDecision(a, simEnv, ap, phase, isEval, qstats, d.legal, d.obs, d.qvals, d.act) {
					decisions++
				}
			case decisionKindIdle:
				t.applyIdleDecision(a, simEnv, ap, phase, isEval, qstats, d.legal, d.obs, d.qvals, d.act)
				decisions++
			}
		}

		pending = retry
	}

	// Handle any remaining decisions that couldn't be resolved
	for _, d := range pending {
		a := &simEnv.Agents[d.agentIdx]
		a.LogDebug(simEnv.NowSec, fmt.Sprintf("⚠ Max iter reached, forcing WAIT (was trying %s)", agent.Action(d.act).String()))

		// Force ActWait - recompute obs/legal for consistency
		curChecker := t.makeChecker(a, simEnv, ap, phase)
		curLegal := agent.LegalActions(a, curChecker)
		curObs := simEnv.Observe(a, curLegal)

		// ActWait should always be legal in PhaseFull when inside airport
		waitAct := int(agent.ActWait)
		if waitAct < len(curLegal) && curLegal[waitAct] {
			switch d.kind {
			case decisionKindQueue:
				// For queue decisions, only count if actually abandoned
				// Using ActWait means staying in queue, so no abandon
				// Just don't count as a decision
			case decisionKindIdle:
				t.applyIdleDecision(a, simEnv, ap, phase, isEval, qstats, curLegal, curObs, d.qvals, waitAct)
				decisions++
			}
		}
		// If ActWait isn't legal (outside airport, early phase), skip - agent stays in current state
	}

	return ret, decisions
}

// handleTaskCompletion processes task completion and builds transition.
// All reward computation is now handled by FinishTask in the environment.
// When isEval=true, skips replay buffer updates.
func (t *Trainer) handleTaskCompletion(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	isEval bool,
) float32 {
	// FinishTask computes all rewards internally and applies them to a.Score
	taskReward := simEnv.FinishTask(a, t.NeedsCfg, t.RewardCfg, phase)

	// Accumulate reward for pending transition
	if a.HasPending {
		a.PendingR += taskReward
	}

	// End agent immediately upon reaching phase goal
	// PhaseCheckin goal: reached StageToSecurity (completed checkin)
	// PhaseSecurity goal: reached StageToGate (passed security)
	// PhaseGate/PhaseFull goal: handled by Boarded flag in FinishTask
	if !a.Done && phaseGoalReached(a, phase) {
		a.Done = true
	}

	doneNow := a.Done

	// Record transition (skip in eval mode)
	if a.HasPending && !isEval {
		t.addTransition(a, simEnv, ap, phase, doneNow)
	} else if a.HasPending && isEval {
		// In eval mode, just clear pending state without adding to replay
		a.HasPending = false
		a.PendingR = 0
		a.PendingT = 0
	}

	return taskReward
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
// When isEval=true, skips replay buffer updates. Tracks Q-values in qstats.
func (t *Trainer) handleQueueDecision(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
	isEval bool,
	qstats *QValueStats,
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
	qstats.Update(qvals, legal) // Track Q-values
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

	a.LogDebug(simEnv.NowSec, fmt.Sprintf("⚠ ABANDONED %s@%d after %.0fs in queue → switching to %s | score=%.2f | H=%.0f%% T=%.0f%% P=%.0f%% Po=%.0f%% Ti=%.0f%% S=%.0f%% Pa=%.0f%%",
		abandonedAction.String(), abandonedNode, waitedSec, agent.Action(newAct).String(), a.Score,
		a.Needs.Hunger*100, a.Needs.Thirst*100, a.Needs.Pee*100,
		a.Needs.Poo*100, a.Needs.Tired*100, a.Needs.Social*100, a.Needs.Panic*100))

	if a.HasPending {
		a.PendingR += penalty
		if !isEval {
			t.addTransition(a, simEnv, ap, phase, false)
		} else {
			// In eval mode, just clear pending state without adding to replay
			a.HasPending = false
			a.PendingR = 0
			a.PendingT = 0
		}
	}

	// Check if this is a continuation (same destination) vs a new decision
	targetNode := simEnv.ChooseTargetForAction(a, agent.Action(newAct))
	isContinuation := a.IntendedDestination == targetNode &&
		targetNode != -1 &&
		targetNode != a.PosNode

	// Only apply repetition penalty for NEW decisions, not continuations
	if !isContinuation {
		t.applyRepetitionPenalty(a, agent.Action(newAct))
	}

	// Apply destination change penalty if agent was walking somewhere but changed mind
	t.applyDestChangePenalty(a, simEnv.NowSec, isContinuation)

	// Start new task
	t.startNewTask(a, simEnv, ap, agent.Action(newAct), obs, legal)
	t.GlobalDecisions++

	return true
}

// handleIdleDecision makes a decision for an idle agent.
// Records a transition for every decision point (including intermediate waypoints)
// so the model learns the value of continuing toward a destination from each state.
// When isEval=true, skips replay buffer updates. Tracks Q-values in qstats.
func (t *Trainer) handleIdleDecision(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	eps float32,
	isEval bool,
	qstats *QValueStats,
) {
	checker := t.makeChecker(a, simEnv, ap, phase)
	legal := agent.LegalActions(a, checker)
	obs := simEnv.Observe(a, legal)

	qvals := t.QNet.Forward(obs)
	qstats.Update(qvals, legal) // Track Q-values
	act := nn.EpsilonGreedy(qvals, legal, eps, t.Rng)
	targetNode := simEnv.ChooseTargetForAction(a, agent.Action(act))

	// Continuation = same destination, still walking toward it (not a new decision)
	isContinuation := a.IntendedDestination == targetNode &&
		targetNode != -1 &&
		targetNode != a.PosNode

	a.LogDebug(simEnv.NowSec, fmt.Sprintf("decision: %s → node %d (at node %d, continuation=%v)",
		agent.Action(act).String(), targetNode, a.PosNode, isContinuation))

	// Only apply repetition penalty for NEW decisions, not continuations
	if !isContinuation {
		t.applyRepetitionPenalty(a, agent.Action(act))
	}

	// Apply destination change penalty if agent was walking somewhere but changed mind
	t.applyDestChangePenalty(a, simEnv.NowSec, isContinuation)

	// Record transition for every decision point (including continuations)
	// This ensures the model learns the value of each state-action pair
	// Skip in eval mode
	if a.HasPending {
		if !isEval {
			t.addTransition(a, simEnv, ap, phase, false)
		} else {
			// In eval mode, just clear pending state without adding to replay
			a.HasPending = false
			a.PendingR = 0
			a.PendingT = 0
		}
	}

	t.startNewTask(a, simEnv, ap, agent.Action(act), obs, legal)
	t.GlobalDecisions++
}

// applyQueueDecision applies a queue abandonment decision with precomputed values.
// This is the core logic extracted from handleQueueDecision for batched processing.
// Returns true if the agent abandoned the queue (took a different action).
func (t *Trainer) applyQueueDecision(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	isEval bool,
	qstats *QValueStats,
	legal []bool,
	obs []float32,
	qvals []float32,
	act int,
) bool {
	qstats.Update(qvals, legal)

	// If chosen action is same as current task, don't abandon
	if agent.Action(act) == a.Task.Action {
		return false
	}

	// Log queue abandonment
	abandonedAction := a.Task.Action
	abandonedNode := a.Task.TargetNode
	waitedSec := simEnv.NowSec - a.Task.StartedAtSec

	// Abandon queue (applies penalty to a.Score internally)
	penalty := simEnv.AbandonQueue(a, t.RewardCfg)

	a.LogDebug(simEnv.NowSec, fmt.Sprintf("⚠ ABANDONED %s@%d after %.0fs in queue → switching to %s | score=%.2f | H=%.0f%% T=%.0f%% P=%.0f%% Po=%.0f%% Ti=%.0f%% S=%.0f%% Pa=%.0f%%",
		abandonedAction.String(), abandonedNode, waitedSec, agent.Action(act).String(), a.Score,
		a.Needs.Hunger*100, a.Needs.Thirst*100, a.Needs.Pee*100,
		a.Needs.Poo*100, a.Needs.Tired*100, a.Needs.Social*100, a.Needs.Panic*100))

	if a.HasPending {
		a.PendingR += penalty
		if !isEval {
			t.addTransition(a, simEnv, ap, phase, false)
		} else {
			a.HasPending = false
			a.PendingR = 0
			a.PendingT = 0
		}
	}

	// Check if this is a continuation (same destination) vs a new decision
	targetNode := simEnv.ChooseTargetForAction(a, agent.Action(act))
	isContinuation := a.IntendedDestination == targetNode &&
		targetNode != -1 &&
		targetNode != a.PosNode

	// Only apply repetition penalty for NEW decisions, not continuations
	if !isContinuation {
		t.applyRepetitionPenalty(a, agent.Action(act))
	}

	// Apply destination change penalty if agent was walking somewhere but changed mind
	t.applyDestChangePenalty(a, simEnv.NowSec, isContinuation)

	// Start new task
	t.startNewTask(a, simEnv, ap, agent.Action(act), obs, legal)
	t.GlobalDecisions++

	return true
}

// applyIdleDecision applies an idle decision with precomputed values.
// This is the core logic extracted from handleIdleDecision for batched processing.
func (t *Trainer) applyIdleDecision(
	a *agent.Agent,
	simEnv *env.Env,
	ap *airport.Airport,
	phase agent.CurriculumPhase,
	isEval bool,
	qstats *QValueStats,
	legal []bool,
	obs []float32,
	qvals []float32,
	act int,
) {
	qstats.Update(qvals, legal)
	targetNode := simEnv.ChooseTargetForAction(a, agent.Action(act))

	// Continuation = same destination, still walking toward it (not a new decision)
	isContinuation := a.IntendedDestination == targetNode &&
		targetNode != -1 &&
		targetNode != a.PosNode

	a.LogDebug(simEnv.NowSec, fmt.Sprintf("decision: %s → node %d (at node %d, continuation=%v)",
		agent.Action(act).String(), targetNode, a.PosNode, isContinuation))

	// Only apply repetition penalty for NEW decisions, not continuations
	if !isContinuation {
		t.applyRepetitionPenalty(a, agent.Action(act))
	}

	// Apply destination change penalty if agent was walking somewhere but changed mind
	t.applyDestChangePenalty(a, simEnv.NowSec, isContinuation)

	// Record transition for every decision point (including continuations)
	// Skip in eval mode
	if a.HasPending {
		if !isEval {
			t.addTransition(a, simEnv, ap, phase, false)
		} else {
			a.HasPending = false
			a.PendingR = 0
			a.PendingT = 0
		}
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

	// Log task start with current state
	a.LogDebug(simEnv.NowSec, fmt.Sprintf("task START: %s → node %d | score=%.2f | H=%.0f%% T=%.0f%% P=%.0f%% Po=%.0f%% Ti=%.0f%% S=%.0f%% Pa=%.0f%%",
		act.String(), targetNode, a.Score,
		a.Needs.Hunger*100, a.Needs.Thirst*100, a.Needs.Pee*100,
		a.Needs.Poo*100, a.Needs.Tired*100, a.Needs.Social*100, a.Needs.Panic*100))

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
			a.LogDebug(simEnv.NowSec, fmt.Sprintf("⚠ %s@%d FAILED (queue full?) → fallback to WAIT | score=%.2f | H=%.0f%% T=%.0f%% P=%.0f%% Po=%.0f%% Ti=%.0f%% S=%.0f%% Pa=%.0f%%",
				act.String(), targetNode, a.Score,
				a.Needs.Hunger*100, a.Needs.Thirst*100, a.Needs.Pee*100,
				a.Needs.Poo*100, a.Needs.Tired*100, a.Needs.Social*100, a.Needs.Panic*100))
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

// applyRepetitionPenalty tracks consecutive same-action and applies penalty if threshold exceeded.
// Uses BaseAction() so choice variants (e.g., food_0, food_1, food_2) count as the same action type.
func (t *Trainer) applyRepetitionPenalty(a *agent.Agent, act agent.Action) {
	currentBase := act.BaseAction()

	if currentBase == a.LastActionType {
		a.ConsecutiveSameAction++
		if a.ConsecutiveSameAction > t.RewardCfg.RepetitionThreshold {
			penalty := t.RewardCfg.RepetitionPenalty
			a.Score += penalty
			if a.HasPending {
				a.PendingR += penalty
			}
		}
	} else {
		a.ConsecutiveSameAction = 1 // First occurrence of this action type
		a.LastActionType = currentBase
	}
}

// applyDestChangePenalty applies a soft penalty when agent changes destination mid-walk.
// Only penalizes if agent was walking toward a destination and chose a different one.
func (t *Trainer) applyDestChangePenalty(a *agent.Agent, nowSec float32, isContinuation bool) {
	// Destination change: agent was walking somewhere but changed mind
	isDestChange := !isContinuation &&
		a.IntendedDestination != -1 &&
		a.IntendedDestination != a.PosNode

	if !isDestChange {
		return
	}

	// Record the destination change
	a.History.RecordDestChange(nowSec)
	a.ConsecutiveDestChange++
	a.LastDestChangeSec = nowSec

	// Count recent changes in window
	recentChanges := a.History.CountDestChanges(nowSec, t.RewardCfg.DestChangeWindowSec)

	// Apply soft penalty only if above threshold
	if recentChanges > t.RewardCfg.DestChangeThreshold {
		excess := float32(recentChanges - t.RewardCfg.DestChangeThreshold)
		penalty := t.RewardCfg.DestChangePenalty * powf(t.RewardCfg.DestChangeScaleFactor, excess-1)
		a.Score += penalty
		if a.HasPending {
			a.PendingR += penalty
		}
		a.LogDebug(nowSec, fmt.Sprintf("⚠ DEST_CHANGE penalty: %.2f (changes=%d in %.0fs, excess=%d)",
			penalty, recentChanges, t.RewardCfg.DestChangeWindowSec, int(excess)))
	}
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
		IsBoardingOpen:  simEnv.IsBoardingOpen(a) || phase == agent.PhaseGate,
		CandidateCount: func(nodeType airport.NodeType) int {
			return simEnv.CandidateCount(a, nodeType)
		},
	}
}

// forwardBatch runs a batched forward pass through the Q-network.
// Uses ForwardBatchFn if set (for testing), otherwise uses QNet.ForwardBatch.
func (t *Trainer) forwardBatch(batch [][]float32) [][]float32 {
	if len(batch) == 0 {
		return nil
	}
	if t.ForwardBatchFn != nil {
		return t.ForwardBatchFn(batch)
	}
	return t.QNet.ForwardBatch(batch)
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

	// Train using Double DQN with Pseudo-Huber loss
	// Note: gamma is pre-computed into each transition's Discount field
	loss := t.QNet.TrainBatch(batch, t.Target, t.TrainCfg.HuberDelta)

	t.GlobalTrainSteps++

	// Sync target network weights (reuses existing network, no allocation)
	if t.GlobalTrainSteps%t.TrainCfg.TargetEvery == 0 {
		t.QNet.SyncWeightsTo(t.Target)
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

	// For KNN mode, skip PathCache - distances are precomputed in Airport.Dist
	// For grid mode, create and precompute path cache for POIs only
	var pathCache *airport.PathCache
	if cfg.WaypointMode != airport.WaypointModeKNN {
		pathCache = airport.NewPathCache(result.Grid)
		pathCache.PrecomputeFromPOIs(0) // 0 = use all CPUs
	}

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
	if err := t.QNet.Save(path, totalEp); err != nil {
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
	totalEp := t.StartEpisode + t.TrainCfg.Episodes
	path := filepath.Join(t.outDir, "qnet_final.json")
	if err := t.QNet.Save(path, totalEp); err != nil {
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
