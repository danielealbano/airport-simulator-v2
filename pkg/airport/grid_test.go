package airport

import (
	"math/rand"
	"testing"
)

func TestNewGrid(t *testing.T) {
	grid := NewGrid(100, 30, 1.0)

	if grid.Width != 100 {
		t.Errorf("expected width 100, got %d", grid.Width)
	}
	if grid.Height != 30 {
		t.Errorf("expected height 30, got %d", grid.Height)
	}
	if grid.CellSize != 1.0 {
		t.Errorf("expected cell size 1.0, got %f", grid.CellSize)
	}
	if len(grid.Cells) != 30 {
		t.Errorf("expected 30 rows, got %d", len(grid.Cells))
	}
	if len(grid.Cells[0]) != 100 {
		t.Errorf("expected 100 columns, got %d", len(grid.Cells[0]))
	}
}

func TestCellToID(t *testing.T) {
	grid := NewGrid(10, 5, 1.0)

	tests := []struct {
		x, y int
		id   int
	}{
		{0, 0, 0},
		{1, 0, 1},
		{9, 0, 9},
		{0, 1, 10},
		{5, 2, 25},
		{9, 4, 49},
	}

	for _, tc := range tests {
		got := grid.CellToID(tc.x, tc.y)
		if got != tc.id {
			t.Errorf("CellToID(%d, %d) = %d, want %d", tc.x, tc.y, got, tc.id)
		}
	}
}

func TestIDToCell(t *testing.T) {
	grid := NewGrid(10, 5, 1.0)

	tests := []struct {
		id   int
		x, y int
	}{
		{0, 0, 0},
		{1, 1, 0},
		{9, 9, 0},
		{10, 0, 1},
		{25, 5, 2},
		{49, 9, 4},
	}

	for _, tc := range tests {
		gotX, gotY := grid.IDToCell(tc.id)
		if gotX != tc.x || gotY != tc.y {
			t.Errorf("IDToCell(%d) = (%d, %d), want (%d, %d)", tc.id, gotX, gotY, tc.x, tc.y)
		}
	}
}

func TestCellToWorld(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)

	x, y := grid.CellToWorld(0, 0)
	if x != 0.5 || y != 0.5 {
		t.Errorf("CellToWorld(0, 0) = (%f, %f), want (0.5, 0.5)", x, y)
	}

	x, y = grid.CellToWorld(5, 3)
	if x != 5.5 || y != 3.5 {
		t.Errorf("CellToWorld(5, 3) = (%f, %f), want (5.5, 3.5)", x, y)
	}
}

func TestWorldToCell(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)

	x, y := grid.WorldToCell(0.5, 0.5)
	if x != 0 || y != 0 {
		t.Errorf("WorldToCell(0.5, 0.5) = (%d, %d), want (0, 0)", x, y)
	}

	x, y = grid.WorldToCell(5.9, 3.1)
	if x != 5 || y != 3 {
		t.Errorf("WorldToCell(5.9, 3.1) = (%d, %d), want (5, 3)", x, y)
	}
}

func TestIsValid(t *testing.T) {
	grid := NewGrid(10, 5, 1.0)

	if !grid.IsValid(0, 0) {
		t.Error("(0, 0) should be valid")
	}
	if !grid.IsValid(9, 4) {
		t.Error("(9, 4) should be valid")
	}
	if grid.IsValid(-1, 0) {
		t.Error("(-1, 0) should be invalid")
	}
	if grid.IsValid(10, 0) {
		t.Error("(10, 0) should be invalid")
	}
	if grid.IsValid(0, 5) {
		t.Error("(0, 5) should be invalid")
	}
}

func TestSetZoneBoundaries(t *testing.T) {
	grid := NewGrid(100, 30, 1.0)
	grid.SetZoneBoundaries(15, 50)

	if grid.OutsideMaxX != 15 {
		t.Errorf("expected OutsideMaxX 15, got %d", grid.OutsideMaxX)
	}
	if grid.LandsideMaxX != 50 {
		t.Errorf("expected LandsideMaxX 50, got %d", grid.LandsideMaxX)
	}

	// Check zone assignments
	if grid.GetZone(5, 15) != ZoneOutside {
		t.Error("(5, 15) should be ZoneOutside")
	}
	if grid.GetZone(20, 15) != ZoneLandside {
		t.Error("(20, 15) should be ZoneLandside")
	}
	if grid.GetZone(60, 15) != ZoneAirside {
		t.Error("(60, 15) should be ZoneAirside")
	}
}

