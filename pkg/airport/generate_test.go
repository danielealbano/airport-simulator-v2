package airport

import (
	"testing"
)

func TestGenerateWithOrientationTransforms(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseResult := GenerateWithGrid(baseCfg)
	baseAp := baseResult.Airport

	// Generate with horizontal flip
	flipHCfg := baseCfg
	flipHCfg.FlipHorizontal = true
	flipHResult := GenerateWithGrid(flipHCfg)
	flipHAp := flipHResult.Airport

	// Node count should be the same
	if len(flipHAp.Nodes) != len(baseAp.Nodes) {
		t.Errorf("FlipH: Node count mismatch: got %d, expected %d",
			len(flipHAp.Nodes), len(baseAp.Nodes))
	}
}

func TestGenerateWithVerticalFlip(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseResult := GenerateWithGrid(baseCfg)
	baseAp := baseResult.Airport

	// Generate with vertical flip
	flipVCfg := baseCfg
	flipVCfg.FlipVertical = true
	flipVResult := GenerateWithGrid(flipVCfg)
	flipVAp := flipVResult.Airport

	if len(flipVAp.Nodes) != len(baseAp.Nodes) {
		t.Errorf("FlipV: Node count mismatch: got %d, expected %d",
			len(flipVAp.Nodes), len(baseAp.Nodes))
	}
}

func TestGenerateWithSwapXY(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseResult := GenerateWithGrid(baseCfg)
	baseAp := baseResult.Airport

	// Generate with XY swap
	swapCfg := baseCfg
	swapCfg.SwapXY = true
	swapResult := GenerateWithGrid(swapCfg)
	swapAp := swapResult.Airport

	if len(swapAp.Nodes) != len(baseAp.Nodes) {
		t.Errorf("SwapXY: Node count mismatch: got %d, expected %d",
			len(swapAp.Nodes), len(baseAp.Nodes))
	}
}

func TestStrategicCheckinPlacement(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	ap := result.Airport

	// Check-ins should be near the left side of landside (entrance)
	checkins := ap.GetNodesByTypeZone(ZoneLandside, NodeCheckin)
	if len(checkins) == 0 {
		t.Error("No check-ins found")
		return
	}

	// In grid system, check-ins are placed near entrance
	for _, id := range checkins {
		n := ap.Nodes[id]
		// Should be in the left 40% of landside
		maxX := float32(cfg.ZOutW) + float32(cfg.Z0W)*0.4
		if n.X > maxX {
			t.Errorf("Check-in %d at X=%f should be in left 40%% of landside (max %f)",
				id, n.X, maxX)
		}
	}
}

func TestStrategicSecurityPlacement(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	ap := result.Airport

	// Security entries should be near the right edge of landside (boundary)
	secEntries := ap.GetNodesByTypeZone(ZoneLandside, NodeSecurityEntry)
	if len(secEntries) == 0 {
		t.Error("No security entries found")
		return
	}

	for _, id := range secEntries {
		n := ap.Nodes[id]
		// Should be within 5 cells of right boundary of landside
		minX := float32(cfg.ZOutW+cfg.Z0W) - 5
		if n.X < minX {
			t.Errorf("Security entry %d at X=%f should be near right edge of landside (min %f)",
				id, n.X, minX)
		}
	}
}

func TestStrategicGatePlacement(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	ap := result.Airport

	// Gates should be in airside zone
	gatesNodes := ap.GetNodesByTypeZone(ZoneAirside, NodeGate)
	if len(gatesNodes) == 0 {
		t.Error("No gates found")
		return
	}

	for _, id := range gatesNodes {
		n := ap.Nodes[id]
		if n.Zone != ZoneAirside {
			t.Errorf("Gate %d should be in airside zone", id)
		}
	}
}

func TestSmokingAreasExist(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	ap := result.Airport

	// Check smoking areas
	smokingLandside := ap.GetNodesByTypeZone(ZoneLandside, NodeSmokingArea)
	if len(smokingLandside) != 1 {
		t.Errorf("Expected 1 smoking area in landside, got %d", len(smokingLandside))
	}

	smokingAirside := ap.GetNodesByTypeZone(ZoneAirside, NodeSmokingArea)
	if len(smokingAirside) != 1 {
		t.Errorf("Expected 1 smoking area in airside, got %d", len(smokingAirside))
	}
}

func TestCombinedTransforms(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseResult := GenerateWithGrid(baseCfg)
	baseAp := baseResult.Airport

	// Generate with all transforms
	allCfg := baseCfg
	allCfg.FlipHorizontal = true
	allCfg.FlipVertical = true
	allCfg.SwapXY = true
	allResult := GenerateWithGrid(allCfg)
	allAp := allResult.Airport

	// Node count should be the same
	if len(allAp.Nodes) != len(baseAp.Nodes) {
		t.Errorf("Node count differs with all transforms: %d vs %d",
			len(allAp.Nodes), len(baseAp.Nodes))
	}
}

