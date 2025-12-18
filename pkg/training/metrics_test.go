package training

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveMetadata(t *testing.T) {
	dir := t.TempDir()

	meta := RunMetadata{
		Episode:      100,
		SessionEp:    25,
		StartEpisode: 75,
		Phase:        "full",
		Seed:         42,
	}

	err := SaveMetadata(dir, meta)
	if err != nil {
		t.Fatalf("SaveMetadata failed: %v", err)
	}

	// Verify file was created
	path := filepath.Join(dir, "latest_meta.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("metadata file was not created")
	}

	// Verify content
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read metadata file: %v", err)
	}

	var saved RunMetadata
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("failed to parse metadata: %v", err)
	}

	if saved.Episode != 100 {
		t.Errorf("Episode = %d, want 100", saved.Episode)
	}
	if saved.SessionEp != 25 {
		t.Errorf("SessionEp = %d, want 25", saved.SessionEp)
	}
	if saved.Phase != "full" {
		t.Errorf("Phase = %q, want full", saved.Phase)
	}
	if saved.Seed != 42 {
		t.Errorf("Seed = %d, want 42", saved.Seed)
	}
	if saved.Time == "" {
		t.Error("Time should be set by SaveMetadata")
	}
}

func TestLoadMetadata(t *testing.T) {
	dir := t.TempDir()

	// Create a metadata file manually
	meta := RunMetadata{
		Episode:      50,
		SessionEp:    10,
		StartEpisode: 40,
		Phase:        "checkin",
		Seed:         123,
		Time:         "2024-01-15T10:30:00Z",
	}

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal metadata: %v", err)
	}

	path := filepath.Join(dir, "latest_meta.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("failed to write metadata file: %v", err)
	}

	// Load it
	loaded, err := LoadMetadata(dir)
	if err != nil {
		t.Fatalf("LoadMetadata failed: %v", err)
	}

	if loaded.Episode != 50 {
		t.Errorf("Episode = %d, want 50", loaded.Episode)
	}
	if loaded.SessionEp != 10 {
		t.Errorf("SessionEp = %d, want 10", loaded.SessionEp)
	}
	if loaded.StartEpisode != 40 {
		t.Errorf("StartEpisode = %d, want 40", loaded.StartEpisode)
	}
	if loaded.Phase != "checkin" {
		t.Errorf("Phase = %q, want checkin", loaded.Phase)
	}
	if loaded.Seed != 123 {
		t.Errorf("Seed = %d, want 123", loaded.Seed)
	}
	if loaded.Time != "2024-01-15T10:30:00Z" {
		t.Errorf("Time = %q, want 2024-01-15T10:30:00Z", loaded.Time)
	}
}

func TestLoadMetadataNotFound(t *testing.T) {
	dir := t.TempDir()

	_, err := LoadMetadata(dir)
	if err == nil {
		t.Error("LoadMetadata should fail when file doesn't exist")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()

	original := RunMetadata{
		Episode:      200,
		SessionEp:    50,
		StartEpisode: 150,
		Phase:        "security",
		Seed:         999,
	}

	// Save
	if err := SaveMetadata(dir, original); err != nil {
		t.Fatalf("SaveMetadata failed: %v", err)
	}

	// Load
	loaded, err := LoadMetadata(dir)
	if err != nil {
		t.Fatalf("LoadMetadata failed: %v", err)
	}

	// Verify all fields (except Time which is set by SaveMetadata)
	if loaded.Episode != original.Episode {
		t.Errorf("Episode = %d, want %d", loaded.Episode, original.Episode)
	}
	if loaded.SessionEp != original.SessionEp {
		t.Errorf("SessionEp = %d, want %d", loaded.SessionEp, original.SessionEp)
	}
	if loaded.StartEpisode != original.StartEpisode {
		t.Errorf("StartEpisode = %d, want %d", loaded.StartEpisode, original.StartEpisode)
	}
	if loaded.Phase != original.Phase {
		t.Errorf("Phase = %q, want %q", loaded.Phase, original.Phase)
	}
	if loaded.Seed != original.Seed {
		t.Errorf("Seed = %d, want %d", loaded.Seed, original.Seed)
	}

	// Time should be set
	if loaded.Time == "" {
		t.Error("Time should be set after save")
	}
}

func TestEpisodeMetricsJSON(t *testing.T) {
	metrics := EpisodeMetrics{
		Episode:       100,
		SessionEp:     25,
		StartEpisode:  75,
		Phase:         "full",
		Return:        150.5,
		Decisions:     1000,
		ReplaySize:    5000,
		Epsilon:       0.1,
		TrainSteps:    500,
		AvgLoss:       0.025,
		AgentsBoarded: 60,
		AgentsMissed:  4,
	}

	// Verify JSON serialization
	data, err := json.Marshal(metrics)
	if err != nil {
		t.Fatalf("failed to marshal metrics: %v", err)
	}

	var loaded EpisodeMetrics
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("failed to unmarshal metrics: %v", err)
	}

	if loaded.Episode != 100 {
		t.Errorf("Episode = %d, want 100", loaded.Episode)
	}
	if loaded.Return != 150.5 {
		t.Errorf("Return = %f, want 150.5", loaded.Return)
	}
	if loaded.AgentsBoarded != 60 {
		t.Errorf("AgentsBoarded = %d, want 60", loaded.AgentsBoarded)
	}
}

