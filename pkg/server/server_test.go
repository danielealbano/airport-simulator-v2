package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewServer(t *testing.T) {
	s := NewServer(8080)

	if s == nil {
		t.Fatal("NewServer returned nil")
	}
	if s.port != 8080 {
		t.Errorf("port = %d, want 8080", s.port)
	}
	if s.hub == nil {
		t.Error("hub should be initialized")
	}
}

func TestSetAirport(t *testing.T) {
	s := NewServer(8080)

	airport := &AirportDTO{
		Nodes: []NodeDTO{{ID: 1, Type: "waypoint"}},
		Edges: []EdgeDTO{},
		Zones: []ZoneDTO{},
	}

	s.SetAirport(airport)

	// Access via handler to verify
	req := httptest.NewRequest(http.MethodGet, "/api/airport", nil)
	rec := httptest.NewRecorder()
	s.handleAirport(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestSetSettings(t *testing.T) {
	s := NewServer(8080)

	settings := SettingsDTO{WalkPath: true, ShowWaypoints: false}
	s.SetSettings(settings)

	got := s.GetSettings()
	if got.WalkPath != true {
		t.Error("WalkPath should be true")
	}
	if got.ShowWaypoints != false {
		t.Error("ShowWaypoints should be false")
	}
}

func TestGetSettings(t *testing.T) {
	s := NewServer(8080)

	// Default settings
	got := s.GetSettings()

	// Should return zero value initially
	if got.WalkPath != false || got.ShowWaypoints != false {
		t.Error("default settings should be zero values")
	}
}

func TestGetHub(t *testing.T) {
	s := NewServer(8080)
	hub := s.GetHub()

	if hub == nil {
		t.Fatal("GetHub returned nil")
	}
	if hub != s.hub {
		t.Error("GetHub should return same hub instance")
	}
}

func TestHandleAirportNotSet(t *testing.T) {
	s := NewServer(8080)

	req := httptest.NewRequest(http.MethodGet, "/api/airport", nil)
	rec := httptest.NewRecorder()

	s.handleAirport(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestHandleAirportSet(t *testing.T) {
	s := NewServer(8080)

	airport := &AirportDTO{
		Nodes: []NodeDTO{
			{ID: 0, Type: "waypoint", X: 10, Y: 20},
			{ID: 1, Type: "checkin", X: 30, Y: 40},
		},
		Edges: []EdgeDTO{{From: 0, To: 1, Length: 5}},
		Zones: []ZoneDTO{{ID: 0, Name: "landside"}},
	}
	s.SetAirport(airport)

	req := httptest.NewRequest(http.MethodGet, "/api/airport", nil)
	rec := httptest.NewRecorder()

	s.handleAirport(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var result AirportDTO
	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(result.Nodes) != 2 {
		t.Errorf("nodes = %d, want 2", len(result.Nodes))
	}
	if result.Nodes[0].Type != "waypoint" {
		t.Errorf("node[0].Type = %q, want waypoint", result.Nodes[0].Type)
	}
}

func TestHandleSettings(t *testing.T) {
	s := NewServer(8080)
	s.SetSettings(SettingsDTO{WalkPath: true, ShowWaypoints: true})

	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()

	s.handleSettings(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var result SettingsDTO
	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !result.WalkPath {
		t.Error("WalkPath should be true")
	}
	if !result.ShowWaypoints {
		t.Error("ShowWaypoints should be true")
	}
}

func TestHandleHealth(t *testing.T) {
	s := NewServer(8080)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()

	s.handleHealth(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	status, ok := result["status"].(string)
	if !ok || status != "ok" {
		t.Errorf("status = %v, want ok", result["status"])
	}

	clients, ok := result["clients"].(float64) // JSON numbers decode as float64
	if !ok {
		t.Error("clients field missing or wrong type")
	}
	if clients != 0 {
		t.Errorf("clients = %v, want 0", clients)
	}
}

func TestCorsMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := corsMiddleware(handler)

	t.Run("GET request has CORS headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rec := httptest.NewRecorder()

		wrapped.ServeHTTP(rec, req)

		if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Error("Access-Control-Allow-Origin should be *")
		}
		if rec.Header().Get("Access-Control-Allow-Methods") != "GET, POST, OPTIONS" {
			t.Error("Access-Control-Allow-Methods should include GET, POST, OPTIONS")
		}
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("OPTIONS request returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/test", nil)
		rec := httptest.NewRecorder()

		wrapped.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Error("OPTIONS should have CORS headers")
		}
	})
}

