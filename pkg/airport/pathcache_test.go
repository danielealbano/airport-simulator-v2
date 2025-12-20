package airport

import (
	"math"
	"testing"
)

func TestNewPathCache(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	cache := NewPathCache(grid)

	if cache == nil {
		t.Fatal("NewPathCache should not return nil")
	}
	if cache.Size() != 0 {
		t.Errorf("new cache should be empty, got size %d", cache.Size())
	}
}

func TestPathCacheGetSet(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	cache := NewPathCache(grid)

	// Get from empty cache
	path := cache.Get(0, 50)
	if path != nil {
		t.Error("Get from empty cache should return nil")
	}

	// Set and get
	testPath := []int{0, 1, 11, 21, 31, 41, 51}
	cache.Set(0, 51, testPath)

	path = cache.Get(0, 51)
	if path == nil {
		t.Fatal("Get after Set should not return nil")
	}
	if len(path) != len(testPath) {
		t.Errorf("expected path length %d, got %d", len(testPath), len(path))
	}
}

func TestPathCacheGetOrCompute(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	cache := NewPathCache(grid)

	start := grid.CellToID(0, 0)
	goal := grid.CellToID(5, 5)

	// First call should compute
	path1 := cache.GetOrCompute(start, goal)
	if path1 == nil {
		t.Fatal("GetOrCompute should return a path")
	}

	// Second call should return cached
	path2 := cache.GetOrCompute(start, goal)
	if path2 == nil {
		t.Fatal("GetOrCompute should return cached path")
	}
	if len(path1) != len(path2) {
		t.Errorf("cached path should have same length: %d vs %d", len(path1), len(path2))
	}

	// Cache should have 1 entry
	if cache.Size() != 1 {
		t.Errorf("cache should have 1 entry, got %d", cache.Size())
	}
}

func TestPathCacheDistance(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	cache := NewPathCache(grid)

	// Same cell
	d := cache.Distance(grid.CellToID(5, 5), grid.CellToID(5, 5))
	if d != 0 {
		t.Errorf("distance to same cell should be 0, got %f", d)
	}

	// Adjacent cardinal
	d = cache.Distance(grid.CellToID(5, 5), grid.CellToID(6, 5))
	if d != 1.0 {
		t.Errorf("cardinal distance should be 1.0, got %f", d)
	}

	// Adjacent diagonal
	d = cache.Distance(grid.CellToID(5, 5), grid.CellToID(6, 6))
	expected := float32(1.41421356)
	if math.Abs(float64(d-expected)) > 0.01 {
		t.Errorf("diagonal distance should be ~%f, got %f", expected, d)
	}
}

func TestPathCacheDistanceNoPath(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)

	// Block entire column
	for y := 0; y < 10; y++ {
		grid.Cells[y][5].Walkable = false
	}

	cache := NewPathCache(grid)

	d := cache.Distance(grid.CellToID(0, 5), grid.CellToID(9, 5))
	if !math.IsInf(float64(d), 1) {
		t.Errorf("distance with no path should be +Inf, got %f", d)
	}
}

func TestPathCacheClear(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	cache := NewPathCache(grid)

	// Add some paths
	cache.GetOrCompute(0, 50)
	cache.GetOrCompute(10, 60)

	if cache.Size() < 1 {
		t.Fatal("cache should have entries before clear")
	}

	cache.Clear()

	if cache.Size() != 0 {
		t.Errorf("cache should be empty after clear, got size %d", cache.Size())
	}
}

func TestPrecomputeFromPOIs(t *testing.T) {
	// Create a small grid with a few POIs
	grid := NewGrid(20, 10, 1.0)
	grid.SetZoneBoundaries(5, 15)

	// Mark a few cells as POIs
	grid.Cells[5][8].POIType = NodeFood
	grid.Cells[5][12].POIType = NodeDrink
	grid.Cells[5][18].POIType = NodeGate

	cache := NewPathCache(grid)
	cache.PrecomputeFromPOIs(2) // Use 2 workers

	// Should have precomputed paths
	if cache.Size() == 0 {
		t.Error("PrecomputeFromPOIs should have computed some paths")
	}

	// Check that a POI->POI path is cached
	poi1 := grid.CellToID(8, 5)
	poi2 := grid.CellToID(12, 5)
	path := cache.Get(poi1, poi2)
	if path == nil {
		t.Error("path from POI to POI should be precomputed")
	}
}

