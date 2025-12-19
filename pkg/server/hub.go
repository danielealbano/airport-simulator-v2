package server

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// Client represents a connected WebSocket client.
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

// Hub manages WebSocket connections and broadcasts.
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex

	// Control callbacks
	onSpeedChange func(float64)
	onPause       func(bool)
}

// NewHub creates a new Hub.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// SetSpeedChangeCallback sets the callback for speed change commands.
func (h *Hub) SetSpeedChangeCallback(fn func(float64)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onSpeedChange = fn
}

// SetPauseCallback sets the callback for pause commands.
func (h *Hub) SetPauseCallback(fn func(bool)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onPause = fn
}

// Run starts the hub's main loop.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("Client connected. Total clients: %d", len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("Client disconnected. Total clients: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Broadcast sends a message to all connected clients.
func (h *Hub) Broadcast(msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling broadcast message: %v", err)
		return
	}

	select {
	case h.broadcast <- data:
	default:
		// Channel full, drop message
		log.Println("Broadcast channel full, dropping message")
	}
}

// BroadcastState sends the current state to all clients.
func (h *Hub) BroadcastState(state StateDTO) {
	h.Broadcast(WSMessage{
		Type: "state",
		Data: state,
	})
}

// BroadcastPositions sends a lightweight position update to all clients.
func (h *Hub) BroadcastPositions(update PositionUpdateDTO) {
	h.Broadcast(WSMessage{
		Type: "positions",
		Data: update,
	})
}

// BroadcastEpisode sends episode completion event with stats and final agent states.
func (h *Hub) BroadcastEpisode(summary EpisodeSummaryDTO) {
	h.Broadcast(WSMessage{
		Type: "episode",
		Data: summary,
	})
}

// BroadcastAirport sends the airport data to all clients.
// Called at the start of each episode when a new airport is generated.
func (h *Hub) BroadcastAirport(airport *AirportDTO) {
	h.Broadcast(WSMessage{
		Type: "airport",
		Data: airport,
	})
}

// BroadcastSettings sends the simulation settings to all clients.
func (h *Hub) BroadcastSettings(settings SettingsDTO) {
	h.Broadcast(WSMessage{
		Type: "settings",
		Data: settings,
	})
}

// ClientCount returns the number of connected clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// readPump pumps messages from the WebSocket connection to the hub.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Parse control message
		var ctrl ControlMessage
		if err := json.Unmarshal(message, &ctrl); err != nil {
			log.Printf("Error parsing control message: %v", err)
			continue
		}

		c.hub.mu.RLock()
		switch ctrl.Type {
		case "speed":
			if c.hub.onSpeedChange != nil {
				c.hub.onSpeedChange(ctrl.Value)
			}
		case "pause":
			if c.hub.onPause != nil {
				c.hub.onPause(ctrl.Value != 0)
			}
		}
		c.hub.mu.RUnlock()
	}
}

// writePump pumps messages from the hub to the WebSocket connection.
func (c *Client) writePump() {
	defer func() {
		c.conn.Close()
	}()

	for message := range c.send {
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			return
		}
	}
}