func TestNeighbors(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)

	// Center cell should have 8 neighbors
	neighbors := grid.Neighbors(grid.CellToID(5, 5))
	if len(neighbors) != 8 {
		t.Errorf("center cell should have 8 neighbors, got %d", len(neighbors))
	}

	// Corner cell should have 3 neighbors
	neighbors = grid.Neighbors(grid.CellToID(0, 0))
	if len(neighbors) != 3 {
		t.Errorf("corner cell should have 3 neighbors, got %d", len(neighbors))
	}

	// Edge cell should have 5 neighbors
	neighbors = grid.Neighbors(grid.CellToID(5, 0))
	if len(neighbors) != 5 {
		t.Errorf("edge cell should have 5 neighbors, got %d", len(neighbors))
	}
}

func TestHopsDistance(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)

	// Same cell
	d := grid.HopsDistance(grid.CellToID(5, 5), grid.CellToID(5, 5))
	if d != 0 {
		t.Errorf("same cell distance should be 0, got %d", d)
	}

	// Adjacent cells
	d = grid.HopsDistance(grid.CellToID(5, 5), grid.CellToID(6, 5))
	if d != 1 {
		t.Errorf("adjacent cell distance should be 1, got %d", d)
	}

	// Diagonal
	d = grid.HopsDistance(grid.CellToID(0, 0), grid.CellToID(5, 5))
	if d != 10 {
		t.Errorf("(0,0) to (5,5) distance should be 10, got %d", d)
	}
}

func TestAStarSameCell(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	path := grid.AStar(grid.CellToID(5, 5), grid.CellToID(5, 5))

	if len(path) != 1 {
		t.Errorf("path to same cell should have length 1, got %d", len(path))
	}
}

func TestAStarAdjacentCells(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	start := grid.CellToID(5, 5)
	goal := grid.CellToID(6, 5)

	path := grid.AStar(start, goal)

	if len(path) != 2 {
		t.Errorf("path to adjacent cell should have length 2, got %d", len(path))
	}
	if path[0] != start || path[1] != goal {
		t.Errorf("path should be [%d, %d], got %v", start, goal, path)
	}
}

func TestAStarLongerPath(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)
	start := grid.CellToID(0, 0)
	goal := grid.CellToID(9, 9)

	path := grid.AStar(start, goal)

	if path == nil {
		t.Fatal("path should not be nil")
	}
	if path[0] != start {
		t.Errorf("path should start at %d, got %d", start, path[0])
	}
	if path[len(path)-1] != goal {
		t.Errorf("path should end at %d, got %d", goal, path[len(path)-1])
	}
}

func TestAStarNoPath(t *testing.T) {
	grid := NewGrid(10, 10, 1.0)

	// Block a column to prevent path
	for y := 0; y < 10; y++ {
		grid.Cells[y][5].Walkable = false
	}

	start := grid.CellToID(0, 5)
	goal := grid.CellToID(9, 5)

	path := grid.AStar(start, goal)

	if path != nil {
		t.Errorf("path should be nil when blocked, got %v", path)
	}
}

func TestPlaceRadiators(t *testing.T) {
	grid := NewGrid(100, 30, 1.0)
	grid.SetZoneBoundaries(15, 50)

	cfg := DefaultThermalConfig()
	rng := rand.New(rand.NewSource(42))

	grid.PlaceRadiators(cfg, rng)

	if len(grid.Radiators) == 0 {
		t.Error("should have placed some radiators")
	}

	// Check all radiators are in indoor zones
	for _, rad := range grid.Radiators {
		if rad.CellX < grid.OutsideMaxX {
			t.Errorf("radiator at (%d, %d) should not be in outside zone", rad.CellX, rad.CellY)
		}
	}
}

func TestCalculateTemperatures(t *testing.T) {
	grid := NewGrid(100, 30, 1.0)
	grid.SetZoneBoundaries(15, 50)
	grid.BaseTemp = 15.0

	// Add a radiator manually
	grid.Radiators = []Radiator{
		{CellX: 50, CellY: 15, Power: 10.0, Radius: 10.0},
	}

	grid.CalculateTemperatures()

	// Outside zone should have base temp
	outsideTemp := grid.GetTemperature(5, 15)
	if outsideTemp != grid.BaseTemp {
		t.Errorf("outside zone temp should be %f, got %f", grid.BaseTemp, outsideTemp)
	}

	// Near radiator should be warmer
	nearRadTemp := grid.GetTemperature(50, 15)
	if nearRadTemp <= grid.BaseTemp {
		t.Errorf("near radiator temp should be > %f, got %f", grid.BaseTemp, nearRadTemp)
	}

	// Far from radiator should be cooler
	farTemp := grid.GetTemperature(80, 15)
	if farTemp >= nearRadTemp {
		t.Errorf("far from radiator temp should be < %f, got %f", nearRadTemp, farTemp)
	}
}

