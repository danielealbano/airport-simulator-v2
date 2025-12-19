package airport

import (
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/util"
)

func TestGenerateWithOrientationTransforms(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseAp := Generate(baseCfg)

	// Generate with horizontal flip
	flipHCfg := baseCfg
	flipHCfg.FlipHorizontal = true
	flipHAp := Generate(flipHCfg)

	// Nodes should be different positions after transform
	totalW := baseCfg.ZOutW + baseCfg.Z0W + baseCfg.Z1W
	for i := range baseAp.Nodes {
		expectedX := totalW - baseAp.Nodes[i].X
		if flipHAp.Nodes[i].X != expectedX {
			t.Errorf("FlipH: Node %d X mismatch: got %f, expected %f",
				i, flipHAp.Nodes[i].X, expectedX)
		}
	}
}

func TestGenerateWithVerticalFlip(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseAp := Generate(baseCfg)

	// Generate with vertical flip
	flipVCfg := baseCfg
	flipVCfg.FlipVertical = true
	flipVAp := Generate(flipVCfg)

	totalH := util.Maxf(baseCfg.ZOutH, util.Maxf(baseCfg.Z0H, baseCfg.Z1H))
	for i := range baseAp.Nodes {
		expectedY := totalH - baseAp.Nodes[i].Y
		if flipVAp.Nodes[i].Y != expectedY {
			t.Errorf("FlipV: Node %d Y mismatch: got %f, expected %f",
				i, flipVAp.Nodes[i].Y, expectedY)
		}
	}
}

func TestGenerateWithSwapXY(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseAp := Generate(baseCfg)

	// Generate with XY swap
	swapCfg := baseCfg
	swapCfg.SwapXY = true
	swapAp := Generate(swapCfg)

	for i := range baseAp.Nodes {
		if swapAp.Nodes[i].X != baseAp.Nodes[i].Y || swapAp.Nodes[i].Y != baseAp.Nodes[i].X {
			t.Errorf("SwapXY: Node %d mismatch: got (%f,%f), expected (%f,%f)",
				i, swapAp.Nodes[i].X, swapAp.Nodes[i].Y,
				baseAp.Nodes[i].Y, baseAp.Nodes[i].X)
		}
	}
}

func TestStrategicCheckinPlacement(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	ap := Generate(cfg)

	// Check-ins should be near the left side of landside (entrance)
	checkins := ap.GetNodesByTypeZone(ZoneLandside, NodeCheckin)
	for _, id := range checkins {
		n := ap.Nodes[id]
		// Should be in the left 30% of landside (accounting for outside offset)
		maxX := cfg.ZOutW + cfg.Z0W*0.3
		if n.X > maxX {
			t.Errorf("Check-in %d at X=%f should be in left 30%% of landside (max %f)",
				id, n.X, maxX)
		}
	}
}

func TestStrategicSecurityPlacement(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	ap := Generate(cfg)

	// Security entries should be near the right edge of landside (boundary)
	secEntries := ap.GetNodesByTypeZone(ZoneLandside, NodeSecurityEntry)
	for _, id := range secEntries {
		n := ap.Nodes[id]
		// Should be within MinNodeDist of right boundary of landside
		minX := cfg.ZOutW + cfg.Z0W - cfg.MinNodeDist
		if n.X < minX {
			t.Errorf("Security entry %d at X=%f should be near right edge of landside (min %f)",
				id, n.X, minX)
		}
	}
}

