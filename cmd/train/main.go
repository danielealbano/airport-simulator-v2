// Package main provides the training CLI for the airport simulator.
package main

import (
	"errors"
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
		maxSimSec = flag.Float64("max-sim-sec", 60*60, "max sim seconds per episode")
		dtSec     = flag.Float64("dt-sec", config.BaseStepSec, "simulation tick seconds")

		numAgents   = flag.Int("agents", 128, "agents per episode")
		departAfter = flag.Float64("depart-after-sec", 60*60, "flight departure time")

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
		epsOffset        = flag.Int("eps-offset", -1, "episode offset for epsilon decay (-1 = use checkpoint episode, 0 = fresh start)")

		lr         = flag.Float64("lr", 0.0008, "learning rate")
		huberDelta = flag.Float64("huber-delta", 1.0, "Pseudo-Huber loss delta")
		useGPU     = flag.Bool("gpu", false, "use WebGPU backend for training")

		// Model I/O
		loadPath  = flag.String("load", "", "load existing model")
		resume    = flag.Bool("resume", false, "auto-load latest checkpoint and continue training")
		saveEvery = flag.Int("save-every", 25, "save model every N episodes")

		// Eval mode
		evalOnly     = flag.Bool("eval", false, "run in eval-only mode (no training, no replay)")
		evalEvery    = flag.Int("eval-every", 0, "run eval every N episodes (0=disabled)")
		evalEpisodes = flag.Int("eval-episodes", 1, "number of eval episodes per cycle")
		evalMinEps   = flag.Float64("eval-min-eps", 0, "minimum epsilon in eval mode (0=greedy, prevents stuck agents)")

		// Airport generation - Grid dimensions (in meters/cells)
		zOutW  = flag.Int("zoutw", 15, "outside zone width in cells")
		zOutH  = flag.Int("zouth", 30, "outside zone height in cells")
		z0w    = flag.Int("z0w", 35, "zone0 (landside) width in cells")
		z1w    = flag.Int("z1w", 50, "zone1 (airside) width in cells")
		height = flag.Int("height", 30, "total height in cells")

		// Drop-off points
		busDrops  = flag.Int("bus-drops", 1, "bus drop spots")
		carDrops  = flag.Int("car-drops", 1, "car drop spots")
		taxiDrops = flag.Int("taxi-drops", 1, "taxi drop spots")
		entrances = flag.Int("entrances", 3, "entrance nodes")

		// Critical infrastructure
		checkins   = flag.Int("checkins", 4, "checkin desks")
		securities = flag.Int("securities", 3, "security checkpoints")
		gates      = flag.Int("gates", 6, "gates")

		// POIs
		food0   = flag.Int("food0", 3, "food stalls zone0")
		drink0  = flag.Int("drink0", 3, "drink stalls zone0")
		wc0     = flag.Int("wc0", 2, "wc zone0")
		bench0  = flag.Int("bench0", 3, "benches zone0")
		social0 = flag.Int("social0", 1, "social spots zone0")
		calm0   = flag.Int("calm0", 1, "calm spots zone0")

		food1   = flag.Int("food1", 4, "food stalls zone1")
		drink1  = flag.Int("drink1", 4, "drink stalls zone1")
		wc1     = flag.Int("wc1", 2, "wc zone1")
		bench1  = flag.Int("bench1", 4, "benches zone1")
		social1 = flag.Int("social1", 1, "social spots zone1")
		calm1   = flag.Int("calm1", 1, "calm spots zone1")

		minPOIDist = flag.Int("min-poi-dist", 5, "minimum distance between same-type POIs")

		// Waypoint mode
		waypointMode         = flag.String("waypoint-mode", "grid", "waypoint mode: grid|knn")
		knnK                 = flag.Int("knn-k", 5, "k-nearest neighbors for knn mode")
		minWaypointsLandside = flag.Int("min-waypoints-landside", 100, "minimum waypoints in landside zone (knn mode)")
		minWaypointsAirside  = flag.Int("min-waypoints-airside", 100, "minimum waypoints in airside zone (knn mode)")

		// Thermal config
		baseTemp       = flag.Float64("base-temp", 15.0, "base temperature (outside, no heating)")
		targetTemp     = flag.Float64("target-temp", 21.0, "target comfortable temperature")
		sqMetersPerRad = flag.Float64("sq-meters-per-radiator", 16.0, "square meters per radiator (e.g., 16 = 1 radiator per 4x4m area)")
		minRadiatorPow = flag.Float64("min-radiator-power", 10.0, "minimum radiator power (degrees at center)")

		// Visualization server
		vizPort    = flag.Int("viz-port", 8080, "visualization server port")
		vizEnabled = flag.Bool("viz", false, "enable visualization server")
		vizSpeed   = flag.Float64("speed", 20.0, "simulation speed multiplier (1-20)")

		// Walking mode
		walkPath          = flag.Bool("walk-path", true, "walk through waypoints (default true for grid)")
		waypointDecisions = flag.Bool("waypoint-decisions", false, "stop at each waypoint for model query (default false = auto-walk to destination)")

		// Starting score scaling
		startScoreBase = flag.Float64("start-score-base", 4.0, "starting score base per hour of wait")
		startScoreExp  = flag.Float64("start-score-exp", 1.3, "starting score exponent for scaling")

		// Queue behavior
		enableQueues        = flag.Bool("enable-queues", false, "enable queue capacity limits (default: agents can always queue)")
		enableQueueWait     = flag.Bool("enable-queue-wait", false, "enable queue wait times (default: agents served immediately)")
		allowFullQueues     = flag.Bool("allow-full-queues", false, "allow agents to join queues even when full (requires --enable-queues and --enable-queue-wait)")
		disableQueueAbandon = flag.Bool("disable-queue-abandon", false, "prevent agents from abandoning queues")
		serviceTimeMult     = flag.Float64("service-time-mult", 1.0, "multiplier for service times (1.0 = normal)")

		// Destination change penalty
		destChangePenalty   = flag.Bool("dest-change-penalty", false, "enable penalty for flip-flopping destinations (default: off)")
		destChangeThreshold = flag.Int("dest-change-threshold", 3, "destination changes allowed before penalty applies")
	)
	flag.Parse()

	if err := validateEvalFlags(*evalOnly, *resume, *loadPath); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(2)
	}

	phase := agent.ParsePhase(*phaseStr)

	fmt.Println("=== Airport NPC RL (Born ML + Double DQN) ===")
	if *useGPU {
		fmt.Println("GPU acceleration: enabled (WebGPU)")
	}
	fmt.Printf("phase=%s episodes=%d agents=%d seed=%d\n", phase.String(), *episodes, *numAgents, *seed)
	fmt.Printf("grid: %d×%d cells (outside=%d, landside=%d, airside=%d)\n",
		*zOutW+*z0w+*z1w, *height, *zOutW, *z0w, *z1w)
	fmt.Printf("waypoint-mode=%s", *waypointMode)
	if *waypointMode == "knn" {
		fmt.Printf(" (k=%d, min-landside=%d, min-airside=%d)", *knnK, *minWaypointsLandside, *minWaypointsAirside)
	}
	fmt.Println()
	if *resume {
		fmt.Println("Resume mode enabled - will auto-load latest checkpoint")
	}
	if *evalOnly {
		fmt.Println("Eval-only mode enabled - no training, no replay buffer updates")
	} else if *evalEvery > 0 {
		fmt.Printf("Periodic eval enabled: every %d episodes (%d eval episodes each)\n", *evalEvery, *evalEpisodes)
	}

	// Load or create model
	qnet, startEpisode := loadModel(*loadPath, *resume, *outDir, float32(*lr), *useGPU)

	// Build configs
	rewCfg := config.DefaultRewardCfg()
	rewCfg.StartingScoreBase = float32(*startScoreBase)
	rewCfg.StartingScoreExponent = float32(*startScoreExp)

	// Destination change penalty (disabled unless --dest-change-penalty flag is passed)
	if *destChangePenalty {
		rewCfg.DestChangeThreshold = *destChangeThreshold // Use flag value (default 3)
	} else {
		rewCfg.DestChangePenalty = 0
		rewCfg.DestChangeThreshold = 0
	}

	trainerCfg := training.TrainerCfg{
		Episodes:            *episodes,
		MaxSimSec:           *maxSimSec,
		DtSec:               *dtSec,
		NumAgents:           *numAgents,
		DepartAfterSec:      *departAfter,
		WalkPath:            *walkPath,
		WaypointDecisions:   *waypointDecisions,
		Warmup:              *warmup,
		BatchSize:           *batchSize,
		TrainEvery:          *trainEvery,
		TargetEvery:         *targetEvery,
		Gamma:               *gamma,
		EpsStart:            *epsStart,
		EpsEnd:              *epsEnd,
		EpsDecayEpisodes:    *epsDecayEpisodes,
		EpsOffset:           *epsOffset,
		LearningRate:        *lr,
		HuberDelta:          float32(*huberDelta),
		UseGPU:              *useGPU,
		EvalOnly:            *evalOnly,
		EvalEvery:           *evalEvery,
		EvalEpisodes:        *evalEpisodes,
		EvalMinEps:          *evalMinEps,
		SaveEvery:           *saveEvery,
		OutDir:              *outDir,
		EnableQueues:        *enableQueues,
		EnableQueueWait:     *enableQueueWait,
		AllowFullQueues:     *allowFullQueues,
		DisableQueueAbandon: *disableQueueAbandon,
		ServiceTimeMult:     *serviceTimeMult,
	}

	airportCfg := airport.GenerateCfg{
		Seed:   *seed,
		ZOutW:  *zOutW,
		ZOutH:  *zOutH,
		Z0W:    *z0w,
		Z1W:    *z1w,
		Height: *height,

		BusDrops:  *busDrops,
		CarDrops:  *carDrops,
		TaxiDrops: *taxiDrops,
		Entrances: *entrances,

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

		MinPOIDist: *minPOIDist,

		Thermal: airport.ThermalConfig{
			BaseTemp:            float32(*baseTemp),
			TargetTemp:          float32(*targetTemp),
			SqMetersPerRadiator: float32(*sqMetersPerRad),
			MinRadiatorPower:    float32(*minRadiatorPow),
		},

		WaypointMode:         airport.WaypointMode(*waypointMode),
		KNNNeighbors:         *knnK,
		MinWaypointsLandside: *minWaypointsLandside,
		MinWaypointsAirside:  *minWaypointsAirside,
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

	// Final save (skip in eval-only mode since no training occurred)
	if !*evalOnly {
		if err := trainer.SaveFinal(); err != nil {
			fmt.Println("save error:", err)
		}
	}

	fmt.Println("done.")
}

var errEvalRequiresModel = errors.New("--eval requires --load <checkpoint> or --resume (to auto-load latest from --out)")

func validateEvalFlags(evalOnly bool, resume bool, loadPath string) error {
	if !evalOnly {
		return nil
	}
	if resume || loadPath != "" {
		return nil
	}
	return errEvalRequiresModel
}

// loadModel loads an existing model or creates a new one.
func loadModel(loadPath string, resume bool, outDir string, lr float32, useGPU bool) (*nn.QNet, int) {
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
		q, epoch, err := nn.Load(effectiveLoadPath, lr, useGPU)
		if err != nil {
			fmt.Printf("Failed to load model: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Loaded model:", effectiveLoadPath)

		if !resume && startEpisode == 0 {
			startEpisode = epoch
			if startEpisode == 0 {
				startEpisode = training.ExtractEpisodeFromPath(effectiveLoadPath)
			}
		}
		return q, startEpisode
	}

	return nn.NewQNet(lr, useGPU), startEpisode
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
