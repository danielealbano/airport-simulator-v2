// Package main provides the training CLI for the airport simulator.
package main

import (
	"encoding/json"
	"flag"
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
	"github.com/danielealbano/airport-simulator/pkg/training"
)

func main() {
	// CLI flags
	var (
		outDir   = flag.String("out", "./runs/airport_rl", "output dir for models/logs")
		seed     = flag.Int64("seed", time.Now().UnixNano(), "random seed")
		phaseStr = flag.String("phase", "full", "curriculum phase: checkin|security|gate|full")

		episodes  = flag.Int("episodes", 500, "episodes per run")
		maxSimSec = flag.Float64("max-sim-sec", 6*60*60, "max sim seconds per episode")
		dtSec     = flag.Float64("dt-sec", config.BaseStepSec, "simulation tick seconds")

		numAgents    = flag.Int("agents", 128, "agents per episode")
		departAfter  = flag.Float64("depart-after-sec", 60*60, "minimum flight departure time")
		departSpread = flag.Float64("depart-spread-sec", 5*60*60, "flight departure spread")
		arriveMinAdv = flag.Float64("arrive-min-adv-sec", 60*60, "minimum arrival advance (before flight)")
		arriveMaxAdv = flag.Float64("arrive-max-adv-sec", 3*60*60, "maximum arrival advance (before flight)")

		// DQN
		replayCap        = flag.Int("replay", 20000, "replay buffer capacity")
		warmup           = flag.Int("warmup", 1000, "steps to collect before training")
		batchSize        = flag.Int("batch", 64, "minibatch size")
		trainEvery       = flag.Int("train-every", 10, "train every N decisions")
		targetEvery      = flag.Int("target-every", 200, "target net sync every N training steps")
		gamma            = flag.Float64("gamma", 0.995, "discount factor")
		epsStart         = flag.Float64("eps-start", 0.7, "epsilon start")
		epsEnd           = flag.Float64("eps-end", 0.05, "epsilon end")
		epsDecayEpisodes = flag.Int("eps-decay-episodes", 300, "epsilon decay episodes")

		lr       = flag.Float64("lr", 0.0008, "learning rate")
		gradClip = flag.Float64("grad-clip", 1.0, "gradient clip")

		// Model I/O
		loadPath  = flag.String("load", "", "load existing model")
		resume    = flag.Bool("resume", false, "auto-load latest checkpoint and continue training")
		saveEvery = flag.Int("save-every", 25, "save model every N episodes")

		// Airport generation - Outside zone
		zOutW     = flag.Float64("zoutw", 40, "outside zone width")
		zOutH     = flag.Float64("zouth", 80, "outside zone height")
		busDrops  = flag.Int("bus-drops", 1, "bus drop spots")
		carDrops  = flag.Int("car-drops", 1, "car drop spots")
		taxiDrops = flag.Int("taxi-drops", 1, "taxi drop spots")
		entrances = flag.Int("entrances", 3, "entrance nodes")
		wpOut     = flag.Int("wpout", 20, "waypoints outside zone")

		// Airport generation - Landside zone
		z0w = flag.Float64("z0w", 200, "zone0 width")
		z0h = flag.Float64("z0h", 120, "zone0 height")
		wp0 = flag.Int("wp0", 80, "waypoints zone0")

		// Airport generation - Airside zone
		z1w = flag.Float64("z1w", 260, "zone1 width")
		z1h = flag.Float64("z1h", 140, "zone1 height")
		wp1 = flag.Int("wp1", 100, "waypoints zone1")

		kNN = flag.Int("knn", 5, "k-nearest edges per node")

		checkins   = flag.Int("checkins", 8, "checkin desks")
		securities = flag.Int("securities", 3, "security checkpoints")
		gates      = flag.Int("gates", 8, "gates")

		food0   = flag.Int("food0", 4, "food stalls zone0")
		drink0  = flag.Int("drink0", 4, "drink stalls zone0")
		wc0     = flag.Int("wc0", 5, "wc zone0")
		bench0  = flag.Int("bench0", 6, "benches zone0")
		social0 = flag.Int("social0", 2, "social spots zone0")
		calm0   = flag.Int("calm0", 2, "calm spots zone0")

		food1   = flag.Int("food1", 6, "food stalls zone1")
		drink1  = flag.Int("drink1", 6, "drink stalls zone1")
		wc1     = flag.Int("wc1", 5, "wc zone1")
		bench1  = flag.Int("bench1", 8, "benches zone1")
		social1 = flag.Int("social1", 2, "social spots zone1")
		calm1   = flag.Int("calm1", 2, "calm spots zone1")

		// Visualization server
		vizPort    = flag.Int("viz-port", 8080, "visualization server port")
		vizEnabled = flag.Bool("viz", false, "enable visualization server")
		vizSpeed   = flag.Float64("speed", 50.0, "simulation speed multiplier (1-50)")

		// Walking mode
		walkPath = flag.Bool("walk-path", false, "walk through waypoints instead of direct")

		// Starting score scaling
		startScoreBase = flag.Float64("start-score-base", 4.0, "starting score base per hour of wait")
		startScoreExp  = flag.Float64("start-score-exp", 1.3, "starting score exponent for scaling")
	)
	flag.Parse()

	phase := agent.ParsePhase(*phaseStr)

	fmt.Println("=== Airport NPC RL (LOOM + DQN) ===")
	fmt.Printf("phase=%s episodes=%d agents=%d seed=%d\n", phase.String(), *episodes, *numAgents, *seed)
	if *resume {
		fmt.Println("Resume mode enabled - will auto-load latest checkpoint")
	}

	// Configs
	rewCfg := config.DefaultRewardCfg()
	rewCfg.StartingScoreBase = float32(*startScoreBase)
	rewCfg.StartingScoreExponent = float32(*startScoreExp)
	needsCfg := config.DefaultNeedsCfg()

	// Model init/load
	var q *nn.QNet
	var err error
	startEpisode := 0

	// Handle --resume flag: find latest checkpoint
	effectiveLoadPath := *loadPath
	if *resume && effectiveLoadPath == "" {
		latestPath, latestEp := training.FindLatestCheckpoint(*outDir)
		if latestPath != "" {
			effectiveLoadPath = latestPath
			startEpisode = latestEp
			fmt.Printf("Resume: found checkpoint at episode %d\n", latestEp)
		} else {
			fmt.Println("Resume: no checkpoint found, starting fresh")
		}
	}

	if effectiveLoadPath != "" {
		q, err = nn.Load(effectiveLoadPath, "qnet")
		if err != nil {
			fmt.Printf("Failed to load model: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Loaded model:", effectiveLoadPath)

		// If loading without resume flag, try to extract episode from filename
		if !*resume && startEpisode == 0 {
			startEpisode = training.ExtractEpisodeFromPath(effectiveLoadPath)
		}
	} else {
		q = nn.NewQNet(*seed)
	}

	// Target network
	_ = os.MkdirAll(*outDir, 0o755)
	tmpTarget := filepath.Join(*outDir, "tmp_target.json")
	_ = q.Save(tmpTarget, "qnet")
	target, _ := nn.Load(tmpTarget, "qnet")

	replay := nn.NewReplay(*replayCap, *seed+1)
	rng := rand.New(rand.NewSource(*seed + 2))

	globalDecisionCount := 0
	globalTrainSteps := 0

	// Visualization server
	var vizServer *server.Server
	var paused int32 // atomic flag for pause state
	var speedMult = *vizSpeed

	if *vizEnabled {
		vizServer = server.NewServer(*vizPort)
		vizServer.GetHub().SetPauseCallback(func(p bool) {
			if p {
				atomic.StoreInt32(&paused, 1)
			} else {
				atomic.StoreInt32(&paused, 0)
			}
		})
		vizServer.GetHub().SetSpeedChangeCallback(func(s float64) {
			if s > 0 && s <= 50 {
				speedMult = s
			}
		})

		// Set and broadcast settings
		settings := server.SettingsDTO{
			WalkPath:      *walkPath,
			ShowWaypoints: *walkPath, // Show waypoints only when walk-path mode is enabled
		}
		vizServer.SetSettings(settings)
		vizServer.Start()
		vizServer.GetHub().BroadcastSettings(settings)

		fmt.Printf("Visualization server started on http://localhost:%d\n", *vizPort)
	}

	// Throttle for visualization updates
	lastVizUpdate := time.Now()
	vizUpdateInterval := time.Millisecond * 50 // ~20 FPS

	// Real-time pacing for visualization mode
	var lastTickTime time.Time

	for ep := 1; ep <= *episodes; ep++ {
		// Total episode number (for saving and logging)
		totalEp := startEpisode + ep

		// Random orientation for training variation (reproducible via seed)
		orientRng := rand.New(rand.NewSource(*seed + int64(totalEp*77777)))
		flipH := orientRng.Float32() < 0.5
		flipV := orientRng.Float32() < 0.5
		swapXY := orientRng.Float32() < 0.5

		// Generate airport
		apCfg := airport.GenerateCfg{
			Seed: *seed + int64(totalEp*99991),

			// Outside zone
			ZOutW:          float32(*zOutW),
			ZOutH:          float32(*zOutH),
			BusDrops:       *busDrops,
			CarDrops:       *carDrops,
			TaxiDrops:      *taxiDrops,
			Entrances:      *entrances,
			WaypointsZoneO: *wpOut,

			// Landside
			WaypointsZone0: *wp0,
			Z0W:            float32(*z0w),
			Z0H:            float32(*z0h),

			// Airside
			WaypointsZone1: *wp1,
			Z1W:            float32(*z1w),
			Z1H:            float32(*z1h),

			Checkins:   *checkins,
			Securities: *securities,
			Gates:      *gates,

			FoodZone0:   *food0,
			DrinkZone0:  *drink0,
			WCZone0:     *wc0,
			BenchZone0:  *bench0,
			SocialZone0: *social0,
			CalmZone0:   *calm0,

			FoodZone1:   *food1,
			DrinkZone1:  *drink1,
			WCZone1:     *wc1,
			BenchZone1:  *bench1,
			SocialZone1: *social1,
			CalmZone1:   *calm1,

			KNearest:       *kNN,
			FlipHorizontal: flipH,
			FlipVertical:   flipV,
			SwapXY:         swapXY,
		}
		ap := airport.Generate(apCfg)

		// Create environment
		weather := env.DefaultWeather()
		simEnv := env.NewEnv(ap, *numAgents, *seed+int64(totalEp*1337), float32(*departAfter), float32(*departSpread), float32(*arriveMinAdv), float32(*arriveMaxAdv), weather, *walkPath, rewCfg)

		// Update visualization server with new airport and settings
		if vizServer != nil {
			airportDTO := server.ConvertAirportToDTO(ap)
			vizServer.SetAirport(airportDTO)
			vizServer.GetHub().BroadcastAirport(airportDTO)
			vizServer.GetHub().BroadcastSettings(vizServer.GetSettings())
		}

		dt := float32(*dtSec)
		maxT := float32(*maxSimSec)

		// Epsilon schedule (based on total episodes including resumed)
		eps := float32(*epsEnd)
		if totalEp < *epsDecayEpisodes {
			t := float32(totalEp) / float32(maxInt(1, *epsDecayEpisodes))
			eps = float32(*epsStart)*(1-t) + float32(*epsEnd)*t
		}

		epReturn := float32(0)
		epDecisions := 0
		episodeLosses := make([]float32, 0)

		// Reset tick timing at start of episode
		lastTickTime = time.Now()

		for simEnv.NowSec < maxT {
			// Handle pause state
			for atomic.LoadInt32(&paused) == 1 {
				time.Sleep(time.Millisecond * 100)
				lastTickTime = time.Now() // Reset timing after unpause
			}

			// Real-time pacing for visualization mode
			if vizServer != nil {
				const tickDuration = time.Millisecond * 50 // Fixed real-time per tick
				elapsed := time.Since(lastTickTime)
				if elapsed < tickDuration {
					time.Sleep(tickDuration - elapsed)
				}
				lastTickTime = time.Now()
			}

			// Tick environment (with speed multiplier for simulation time)
			effectiveDt := dt * float32(speedMult)
			simEnv.Tick(effectiveDt, needsCfg)

			// Process each agent
			for i := range simEnv.Agents {
				a := &simEnv.Agents[i]
				if a.Done {
					continue
				}

				// Reward tick
				rt := simEnv.RewardTick(a, rewCfg, dt, phase)
				epReturn += rt
				a.Score += rt
				if a.HasPending {
					a.PendingR += rt
					a.PendingT += dt
				}

				// Task completion (only after walking is done)
				if a.Task.Active && a.Task.RemainSec <= 0 && !a.Walking.Active {
					stageBonus := simEnv.FinishTask(a, needsCfg)
					if stageBonus > 0 {
						bonus := env.StageBonus(a.Stage, phase, rewCfg)
						epReturn += bonus
						a.Score += bonus
						if a.HasPending {
							a.PendingR += bonus
						}
					}

					doneNow := a.Done

					// Build transition
					if a.HasPending {
						checker := &agent.LegalActionsChecker{
							Airport:         ap,
							Phase:           phase,
							OtherAgentsNear: simEnv.HasNearbyAgents(a, 20),
						}
						legal2 := agent.LegalActions(a, checker)
						s2 := simEnv.Observe(a, legal2)

						discSteps := a.PendingT / float32(config.BaseStepSec)
						disc := powf(float32(*gamma), discSteps)

						replay.Add(nn.Transition{
							S:        a.LastObs,
							A:        int(a.LastAct),
							R:        a.PendingR,
							S2:       s2,
							Done:     doneNow,
							Legal2:   legal2,
							Discount: disc,
						})

						a.HasPending = false
						a.PendingR = 0
						a.PendingT = 0
					}
				}

				// Queue abandonment decision (periodic while in queue)
				if a.IsInQueue() && simEnv.CanAbandonQueue(a) {
					a.QueueTickCounter++
					if a.QueueTickCounter >= agent.QueueDecisionInterval {
						a.QueueTickCounter = 0

						// Get new observation and legal actions
						checker := &agent.LegalActionsChecker{
							Airport:         ap,
							Phase:           phase,
							OtherAgentsNear: simEnv.HasNearbyAgents(a, 20),
						}
						legal := agent.LegalActions(a, checker)
						obs := simEnv.Observe(a, legal)

						qvals := q.Forward(obs)
						newAct := nn.EpsilonGreedy(qvals, legal, eps, rng)

						// If different action chosen, abandon queue
						if agent.Action(newAct) != a.Task.Action {
							// Apply abandonment penalty
							penalty := simEnv.AbandonQueue(a, rewCfg)
							epReturn += penalty
							a.Score += penalty
							if a.HasPending {
								a.PendingR += penalty
							}

							// Build transition for abandonment
							if a.HasPending {
								legal2 := agent.LegalActions(a, checker)
								s2 := simEnv.Observe(a, legal2)

								discSteps := a.PendingT / float32(config.BaseStepSec)
								disc := powf(float32(*gamma), discSteps)

								replay.Add(nn.Transition{
									S:        a.LastObs,
									A:        int(a.LastAct),
									R:        a.PendingR,
									S2:       s2,
									Done:     false,
									Legal2:   legal2,
									Discount: disc,
								})

								a.HasPending = false
								a.PendingR = 0
								a.PendingT = 0
							}

							// Start new task
							targetNode := simEnv.ChooseTargetForAction(a, agent.Action(newAct))
							if !agent.Action(newAct).IsGroundAction() && targetNode != a.PosNode {
								simEnv.StartWalking(a, targetNode)
							}
							simEnv.StartTask(a, agent.Action(newAct), targetNode)

							// Track pending
							a.LastObs = obs
							a.LastAct = agent.Action(newAct)
							a.LastLegal = legal
							a.HasPending = true
							a.PendingR = 0
							a.PendingT = 0

							globalDecisionCount++
							epDecisions++
						}
					}
				}

				// New decision if idle
				if a.IsIdle() {
					checker := &agent.LegalActionsChecker{
						Airport:         ap,
						Phase:           phase,
						OtherAgentsNear: simEnv.HasNearbyAgents(a, 20),
					}
					legal := agent.LegalActions(a, checker)
					obs := simEnv.Observe(a, legal)

					qvals := q.Forward(obs)
					act := nn.EpsilonGreedy(qvals, legal, eps, rng)

					// Start task
					targetNode := simEnv.ChooseTargetForAction(a, agent.Action(act))
					if !agent.Action(act).IsGroundAction() && targetNode != a.PosNode {
						simEnv.StartWalking(a, targetNode)
					}
					simEnv.StartTask(a, agent.Action(act), targetNode)

					// Track pending
					a.LastObs = obs
					a.LastAct = agent.Action(act)
					a.LastLegal = legal
					a.HasPending = true
					a.PendingR = 0
					a.PendingT = 0

					globalDecisionCount++
					epDecisions++
				}
			}

			// Check all done
			if simEnv.AllDone() {
				break
			}

			// Broadcast state to visualization clients
			if vizServer != nil && time.Since(lastVizUpdate) >= vizUpdateInterval {
				avgLoss := computeAvgLoss(episodeLosses)
				state := server.BuildStateDTO(
					simEnv, ap, totalEp, startEpisode+*episodes,
					phase, eps, epReturn, epDecisions,
					replay.Len(), globalTrainSteps, float32(*maxSimSec), avgLoss,
				)
				vizServer.GetHub().BroadcastState(state)
				lastVizUpdate = time.Now()
			}

			// Train
			if replay.Len() >= *warmup && (globalDecisionCount%*trainEvery == 0) {
				batch := replay.Sample(*batchSize)
				trainCfg := nn.TrainConfig{
					LearningRate: *lr,
					GradientClip: *gradClip,
				}
				loss, err := q.TrainBatch(batch, target, *gamma, trainCfg)
				if err != nil {
					fmt.Println("train error:", err)
				} else {
					episodeLosses = append(episodeLosses, loss)
				}

				globalTrainSteps++

				// Sync target
				if globalTrainSteps%*targetEvery == 0 {
					_ = q.Save(tmpTarget, "qnet")
					target, _ = nn.Load(tmpTarget, "qnet")
				}
			}
		}

		avgLoss := computeAvgLoss(episodeLosses)
		fmt.Printf("ep=%d (total=%d) return=%.3f decisions=%d replay=%d eps=%.3f avgLoss=%.6f\n",
			ep, totalEp, epReturn, epDecisions, replay.Len(), eps, avgLoss)

		// Broadcast episode completion with stats and final agent states
		if vizServer != nil {
			summary := server.BuildEpisodeSummary(simEnv, ap, totalEp, epReturn, phase.String())
			vizServer.GetHub().BroadcastEpisode(summary)
		}

		// Save checkpoint
		if *saveEvery > 0 && ep%*saveEvery == 0 {
			path := filepath.Join(*outDir, fmt.Sprintf("qnet_ep_%06d.json", totalEp))
			if err := q.Save(path, "qnet"); err != nil {
				fmt.Println("save error:", err)
			} else {
				fmt.Println("saved:", path)
			}

			// Save metadata
			meta := map[string]any{
				"episode":       totalEp,
				"session_ep":    ep,
				"start_episode": startEpisode,
				"phase":         phase.String(),
				"seed":          *seed,
				"time":          time.Now().Format(time.RFC3339),
			}
			b, _ := json.MarshalIndent(meta, "", "  ")
			_ = os.WriteFile(filepath.Join(*outDir, "latest_meta.json"), b, 0o644)
		}
	}

	// Final save
	path := filepath.Join(*outDir, "qnet_final.json")
	if err := q.Save(path, "qnet"); err != nil {
		fmt.Println("save error:", err)
	} else {
		fmt.Println("saved:", path)
	}

	fmt.Println("done.")
}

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
