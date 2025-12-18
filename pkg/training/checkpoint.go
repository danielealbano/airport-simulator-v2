// Package training provides training loop utilities including checkpoint management.
package training

import (
	"fmt"
	"path/filepath"
)

// FindLatestCheckpoint scans the output directory for checkpoint files and returns the latest one.
// Returns empty string and 0 if no checkpoint found.
func FindLatestCheckpoint(outDir string) (string, int) {
	pattern := filepath.Join(outDir, "qnet_ep_*.json")
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		return "", 0
	}

	var latestPath string
	var latestEp int

	for _, path := range matches {
		ep := ExtractEpisodeFromPath(path)
		if ep > latestEp {
			latestEp = ep
			latestPath = path
		}
	}

	return latestPath, latestEp
}

// ExtractEpisodeFromPath extracts the episode number from a checkpoint filename.
// Expected format: qnet_ep_000050.json -> 50
func ExtractEpisodeFromPath(path string) int {
	base := filepath.Base(path)
	// Try to parse qnet_ep_NNNNNN.json format
	var ep int
	_, err := fmt.Sscanf(base, "qnet_ep_%d.json", &ep)
	if err != nil {
		return 0
	}
	return ep
}

