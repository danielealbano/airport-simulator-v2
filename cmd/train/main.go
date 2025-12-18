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
	"time"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
	"github.com/danielealbano/airport-simulator/pkg/env"
	"github.com/danielealbano/airport-simulator/pkg/nn"
)

func main() {
	// CLI flags
	var (
		outDir   = flag.String("out", "./runs/airport_rl", "output dir for models/logs")
		seed     = flag.Int64("seed", time.Now().UnixNano(), "random seed")
		phaseStr = flag.String("phase", "full", "curriculum phase: checkin|security|gate|full")

		episodes  = flag.Int("episodes", 200, "episodes per run")
		maxSimSec = flag.Float64("max-sim-sec", 60*60, "max sim seconds per episode")
		dtSec     = flag.Float64("dt-sec", config.BaseStepSec, "simulation tick seconds")

		numAgents   = flag.Int("agents", 64, "agents per episode")
		departAfter = flag.Float64("depart-after-sec", 45*60, "flight departure time")
		speed       = flag.Float64("speed", 1.6, "agent speed (units/sec)")

		// DQN
		replayCap        = flag.Int("replay", 20000, "replay buffer capacity")
		warmup           = flag.Int("warmup", 1000, "steps to collect before training")
		batchSize        = flag.Int("batch", 64, "minibatch size")
		trainEvery       = flag.Int("train-every", 10, "train every N decisions")
		targetEvery      = flag.Int("target-every", 200, "target net sync every N training steps")
		gamma            = flag.Float64("gamma", 0.995, "discount factor")
		epsStart         = flag.Float64("eps-start", 0.7, "epsilon start")
		epsEnd           = flag.Float64("eps-end", 0.05, "epsilon end")
		epsDecayEpisodes = flag.Int("eps-decay-episodes", 150, "epsilon decay episodes")

		lr       = flag.Float64("lr", 0.0008, "learning rate")
		gradClip = flag.Float64("grad-clip", 1.0, "gradient clip")

		// Model I/O
		loadPath  = flag.String("load", "", "load existing model")
		saveEvery = flag.Int("save-every", 25, "save model every N episodes")

		// Airport generation
		z0w = flag.Float64("z0w", 200, "zone0 width")
		z0h = flag.Float64("z0h", 120, "zone0 height")
		z1w = flag.Float64("z1w", 260, "zone1 width")
		z1h = flag.Float64("z1h", 140, "zone1 height")
		z2w = flag.Float64("z2w", 120, "zone2 width")
		z2h = flag.Float64("z2h", 120, "zone2 height")

		kNN = flag.Int("knn", 5, "k-nearest edges per node")

		wp0 = flag.Int("wp0", 60, "waypoints zone0")
		wp1 = flag.Int("wp1", 80, "waypoints zone1")
		wp2 = flag.Int("wp2", 30, "waypoints zone2")

		checkins   = flag.Int("checkins", 8, "checkin desks")
		securities = flag.Int("securities", 3, "security checkpoints")
		gates      = flag.Int("gates", 8, "gates")

		food0   = flag.Int("food0", 4, "food stalls zone0")
		drink0  = flag.Int("drink0", 4, "drink stalls zone0")
		wc0     = flag.Int("wc0", 3, "wc zone0")
		urinal0 = flag.Int("urinal0", 4, "urinals zone0")
		bench0  = flag.Int("bench0", 6, "benches zone0")
		social0 = flag.Int("social0", 2, "social spots zone0")
		calm0   = flag.Int("calm0", 2, "calm spots zone0")

		food1   = flag.Int("food1", 6, "food stalls zone1")
		drink1  = flag.Int("drink1", 6, "drink stalls zone1")
		wc1     = flag.Int("wc1", 3, "wc zone1")
		urinal1 = flag.Int("urinal1", 4, "urinals zone1")
		bench1  = flag.Int("bench1", 8, "benches zone1")
		social1 = flag.Int("social1", 2, "social spots zone1")
		calm1   = flag.Int("calm1", 2, "calm spots zone1")
	)
	flag.Parse()

	phase := agent.ParsePhase(*phaseStr)

	fmt.Println("=== Airport NPC RL Training ===")
	fmt.Printf("phase=%s episodes=%d agents=%d seed=%d\n", phase.String(), *episodes, *numAgents, *seed)

	// Configs
	rewCfg := config.DefaultRewardCfg()
	needsCfg := config.DefaultNeedsCfg()

	// Model init/load
	var q *nn.QNet
	var err error
	if *loadPath != "" {
		q, err = nn.Load(*loadPath, "qnet")
		if err != nil {
			fmt.Printf("Failed to load model: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Loaded model:", *loadPath)
	} else {
		q = nn.NewQNet(*seed)
	}

	// Target network
	tmpTarget := filepath.Join(*outDir, "tmp_target.json")
	_ = os.MkdirAll(*outDir, 0o755)
	_ = q.Save(tmpTarget, "qnet")
	target, _ := nn.Load(tmpTarget, "qnet")

	replay := nn.NewReplay(*replayCap, *seed+1)
	rng := rand.New(rand.NewSource(*seed + 2))

	globalDecisionCount := 0
	globalTrainSteps := 0

	for ep := 1; ep <= *episodes; ep++ {
		// Generate airport
		apCfg := airport.GenerateCfg{
			Seed:           *seed + int64(ep*99991),
			WaypointsZone0: *wp0,
			WaypointsZone1: *wp1,
			WaypointsZone2: *wp2,
			Checkins:       *checkins,
			Securities:     *securities,
			Gates:          *gates,
			FoodZone0:      *food0,
			DrinkZone0:     *drink0,
			WCZone0:        *wc0,
			UrinalZone0:    *urinal0,
			BenchZone0:     *bench0,
			SocialZone0:    *social0,
			CalmZone0:      *calm0,
			FoodZone1:      *food1,
			DrinkZone1:     *drink1,
			WCZone1:        *wc1,
			UrinalZone1:    *urinal1,
			BenchZone1:     *bench1,
			SocialZone1:    *social1,
			CalmZone1:      *calm1,
			KNearest:       *kNN,
			Z0W:            float32(*z0w),
			Z0H:            float32(*z0h),
			Z1W:            float32(*z1w),
			Z1H:            float32(*z1h),
			Z2W:            float32(*z2w),
			Z2H:            float32(*z2h),
		}
		ap := airport.Generate(apCfg)

		// Create environment
		weather := env.DefaultWeather()
		simEnv := env.NewEnv(ap, *numAgents, *seed+int64(ep*1337), float32(*departAfter), weather)

		dt := float32(*dtSec)
		maxT := float32(*maxSimSec)
		spd := float32(*speed)
		_ = spd // TODO: use speed in walking

		// Epsilon schedule
		eps := float32(*epsEnd)
		if ep < *epsDecayEpisodes {
			t := float32(ep) / float32(max(1, *epsDecayEpisodes))
			eps = float32(*epsStart)*(1-t) + float32(*epsEnd)*t
		}

		epReturn := float32(0)
		epDecisions := 0

		for simEnv.NowSec < maxT {
			// Tick environment
			simEnv.Tick(dt, needsCfg)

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

				// Task completion
				if a.Task.Active && a.Task.RemainSec <= 0 {
					stageBonus := simEnv.FinishTask(a, needsCfg)
					if stageBonus > 0 {
						bonus := env.StageBonus(a.Stage, phase, rewCfg)
						epReturn += bonus
						a.Score += bonus
						if a.HasPending {
							a.PendingR += bonus
						}
					}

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
							Done:     a.Done,
							Legal2:   legal2,
							Discount: disc,
						})

						a.HasPending = false
						a.PendingR = 0
						a.PendingT = 0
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
					target := simEnv.ChooseTargetForAction(a, agent.Action(act))
					if !agent.Action(act).IsGroundAction() && target != a.PosNode {
						simEnv.StartWalking(a, target)
					}
					simEnv.StartTask(a, agent.Action(act), target)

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

			// Train
			if replay.Len() >= *warmup && (globalDecisionCount%*trainEvery == 0) {
				batch := replay.Sample(*batchSize)
				trainCfg := nn.TrainConfig{
					LearningRate: *lr,
					GradientClip: *gradClip,
				}
				if err := q.TrainBatch(batch, target, *gamma, trainCfg); err != nil {
					fmt.Println("train error:", err)
				}

				globalTrainSteps++

				// Sync target
				if globalTrainSteps%*targetEvery == 0 {
					_ = q.Save(tmpTarget, "qnet")
					target, _ = nn.Load(tmpTarget, "qnet")
				}
			}
		}

		fmt.Printf("ep=%d return=%.3f decisions=%d replay=%d eps=%.3f\n",
			ep, epReturn, epDecisions, replay.Len(), eps)

		// Save checkpoint
		if *saveEvery > 0 && ep%*saveEvery == 0 {
			path := filepath.Join(*outDir, fmt.Sprintf("qnet_ep_%06d.json", ep))
			if err := q.Save(path, "qnet"); err != nil {
				fmt.Println("save error:", err)
			} else {
				fmt.Println("saved:", path)
			}

			// Save metadata
			meta := map[string]any{
				"episode": ep,
				"phase":   phase.String(),
				"seed":    *seed,
				"time":    time.Now().Format(time.RFC3339),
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

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