func TestDropNodesExist(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	ap := result.Airport

	busDrops := ap.GetNodesByTypeZone(ZoneOutside, NodeBusDrop)
	if len(busDrops) != cfg.BusDrops {
		t.Errorf("Expected %d bus drops, got %d", cfg.BusDrops, len(busDrops))
	}

	carDrops := ap.GetNodesByTypeZone(ZoneOutside, NodeCarDrop)
	if len(carDrops) != cfg.CarDrops {
		t.Errorf("Expected %d car drops, got %d", cfg.CarDrops, len(carDrops))
	}

	taxiDrops := ap.GetNodesByTypeZone(ZoneOutside, NodeTaxiDrop)
	if len(taxiDrops) != cfg.TaxiDrops {
		t.Errorf("Expected %d taxi drops, got %d", cfg.TaxiDrops, len(taxiDrops))
	}
}

func TestEntrancesExist(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	ap := result.Airport

	// Entrances are on the border between outside and landside
	// They may be assigned to either zone in the grid system
	entrancesOutside := ap.GetNodesByTypeZone(ZoneOutside, NodeEntrance)
	entrancesLandside := ap.GetNodesByTypeZone(ZoneLandside, NodeEntrance)
	totalEntrances := len(entrancesOutside) + len(entrancesLandside)

	if totalEntrances != cfg.Entrances {
		t.Errorf("Expected %d entrances, got %d", cfg.Entrances, totalEntrances)
	}
}

func TestGridIsGenerated(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)

	if result.Grid == nil {
		t.Fatal("Grid should not be nil")
	}

	totalWidth := cfg.ZOutW + cfg.Z0W + cfg.Z1W
	if result.Grid.Width != totalWidth {
		t.Errorf("Grid width should be %d, got %d", totalWidth, result.Grid.Width)
	}
	if result.Grid.Height != cfg.Height {
		t.Errorf("Grid height should be %d, got %d", cfg.Height, result.Grid.Height)
	}
}

func TestGridZones(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	grid := result.Grid

	// Check zone boundaries are set correctly
	if grid.OutsideMaxX != cfg.ZOutW {
		t.Errorf("OutsideMaxX should be %d, got %d", cfg.ZOutW, grid.OutsideMaxX)
	}
	if grid.LandsideMaxX != cfg.ZOutW+cfg.Z0W {
		t.Errorf("LandsideMaxX should be %d, got %d", cfg.ZOutW+cfg.Z0W, grid.LandsideMaxX)
	}

	// Verify zone assignments
	if grid.GetZone(cfg.ZOutW/2, cfg.Height/2) != ZoneOutside {
		t.Error("Middle of outside zone should be ZoneOutside")
	}
	if grid.GetZone(cfg.ZOutW+cfg.Z0W/2, cfg.Height/2) != ZoneLandside {
		t.Error("Middle of landside zone should be ZoneLandside")
	}
	if grid.GetZone(cfg.ZOutW+cfg.Z0W+cfg.Z1W/2, cfg.Height/2) != ZoneAirside {
		t.Error("Middle of airside zone should be ZoneAirside")
	}
}

func TestNodeCountMatchesGridCells(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)

	expectedNodes := result.Grid.TotalCells()
	actualNodes := len(result.Airport.Nodes)

	if actualNodes != expectedNodes {
		t.Errorf("Expected %d nodes (one per cell), got %d", expectedNodes, actualNodes)
	}
}

func TestThermalDataGenerated(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	result := GenerateWithGrid(cfg)
	grid := result.Grid

	// Radiators should be placed
	if len(grid.Radiators) == 0 {
		t.Error("Expected at least one radiator to be placed")
	}

	// Temperatures should be calculated
	// Outside zone should have base temp
	outsideTemp := grid.GetTemperature(cfg.ZOutW/2, cfg.Height/2)
	if outsideTemp != grid.BaseTemp {
		t.Errorf("Outside zone temp should be base temp %f, got %f", grid.BaseTemp, outsideTemp)
	}
}

func TestSpacingWithDifferentSeeds(t *testing.T) {
	// Test that generation works with different seeds
	for seed := int64(1); seed <= 5; seed++ {
		cfg := DefaultGenerateCfg()
		cfg.Seed = seed
		result := GenerateWithGrid(cfg)
		ap := result.Airport

		// Basic check: airport is generated
		if len(ap.Nodes) == 0 {
			t.Errorf("Seed %d: No nodes generated", seed)
		}

		// Check that POIs exist
		food := ap.GetNodesByTypeZone(ZoneLandside, NodeFood)
		food = append(food, ap.GetNodesByTypeZone(ZoneAirside, NodeFood)...)
		if len(food) < cfg.FoodZone0+cfg.FoodZone1-2 { // Allow some tolerance
			t.Errorf("Seed %d: Expected ~%d food nodes, got %d",
				seed, cfg.FoodZone0+cfg.FoodZone1, len(food))
		}
	}
}
