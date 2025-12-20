package airport

import (
	"log"
	"math"
	"runtime"
	"sync"
	"time"
)

// PathCache caches precomputed paths between all pairs of cells in the grid.
type PathCache struct {
	mu    sync.RWMutex
	paths map[int]map[int][]int // paths[from][to] = []waypointIDs
	grid  *Grid
}

// NewPathCache creates a new empty path cache.
func NewPathCache(grid *Grid) *PathCache {
	return &PathCache{
		paths: make(map[int]map[int][]int),
		grid:  grid,
	}
}

// Get retrieves a cached path from start to goal.
// Returns nil if the path is not cached.
func (pc *PathCache) Get(start, goal int) []int {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	if fromMap, ok := pc.paths[start]; ok {
		if path, ok := fromMap[goal]; ok {
			return path
		}
	}
	return nil
}

// Set stores a path in the cache.
func (pc *PathCache) Set(start, goal int, path []int) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	if pc.paths[start] == nil {
		pc.paths[start] = make(map[int][]int)
	}
	pc.paths[start][goal] = path
}

// GetOrCompute retrieves a cached path or computes it if not cached.
func (pc *PathCache) GetOrCompute(start, goal int) []int {
	// Try to get from cache first
	if path := pc.Get(start, goal); path != nil {
		return path
	}

	// Compute and cache
	path := pc.grid.AStar(start, goal)
	pc.Set(start, goal, path)
	return path
}

// Distance returns the path distance between two cells.
// Returns +Inf if no path exists.
func (pc *PathCache) Distance(start, goal int) float32 {
	if start == goal {
		return 0
	}

	path := pc.GetOrCompute(start, goal)
	if path == nil {
		return float32(math.Inf(1))
	}

	// Sum up path segment distances
	var total float32
	for i := 0; i < len(path)-1; i++ {
		x1, y1 := pc.grid.IDToCell(path[i])
		x2, y2 := pc.grid.IDToCell(path[i+1])
		dx := float32(x2 - x1)
		dy := float32(y2 - y1)
		if dx != 0 && dy != 0 {
			// Diagonal
			total += pc.grid.CellSize * 1.41421356
		} else {
			// Cardinal
			total += pc.grid.CellSize
		}
	}
	return total
}

// pathJob represents a path computation job.
type pathJob struct {
	start, goal int
}

// pathResult represents a computed path result.
type pathResult struct {
	start, goal int
	path        []int
}

// PrecomputeAllPaths precomputes paths between all walkable cell pairs using parallel workers.
// This can be slow for large grids but provides instant path lookups during training.
func (pc *PathCache) PrecomputeAllPaths(numWorkers int) {
	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU()
	}

	// Find all walkable cells
	walkableCells := make([]int, 0, pc.grid.TotalCells())
	for y := 0; y < pc.grid.Height; y++ {
		for x := 0; x < pc.grid.Width; x++ {
			if pc.grid.Cells[y][x].Walkable {
				walkableCells = append(walkableCells, pc.grid.CellToID(x, y))
			}
		}
	}

	totalPairs := len(walkableCells) * len(walkableCells)
	log.Printf("PathCache: Precomputing paths for %d walkable cells (%d pairs) using %d workers...",
		len(walkableCells), totalPairs, numWorkers)

	startTime := time.Now()

	// Create job and result channels
	jobs := make(chan pathJob, 1000)
	results := make(chan pathResult, 1000)

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				var path []int
				if job.start == job.goal {
					path = []int{job.start}
				} else {
					path = pc.grid.AStar(job.start, job.goal)
				}
				results <- pathResult{
					start: job.start,
					goal:  job.goal,
					path:  path,
				}
			}
		}()
	}

	// Start result collector
	done := make(chan struct{})
	go func() {
		count := 0
		lastLog := time.Now()
		for res := range results {
			pc.Set(res.start, res.goal, res.path)
			count++
			if time.Since(lastLog) > 5*time.Second {
				log.Printf("PathCache: Computed %d/%d paths (%.1f%%)...",
					count, totalPairs, float64(count)*100/float64(totalPairs))
				lastLog = time.Now()
			}
		}
		close(done)
	}()

	// Feed jobs
	for _, start := range walkableCells {
		for _, goal := range walkableCells {
			jobs <- pathJob{start: start, goal: goal}
		}
	}
	close(jobs)

	// Wait for workers to finish
	wg.Wait()
	close(results)

	// Wait for result collector to finish
	<-done

	elapsed := time.Since(startTime)
	log.Printf("PathCache: Precomputed %d paths in %v (%.0f paths/sec)",
		totalPairs, elapsed, float64(totalPairs)/elapsed.Seconds())
}