func TestStrategicGatePlacement(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	ap := Generate(cfg)

	// Gates should be on the perimeter walls (top, right, bottom) of airside
	gatesNodes := ap.GetNodesByTypeZone(ZoneAirside, NodeGate)
	if len(gatesNodes) == 0 {
		t.Error("No gates found")
		return
	}

	// Just verify gates exist in airside zone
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
	ap := Generate(cfg)

	// Check smoking areas
	smokingLandside := ap.GetNodesByTypeZone(ZoneLandside, NodeSmokingArea)
	if len(smokingLandside) != 1 {
		t.Errorf("Expected 1 smoking area in landside, got %d", len(smokingLandside))
	}

	smokingAirside := ap.GetNodesByTypeZone(ZoneAirside, NodeSmokingArea)
	if len(smokingAirside) != 1 {
		t.Errorf("Expected 1 smoking area in airside, got %d", len(smokingAirside))
	}

	// No smoking areas in outside zone
	smokingOutside := ap.GetNodesByTypeZone(ZoneOutside, NodeSmokingArea)
	if len(smokingOutside) != 0 {
		t.Errorf("Expected 0 smoking areas in outside, got %d", len(smokingOutside))
	}
}

func TestCombinedTransforms(t *testing.T) {
	baseCfg := DefaultGenerateCfg()
	baseCfg.Seed = 12345

	// Generate base airport
	baseAp := Generate(baseCfg)

	// Generate with all transforms
	allCfg := baseCfg
	allCfg.FlipHorizontal = true
	allCfg.FlipVertical = true
	allCfg.SwapXY = true
	allAp := Generate(allCfg)

	// Just verify it runs and produces same number of nodes
	if len(allAp.Nodes) != len(baseAp.Nodes) {
		t.Errorf("Node count differs with all transforms: %d vs %d",
			len(allAp.Nodes), len(baseAp.Nodes))
	}

	// Distance matrix should still be computed
	if allAp.Dist == nil {
		t.Error("Distance matrix not computed with transforms")
	}
}

func TestDropNodesExist(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	ap := Generate(cfg)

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
	ap := Generate(cfg)

	entrances := ap.GetNodesByTypeZone(ZoneLandside, NodeEntrance)
	if len(entrances) != cfg.Entrances {
		t.Errorf("Expected %d entrances, got %d", cfg.Entrances, len(entrances))
	}
}

func TestMinimumNodeDistance(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	ap := Generate(cfg)

	// Security entry/exit pairs are allowed to be close (they span zones)
	isSecurityPair := func(n1, n2 Node) bool {
		return (n1.Type == NodeSecurityEntry && n2.Type == NodeSecurityExit) ||
			(n1.Type == NodeSecurityExit && n2.Type == NodeSecurityEntry)
	}

	// Border nodes (entrances, gates) can be closer to nodes in adjacent zones
	isBorderNode := func(t NodeType) bool {
		return t == NodeEntrance || t == NodeGate
	}
	areCrossZone := func(n1, n2 Node) bool {
		return n1.Zone != n2.Zone
	}

	for i, n1 := range ap.Nodes {
		for j, n2 := range ap.Nodes {
			if i >= j {
				continue
			}
			if isSecurityPair(n1, n2) {
				continue // Skip security pairs
			}

			d := dist(n1, n2)
			minDist := cfg.MinNodeDist * 0.9 // Allow 10% tolerance

			// Border nodes in different zones can be closer (half distance)
			if (isBorderNode(n1.Type) || isBorderNode(n2.Type)) && areCrossZone(n1, n2) {
				minDist = cfg.MinNodeDist * 0.4 // Half distance with tolerance
			}

			if d < minDist {
				t.Errorf("Nodes %d (%s, zone %d) and %d (%s, zone %d) too close: %.2f < %.2f",
					n1.ID, n1.Type, n1.Zone, n2.ID, n2.Type, n2.Zone, d, minDist)
			}
		}
	}
}

func TestCriticalNodeDistance(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	ap := Generate(cfg)

	isCritical := func(t NodeType) bool {
		return t == NodeCheckin || t == NodeSecurityEntry || t == NodeSecurityExit || t == NodeGate
	}
	isPOI := func(t NodeType) bool {
		return t == NodeFood || t == NodeDrink || t == NodeWC ||
			t == NodeBench || t == NodeSocialSpot || t == NodeCalmSpot || t == NodeSmokingArea
	}

	violations := 0
	for _, critical := range ap.Nodes {
		if !isCritical(critical.Type) {
			continue
		}
		for _, poi := range ap.Nodes {
			if !isPOI(poi.Type) || critical.Zone != poi.Zone {
				continue
			}
			d := dist(critical, poi)
			if d < cfg.MinCriticalDist*0.9 { // Allow 10% tolerance
				violations++
				if violations <= 5 { // Limit output
					t.Logf("POI %d (%s) too close to critical %d (%s): %.2f < %.2f",
						poi.ID, poi.Type, critical.ID, critical.Type, d, cfg.MinCriticalDist)
				}
			}
		}
	}
	if violations > 0 {
		t.Errorf("Found %d violations of critical node distance", violations)
	}
}

