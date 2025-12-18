// Package logging provides structured logging and tracefiles for training.
package logging

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// EpisodeMetrics holds metrics for a training episode.
type EpisodeMetrics struct {
	Episode       int       `json:"episode"`
	Phase         string    `json:"phase"`
	Return        float32   `json:"return"`
	Decisions     int       `json:"decisions"`
	ReplaySize    int       `json:"replay_size"`
	Epsilon       float32   `json:"epsilon"`
	AvgLoss       float32   `json:"avg_loss"`
	AgentsBoarded int       `json:"agents_boarded"`
	AgentsMissed  int       `json:"agents_missed"`
	AvgNeeds      []float32 `json:"avg_needs"`
	Timestamp     string    `json:"timestamp"`
}

// TraceEvent represents a single event in the tracefile.
type TraceEvent struct {
	Time     float32 `json:"time"`
	AgentID  int     `json:"agent_id"`
	Action   string  `json:"action"`
	Stage    string  `json:"stage"`
	Reward   float32 `json:"reward"`
	PosNode  int     `json:"pos_node"`
	Zone     int     `json:"zone"`
	Needs    []float32 `json:"needs,omitempty"`
}

// Logger handles structured logging and tracefiles.
type Logger struct {
	outDir       string
	metricsFile  *os.File
	traceFile    *os.File
	traceEnabled bool
}

// NewLogger creates a new logger.
func NewLogger(outDir string, enableTrace bool) (*Logger, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	metricsPath := filepath.Join(outDir, "metrics.jsonl")
	mf, err := os.OpenFile(metricsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	l := &Logger{
		outDir:       outDir,
		metricsFile:  mf,
		traceEnabled: enableTrace,
	}

	return l, nil
}

// StartEpisodeTrace starts tracing for a new episode.
func (l *Logger) StartEpisodeTrace(episode int) error {
	if !l.traceEnabled {
		return nil
	}

	tracePath := filepath.Join(l.outDir, fmt.Sprintf("trace_ep_%06d.jsonl", episode))
	tf, err := os.Create(tracePath)
	if err != nil {
		return err
	}
	l.traceFile = tf
	return nil
}

// EndEpisodeTrace closes the current episode trace.
func (l *Logger) EndEpisodeTrace() error {
	if l.traceFile != nil {
		err := l.traceFile.Close()
		l.traceFile = nil
		return err
	}
	return nil
}

// LogMetrics logs episode metrics.
func (l *Logger) LogMetrics(m EpisodeMetrics) error {
	m.Timestamp = time.Now().Format(time.RFC3339)
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(l.metricsFile, "%s\n", b)
	return err
}

// LogTrace logs a trace event.
func (l *Logger) LogTrace(e TraceEvent) error {
	if l.traceFile == nil {
		return nil
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(l.traceFile, "%s\n", b)
	return err
}

// Close closes all open files.
func (l *Logger) Close() error {
	var errs []error
	if l.metricsFile != nil {
		if err := l.metricsFile.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if l.traceFile != nil {
		if err := l.traceFile.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// Summary writes a summary JSON file.
func (l *Logger) Summary(data map[string]any) error {
	path := filepath.Join(l.outDir, "summary.json")
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

