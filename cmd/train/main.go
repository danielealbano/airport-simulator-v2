// Package main provides the training CLI for the airport simulator.
package main

import (
	"flag"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/config"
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

		episodes  = flag.Int("episodes", 200, "episodes per run")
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
		epsDecayEpisodes = flag.Int("eps-decay-episodes", 150, "epsilon decay episodes")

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

	// Load or create model
	qnet, startEpisode := loadModel(*loadPath, *resume, *outDir, *seed)

	// Build configs
	rewCfg := config.DefaultRewardCfg()
	rewCfg.StartingScoreBase = float32(*startScoreBase)
	rewCfg.StartingScoreExponent = float32(*startScoreExp)

	trainerCfg := training.TrainerCfg{
		Episodes:         *episodes,
		MaxSimSec:        *maxSimSec,
		DtSec:            *dtSec,
		NumAgents:        *numAgents,
		DepartAfterSec:   *departAfter,
		DepartSpreadSec:  *departSpread,
		ArriveMinAdvSec:  *arriveMinAdv,
		ArriveMaxAdvSec:  *arriveMaxAdv,
		WalkPath:         *walkPath,
		Warmup:           *warmup,
		BatchSize:        *batchSize,
		TrainEvery:       *trainEvery,
		TargetEvery:      *targetEvery,
		Gamma:            *gamma,
		EpsStart:         *epsStart,
		EpsEnd:           *epsEnd,
		EpsDecayEpisodes: *epsDecayEpisodes,
		LearningRate:     *lr,
		GradientClip:     *gradClip,
		SaveEvery:        *saveEvery,
		OutDir:           *outDir,
	}

	airportCfg := airport.GenerateCfg{
		ZOutW:          float32(*zOutW),
		ZOutH:          float32(*zOutH),
		BusDrops:       *busDrops,
		CarDrops:       *carDrops,
		TaxiDrops:      *taxiDrops,
		Entrances:      *entrances,
		WaypointsZoneO: *wpOut,
		WaypointsZone0: *wp0,
		Z0W:            float32(*z0w),
		Z0H:            float32(*z0h),
		WaypointsZone1: *wp1,
		Z1W:            float32(*z1w),
		Z1H:            float32(*z1h),
		Checkins:       *checkins,
		Securities:     *securities,
		Gates:          *gates,
		FoodZone0:      *food0,
		DrinkZone0:     *drink0,
		WCZone0:        *wc0,
		BenchZone0:     *bench0,
		SocialZone0:    *social0,
		CalmZone0:      *calm0,
		FoodZone1:      *food1,
		DrinkZone1:     *drink1,
		WCZone1:        *wc1,
		BenchZone1:     *bench1,
		SocialZone1:    *social1,
		CalmZone1:      *calm1,
		KNearest:       *kNN,
	}

	// Create trainer
	trainer := training.NewTrainer(
		qnet, *replayCap, *seed,
		trainerCfg, rewCfg, config.DefaultNeedsCfg(), airportCfg,
		startEpisode,
	)

	// Setup visualization if enabled
	if *vizEnabled {
		vizServer, paused, speedMult := setupVisualization(*vizPort, *vizSpeed, *walkPath)
		trainer.SetVisualization(vizServer, paused, speedMult)
		fmt.Printf("Visualization server started on http://localhost:%d\n", *vizPort)
	}

	// Run training
	trainer.Run(*episodes, phase)

	// Final save
	if err := trainer.SaveFinal(); err != nil {
		fmt.Println("save error:", err)
	}

	fmt.Println("done.")
}

// loadModel loads an existing model or creates a new one.
func loadModel(loadPath string, resume bool, outDir string, seed int64) (*nn.QNet, int) {
	startEpisode := 0
	effectiveLoadPath := loadPath

	if resume && effectiveLoadPath == "" {
		latestPath, latestEp := training.FindLatestCheckpoint(outDir)
		if latestPath != "" {
			effectiveLoadPath = latestPath
			startEpisode = latestEp
			fmt.Printf("Resume: found checkpoint at episode %d\n", latestEp)
		} else {
			fmt.Println("Resume: no checkpoint found, starting fresh")
		}
	}

	if effectiveLoadPath != "" {
		q, err := nn.Load(effectiveLoadPath, "qnet")
		if err != nil {
			fmt.Printf("Failed to load model: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Loaded model:", effectiveLoadPath)

		if !resume && startEpisode == 0 {
			startEpisode = training.ExtractEpisodeFromPath(effectiveLoadPath)
		}
		return q, startEpisode
	}

	return nn.NewQNet(seed), startEpisode
}

// setupVisualization creates and starts the visualization server.
func setupVisualization(port int, speed float64, walkPath bool) (*server.Server, *int32, *float64) {
	var paused int32
	speedMult := speed

	vizServer := server.NewServer(port)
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

	settings := server.SettingsDTO{
		WalkPath:      walkPath,
		ShowWaypoints: walkPath,
	}
	vizServer.SetSettings(settings)
	vizServer.Start()
	vizServer.GetHub().BroadcastSettings(settings)

	return vizServer, &paused, &speedMult
}