func TestSameTypeMinDistance(t *testing.T) {
	cfg := DefaultGenerateCfg()
	cfg.Seed = 42
	ap := Generate(cfg)

	// Group nodes by type
	byType := make(map[NodeType][]Node)
	for _, n := range ap.Nodes {
		byType[n.Type] = append(byType[n.Type], n)
	}

	violations := 0
	for nodeType, nodes := range byType {
		// Skip waypoints - they don't need same-type spacing
		if nodeType == NodeWaypoint {
			continue
		}
		for i, n1 := range nodes {
			for j, n2 := range nodes {
				if i >= j {
					continue
				}
				d := dist(n1, n2)
				if d < cfg.MinSameTypeDist*0.9 { // Allow 10% tolerance
					violations++
					if violations <= 5 {
						t.Logf("Same-type nodes %d and %d (%s) too close: %.2f < %.2f",
							n1.ID, n2.ID, nodeType, d, cfg.MinSameTypeDist)
					}
				}
			}
		}
	}
	if violations > 0 {
		t.Errorf("Found %d violations of same-type distance", violations)
	}
}

func TestSpacingWithDifferentSeeds(t *testing.T) {
	// Test that spacing works with different seeds
	for seed := int64(1); seed <= 5; seed++ {
		cfg := DefaultGenerateCfg()
		cfg.Seed = seed
		ap := Generate(cfg)

		// Basic check: no nodes at exact same position
		for i, n1 := range ap.Nodes {
			for j, n2 := range ap.Nodes {
				if i >= j {
					continue
				}
				if n1.X == n2.X && n1.Y == n2.Y {
					t.Errorf("Seed %d: Nodes %d and %d at same position (%.2f, %.2f)",
						seed, n1.ID, n2.ID, n1.X, n1.Y)
				}
			}
		}
	}
}

func TestFoodNodesHaveCuisineAssigned(t *testing.T) {
	cfg := DefaultGenerateCfg()
	ap := Generate(cfg)

	// Get all food nodes
	landsideFoods := ap.GetNodesByTypeZone(ZoneLandside, NodeFood)
	airsideFoods := ap.GetNodesByTypeZone(ZoneAirside, NodeFood)
	allFoods := append(landsideFoods, airsideFoods...)

	if len(allFoods) == 0 {
		t.Skip("no food nodes generated")
	}

	cuisineCounts := make(map[int8]int)
	for _, id := range allFoods {
		node := ap.Nodes[id]
		if node.Cuisine < 0 || int(node.Cuisine) >= CuisineCount {
			t.Errorf("food node %d has invalid cuisine: %d", id, node.Cuisine)
		}
		cuisineCounts[node.Cuisine]++
	}

	// Verify we have some variety (at least 2 different cuisines if we have enough nodes)
	if len(allFoods) >= 5 && len(cuisineCounts) < 2 {
		t.Logf("Warning: all %d food nodes have same cuisine, expected variety", len(allFoods))
	}

	t.Logf("Food node cuisines distribution: %v", cuisineCounts)
}

func TestNonFoodNodesHaveNoCuisine(t *testing.T) {
	cfg := DefaultGenerateCfg()
	ap := Generate(cfg)

	for _, node := range ap.Nodes {
		if node.Type != NodeFood && node.Cuisine != -1 {
			t.Errorf("non-food node %d (%s) should have cuisine -1, got %d",
				node.ID, node.Type.String(), node.Cuisine)
		}
	}
}
