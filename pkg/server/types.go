// Package server provides HTTP/WebSocket server for real-time simulation visualization.
package server

// NodeDTO represents a node in the airport graph for JSON serialization.
type NodeDTO struct {
	ID             int     `json:"id"`
	Zone           int     `json:"zone"`
	Type           string  `json:"type"`
	X              float32 `json:"x"`
	Y              float32 `json:"y"`
	BaseServiceSec float32 `json:"baseServiceSec"`
	Capacity       int     `json:"capacity"`
}

// EdgeDTO represents an edge in the airport graph.
type EdgeDTO struct {
	From   int     `json:"from"`
	To     int     `json:"to"`
	Length float32 `json:"length"`
	OneWay bool    `json:"oneWay"`
}

// AirportDTO represents the airport map.
type AirportDTO struct {
	Nodes []NodeDTO `json:"nodes"`
	Edges []EdgeDTO `json:"edges"`
	Zones []ZoneDTO `json:"zones"`
}

// ZoneDTO represents zone bounds for rendering.
type ZoneDTO struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	MinX   float32 `json:"minX"`
	MinY   float32 `json:"minY"`
	MaxX   float32 `json:"maxX"`
	MaxY   float32 `json:"maxY"`
}

// NeedsDTO represents agent needs.
type NeedsDTO struct {
	Hunger float32 `json:"hunger"`
	Thirst float32 `json:"thirst"`
	Pee    float32 `json:"pee"`
	Poo    float32 `json:"poo"`
	Tired  float32 `json:"tired"`
	Social float32 `json:"social"`
	Panic  float32 `json:"panic"`
	Smoke  float32 `json:"smoke"`
}

// WalkStateDTO represents agent walking state.
type WalkStateDTO struct {
	Active    bool    `json:"active"`
	FromNode  int     `json:"fromNode"`
	ToNode    int     `json:"toNode"`
	Progress  float32 `json:"progress"`
	TotalDist float32 `json:"totalDist"`
}

// TaskDTO represents an ongoing task.
type TaskDTO struct {
	Active     bool    `json:"active"`
	Action     string  `json:"action"`
	TargetNode int     `json:"targetNode"`
	RemainSec  float32 `json:"remainSec"`
}

// AgentDTO represents an agent for JSON serialization.
type AgentDTO struct {
	ID          int          `json:"id"`
	PosNode     int          `json:"posNode"`
	Zone        int          `json:"zone"`
	Stage       string       `json:"stage"`
	CheckinNode int          `json:"checkinNode"`
	SecEntry    int          `json:"secEntry"`
	GateNode    int          `json:"gateNode"`
	PlaneNode   int          `json:"planeNode"`
	FlightID    int          `json:"flightId"`
	DepartAtSec float32      `json:"departAtSec"`
	Needs       NeedsDTO     `json:"needs"`
	Walking     WalkStateDTO `json:"walking"`
	Task        TaskDTO      `json:"task"`
	Done        bool         `json:"done"`
	Missed      bool         `json:"missed"`
	Boarded     bool         `json:"boarded"`
	Score       float32      `json:"score"`
	// Interpolated position for smooth rendering
	PosX float32 `json:"posX"`
	PosY float32 `json:"posY"`
}

// WeatherDTO represents weather conditions.
type WeatherDTO struct {
	Temperature float32 `json:"temperature"`
	Rain        float32 `json:"rain"`
	Snow        float32 `json:"snow"`
	Humidity    float32 `json:"humidity"`
}

// MetricsDTO represents training metrics.
type MetricsDTO struct {
	Episode          int     `json:"episode"`
	TotalEpisodes    int     `json:"totalEpisodes"`
	Phase            string  `json:"phase"`
	Epsilon          float32 `json:"epsilon"`
	EpisodeReturn    float32 `json:"episodeReturn"`
	Decisions        int     `json:"decisions"`
	ReplayBufferSize int     `json:"replayBufferSize"`
	TrainSteps       int     `json:"trainSteps"`
}

// AgentCountsDTO summarizes agent states.
type AgentCountsDTO struct {
	Total   int `json:"total"`
	Active  int `json:"active"`
	Boarded int `json:"boarded"`
	Missed  int `json:"missed"`
}

// StateDTO represents the full simulation state sent via WebSocket.
type StateDTO struct {
	NowSec      float32        `json:"nowSec"`
	MaxSimSec   float32        `json:"maxSimSec"`
	Agents      []AgentDTO     `json:"agents"`
	Weather     WeatherDTO     `json:"weather"`
	Metrics     MetricsDTO     `json:"metrics"`
	AgentCounts AgentCountsDTO `json:"agentCounts"`
}

// WSMessage represents a WebSocket message.
type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// ControlMessage represents a control command from the client.
type ControlMessage struct {
	Type  string  `json:"type"`
	Value float64 `json:"value,omitempty"`
}

