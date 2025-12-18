package server

import (
	"encoding/json"
	"testing"
)

func TestNewHub(t *testing.T) {
	hub := NewHub()

	if hub == nil {
		t.Fatal("NewHub returned nil")
	}
	if hub.clients == nil {
		t.Error("clients map should be initialized")
	}
	if hub.broadcast == nil {
		t.Error("broadcast channel should be initialized")
	}
	if hub.register == nil {
		t.Error("register channel should be initialized")
	}
	if hub.unregister == nil {
		t.Error("unregister channel should be initialized")
	}
}

func TestHubClientCountEmpty(t *testing.T) {
	hub := NewHub()

	count := hub.ClientCount()
	if count != 0 {
		t.Errorf("ClientCount() = %d, want 0", count)
	}
}

func TestSetSpeedChangeCallback(t *testing.T) {
	hub := NewHub()

	called := false
	var receivedSpeed float64

	hub.SetSpeedChangeCallback(func(speed float64) {
		called = true
		receivedSpeed = speed
	})

	// Verify callback is stored
	hub.mu.RLock()
	callback := hub.onSpeedChange
	hub.mu.RUnlock()

	if callback == nil {
		t.Fatal("callback should be set")
	}

	// Call it to verify it works
	callback(2.5)

	if !called {
		t.Error("callback should have been called")
	}
	if receivedSpeed != 2.5 {
		t.Errorf("receivedSpeed = %f, want 2.5", receivedSpeed)
	}
}

func TestSetPauseCallback(t *testing.T) {
	hub := NewHub()

	called := false
	var receivedPause bool

	hub.SetPauseCallback(func(paused bool) {
		called = true
		receivedPause = paused
	})

	// Verify callback is stored
	hub.mu.RLock()
	callback := hub.onPause
	hub.mu.RUnlock()

	if callback == nil {
		t.Fatal("callback should be set")
	}

	// Call it to verify it works
	callback(true)

	if !called {
		t.Error("callback should have been called")
	}
	if !receivedPause {
		t.Error("receivedPause should be true")
	}
}

func TestBroadcastMarshaling(t *testing.T) {
	hub := NewHub()

	// Start the hub
	go hub.Run()

	msg := WSMessage{
		Type: "test",
		Data: map[string]string{"key": "value"},
	}

	// Broadcast shouldn't panic even with no clients
	hub.Broadcast(msg)

	// Verify message can be marshaled
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal message: %v", err)
	}

	var decoded WSMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal message: %v", err)
	}

	if decoded.Type != "test" {
		t.Errorf("Type = %q, want test", decoded.Type)
	}
}

func TestBroadcastStateMessage(t *testing.T) {
	state := StateDTO{
		NowSec:    100.0,
		MaxSimSec: 3600.0,
		Agents:    []AgentDTO{},
		Weather:   WeatherDTO{Temperature: 20},
		Metrics:   MetricsDTO{Episode: 5},
	}

	// BroadcastState wraps in WSMessage
	msg := WSMessage{
		Type: "state",
		Data: state,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal state message: %v", err)
	}

	var decoded WSMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Type != "state" {
		t.Errorf("Type = %q, want state", decoded.Type)
	}
}

func TestBroadcastEpisodeMessage(t *testing.T) {
	summary := EpisodeSummaryDTO{
		Episode: 10,
		Return:  150.5,
		Phase:   "full",
		Stats: EpisodeStatsDTO{
			POIUsage:     map[string]int{"food": 5},
			ActionCounts: map[string]int{"progress": 100},
		},
	}

	msg := WSMessage{
		Type: "episode",
		Data: summary,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal episode message: %v", err)
	}

	var decoded WSMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Type != "episode" {
		t.Errorf("Type = %q, want episode", decoded.Type)
	}
}

func TestBroadcastAirportMessage(t *testing.T) {
	airportDTO := &AirportDTO{
		Nodes: []NodeDTO{{ID: 0, Type: "waypoint", X: 10, Y: 20}},
		Edges: []EdgeDTO{{From: 0, To: 1}},
		Zones: []ZoneDTO{{ID: 0, Name: "landside"}},
	}

	msg := WSMessage{
		Type: "airport",
		Data: airportDTO,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal airport message: %v", err)
	}

	var decoded WSMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Type != "airport" {
		t.Errorf("Type = %q, want airport", decoded.Type)
	}
}

func TestBroadcastSettingsMessage(t *testing.T) {
	settings := SettingsDTO{
		WalkPath:      true,
		ShowWaypoints: false,
	}

	msg := WSMessage{
		Type: "settings",
		Data: settings,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal settings message: %v", err)
	}

	var decoded WSMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Type != "settings" {
		t.Errorf("Type = %q, want settings", decoded.Type)
	}
}

func TestControlMessageParsing(t *testing.T) {
	tests := []struct {
		name     string
		msgType  string
		value    float64
		wantType string
	}{
		{"speed control", "speed", 2.0, "speed"},
		{"pause control", "pause", 1.0, "pause"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := ControlMessage{
				Type:  tt.msgType,
				Value: tt.value,
			}

			data, err := json.Marshal(ctrl)
			if err != nil {
				t.Fatalf("failed to marshal: %v", err)
			}

			var decoded ControlMessage
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("failed to unmarshal: %v", err)
			}

			if decoded.Type != tt.wantType {
				t.Errorf("Type = %q, want %q", decoded.Type, tt.wantType)
			}
			if decoded.Value != tt.value {
				t.Errorf("Value = %f, want %f", decoded.Value, tt.value)
			}
		})
	}
}

