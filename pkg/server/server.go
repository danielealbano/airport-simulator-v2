package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Server provides HTTP and WebSocket endpoints for simulation visualization.
type Server struct {
	hub      *Hub
	airport  *AirportDTO
	settings SettingsDTO
	mu       sync.RWMutex
	port     int
	upgrader websocket.Upgrader
}

// NewServer creates a new server instance.
func NewServer(port int) *Server {
	return &Server{
		hub:  NewHub(),
		port: port,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
	}
}

// SetAirport sets the airport data for the REST endpoint.
func (s *Server) SetAirport(airport *AirportDTO) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.airport = airport
}

// SetSettings sets the simulation settings.
func (s *Server) SetSettings(settings SettingsDTO) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings = settings
}

// GetSettings returns the current simulation settings.
func (s *Server) GetSettings() SettingsDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

// GetHub returns the WebSocket hub.
func (s *Server) GetHub() *Hub {
	return s.hub
}

// Start starts the HTTP server in a background goroutine.
func (s *Server) Start() {
	go s.hub.Run()

	mux := http.NewServeMux()

	// WebSocket endpoint
	mux.HandleFunc("/ws", s.handleWebSocket)

	// REST endpoints
	mux.HandleFunc("/api/airport", s.handleAirport)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/health", s.handleHealth)

	// Serve static files from web/dist
	fs := http.FileServer(http.Dir("web/dist"))
	mux.Handle("/", fs)

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("Starting visualization server on http://localhost%s", addr)

	go func() {
		if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()
}

// handleWebSocket upgrades HTTP to WebSocket.
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &Client{
		hub:  s.hub,
		conn: conn,
		send: make(chan []byte, 256),
	}

	s.hub.register <- client

	go client.writePump()
	go client.readPump()
}

// handleAirport returns the airport map data.
func (s *Server) handleAirport(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	airport := s.airport
	s.mu.RUnlock()

	if airport == nil {
		http.Error(w, "Airport not initialized", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(airport)
}

// handleSettings returns the simulation settings.
func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	settings := s.settings
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settings)
}

// handleHealth returns server health status.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"clients": s.hub.ClientCount(),
	})
}

// corsMiddleware adds CORS headers for development.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

