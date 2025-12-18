package training

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// EpisodeMetrics tracks metrics for a single episode.
type EpisodeMetrics struct {
	Episode       int     `json:"episode"`
	SessionEp     int     `json:"session_ep"`
	StartEpisode  int     `json:"start_episode"`
	Phase         string  `json:"phase"`
	Return        float32 `json:"return"`
	Decisions     int     `json:"decisions"`
	ReplaySize    int     `json:"replay_size"`
	Epsilon       float32 `json:"epsilon"`
	TrainSteps    int     `json:"train_steps"`
	AvgLoss       float32 `json:"avg_loss"`
	AgentsBoarded int     `json:"agents_boarded"`
	AgentsMissed  int     `json:"agents_missed"`
}

// RunMetadata stores metadata about a training run for checkpoint resume.
type RunMetadata struct {
	Episode      int    `json:"episode"`
	SessionEp    int    `json:"session_ep"`
	StartEpisode int    `json:"start_episode"`
	Phase        string `json:"phase"`
	Seed         int64  `json:"seed"`
	Time         string `json:"time"`
}

// SaveMetadata saves run metadata to the output directory.
func SaveMetadata(outDir string, meta RunMetadata) error {
	meta.Time = time.Now().Format(time.RFC3339)
	b, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, "latest_meta.json"), b, 0o644)
}

// LoadMetadata loads run metadata from the output directory.
func LoadMetadata(outDir string) (*RunMetadata, error) {
	path := filepath.Join(outDir, "latest_meta.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var meta RunMetadata
	if err := json.Unmarshal(b, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

