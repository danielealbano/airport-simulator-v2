package training

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractEpisodeFromPath(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected int
	}{
		{"standard format", "/path/to/qnet_ep_000050.json", 50},
		{"larger episode", "/path/to/qnet_ep_001234.json", 1234},
		{"episode 1", "/path/to/qnet_ep_000001.json", 1},
		{"invalid format", "/path/to/model.json", 0},
		{"partial match", "/path/to/qnet_ep_.json", 0},
		{"no extension", "/path/to/qnet_ep_000100", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractEpisodeFromPath(tt.path)
			if result != tt.expected {
				t.Errorf("ExtractEpisodeFromPath(%q) = %d, want %d", tt.path, result, tt.expected)
			}
		})
	}
}

func TestFindLatestCheckpoint(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "checkpoint_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	t.Run("empty directory", func(t *testing.T) {
		path, ep := FindLatestCheckpoint(tmpDir)
		if path != "" || ep != 0 {
			t.Errorf("Expected empty result for empty dir, got path=%q ep=%d", path, ep)
		}
	})

	t.Run("single checkpoint", func(t *testing.T) {
		f := filepath.Join(tmpDir, "qnet_ep_000025.json")
		if err := os.WriteFile(f, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(f)

		path, ep := FindLatestCheckpoint(tmpDir)
		if ep != 25 {
			t.Errorf("Expected ep=25, got %d", ep)
		}
		if path != f {
			t.Errorf("Expected path=%q, got %q", f, path)
		}
	})

	t.Run("multiple checkpoints", func(t *testing.T) {
		files := []string{
			filepath.Join(tmpDir, "qnet_ep_000025.json"),
			filepath.Join(tmpDir, "qnet_ep_000050.json"),
			filepath.Join(tmpDir, "qnet_ep_000100.json"),
		}
		for _, f := range files {
			if err := os.WriteFile(f, []byte("{}"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		defer func() {
			for _, f := range files {
				os.Remove(f)
			}
		}()

		path, ep := FindLatestCheckpoint(tmpDir)
		if ep != 100 {
			t.Errorf("Expected latest ep=100, got %d", ep)
		}
		if path != files[2] {
			t.Errorf("Expected path=%q, got %q", files[2], path)
		}
	})
}