// PrecomputeFromPOIs precomputes paths only from/to POI cells (not all waypoints).
// This is much faster than PrecomputeAllPaths but may have cache misses for rare paths.
func (pc *PathCache) PrecomputeFromPOIs(numWorkers int) {
	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU()
	}

	// Find POI cells and all walkable cells
	poiCells := make([]int, 0, 100)
	walkableCells := make([]int, 0, pc.grid.TotalCells())
	for y := 0; y < pc.grid.Height; y++ {
		for x := 0; x < pc.grid.Width; x++ {
			if !pc.grid.Cells[y][x].Walkable {
				continue
			}
			id := pc.grid.CellToID(x, y)
			walkableCells = append(walkableCells, id)
			if pc.grid.Cells[y][x].POIType != NodeWaypoint {
				poiCells = append(poiCells, id)
			}
		}
	}

	// Compute paths from every walkable cell to every POI
	// and from every POI to every POI
	totalPairs := len(walkableCells)*len(poiCells) + len(poiCells)*len(poiCells)
	log.Printf("PathCache: Precomputing POI paths (%d POIs, %d walkable cells, %d pairs) using %d workers...",
		len(poiCells), len(walkableCells), totalPairs, numWorkers)

	startTime := time.Now()

	// Create job and result channels
	jobs := make(chan pathJob, 1000)
	results := make(chan pathResult, 1000)

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				var path []int
				if job.start == job.goal {
					path = []int{job.start}
				} else {
					path = pc.grid.AStar(job.start, job.goal)
				}
				results <- pathResult{
					start: job.start,
					goal:  job.goal,
					path:  path,
				}
			}
		}()
	}

	// Start result collector
	done := make(chan struct{})
	go func() {
		count := 0
		lastLog := time.Now()
		for res := range results {
			pc.Set(res.start, res.goal, res.path)
			count++
			if time.Since(lastLog) > 5*time.Second {
				log.Printf("PathCache: Computed %d/%d paths (%.1f%%)...",
					count, totalPairs, float64(count)*100/float64(totalPairs))
				lastLog = time.Now()
			}
		}
		close(done)
	}()

	// Feed jobs: walkable → POI
	for _, start := range walkableCells {
		for _, goal := range poiCells {
			jobs <- pathJob{start: start, goal: goal}
		}
	}
	// Feed jobs: POI → POI
	for _, start := range poiCells {
		for _, goal := range poiCells {
			jobs <- pathJob{start: start, goal: goal}
		}
	}
	close(jobs)

	// Wait for workers to finish
	wg.Wait()
	close(results)

	// Wait for result collector to finish
	<-done

	elapsed := time.Since(startTime)
	log.Printf("PathCache: Precomputed %d POI paths in %v (%.0f paths/sec)",
		totalPairs, elapsed, float64(totalPairs)/elapsed.Seconds())
}

// Size returns the number of cached paths.
func (pc *PathCache) Size() int {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	count := 0
	for _, fromMap := range pc.paths {
		count += len(fromMap)
	}
	return count
}

// Clear removes all cached paths.
func (pc *PathCache) Clear() {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	pc.paths = make(map[int]map[int][]int)
}

