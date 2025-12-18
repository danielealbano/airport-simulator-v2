package logging

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewLogger(t *testing.T) {
	tmpDir := t.TempDir()
	l, err := NewLogger(tmpDir, false)
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	defer l.Close()

	// Check metrics file exists
	if _, err := os.Stat(filepath.Join(tmpDir, "metrics.jsonl")); os.IsNotExist(err) {
		t.Error("metrics file should exist")
	}
}

func TestLogMetrics(t *testing.T) {
	tmpDir := t.TempDir()
	l, err := NewLogger(tmpDir, false)
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	defer l.Close()

	m := EpisodeMetrics{
		Episode:   1,
		Phase:     "full",
		Return:    10.5,
		Decisions: 100,
	}

	if err := l.LogMetrics(m); err != nil {
		t.Fatalf("failed to log metrics: %v", err)
	}

	// Read back
	l.Close()
	data, _ := os.ReadFile(filepath.Join(tmpDir, "metrics.jsonl"))
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Errorf("expected 1 line, got %d", len(lines))
	}

	var parsed EpisodeMetrics
	if err := json.Unmarshal([]byte(lines[0]), &parsed); err != nil {
		t.Fatalf("failed to parse metrics: %v", err)
	}
	if parsed.Episode != 1 {
		t.Error("episode mismatch")
	}
}

func TestTraceFile(t *testing.T) {
	tmpDir := t.TempDir()
	l, err := NewLogger(tmpDir, true)
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	defer l.Close()

	// Start episode trace
	if err := l.StartEpisodeTrace(1); err != nil {
		t.Fatalf("failed to start trace: %v", err)
	}

	// Log events
	for i := 0; i < 5; i++ {
		e := TraceEvent{
			Time:    float32(i) * 10,
			AgentID: 0,
			Action:  "progress",
			Stage:   "to_checkin",
			PosNode: i,
		}
		if err := l.LogTrace(e); err != nil {
			t.Fatalf("failed to log trace: %v", err)
		}
	}

	// End trace
	if err := l.EndEpisodeTrace(); err != nil {
		t.Fatalf("failed to end trace: %v", err)
	}

	// Verify file
	data, _ := os.ReadFile(filepath.Join(tmpDir, "trace_ep_000001.jsonl"))
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 5 {
		t.Errorf("expected 5 trace events, got %d", len(lines))
	}
}

func TestTraceDisabled(t *testing.T) {
	tmpDir := t.TempDir()
	l, err := NewLogger(tmpDir, false)
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	defer l.Close()

	// Should not error even when tracing disabled
	e := TraceEvent{AgentID: 0, Action: "wait"}
	if err := l.LogTrace(e); err != nil {
		t.Errorf("should not error: %v", err)
	}
}

func TestSummary(t *testing.T) {
	tmpDir := t.TempDir()
	l, err := NewLogger(tmpDir, false)
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	defer l.Close()

	summary := map[string]any{
		"total_episodes": 100,
		"final_return":   50.5,
	}

	if err := l.Summary(summary); err != nil {
		t.Fatalf("failed to write summary: %v", err)
	}

	// Verify
	data, _ := os.ReadFile(filepath.Join(tmpDir, "summary.json"))
	if !strings.Contains(string(data), "total_episodes") {
		t.Error("summary should contain data")
	}
}

