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
	Nodes       []NodeDTO       `json:"nodes"`
	Edges       []EdgeDTO       `json:"edges"`
	Zones       []ZoneDTO       `json:"zones"`
	ThermalData *ThermalDataDTO `json:"thermalData,omitempty"`
}

// RadiatorDTO represents a heat source in the airport.
type RadiatorDTO struct {
	CellX  int     `json:"cellX"`
	CellY  int     `json:"cellY"`
	Power  float32 `json:"power"`
	Radius float32 `json:"radius"`
}

// ThermalDataDTO represents the thermal map of the airport.
type ThermalDataDTO struct {
	CellSize     float32       `json:"cellSize"`
	GridWidth    int           `json:"gridWidth"`
	GridHeight   int           `json:"gridHeight"`
	Temperatures [][]float32   `json:"temperatures"` // 2D grid of temperatures
	Radiators    []RadiatorDTO `json:"radiators"`
}

// ZoneDTO represents zone bounds for rendering.
type ZoneDTO struct {
	ID   int     `json:"id"`
	Name string  `json:"name"`
	MinX float32 `json:"minX"`
	MinY float32 `json:"minY"`
	MaxX float32 `json:"maxX"`
	MaxY float32 `json:"maxY"`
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
	// Urgency (incident timer)
	PeeUrgency   float32 `json:"peeUrgency"`
	PooUrgency   float32 `json:"pooUrgency"`
	TiredUrgency float32 `json:"tiredUrgency"`
}

// WalkStateDTO represents agent walking state.
type WalkStateDTO struct {
	Active        bool    `json:"active"`
	Path          []int   `json:"path,omitempty"` // Full path when walk-path mode
	PathIdx       int     `json:"pathIdx"`        // Current index in path
	FromNode      int     `json:"fromNode"`       // Current segment start
	ToNode        int     `json:"toNode"`         // Current segment end
	Progress      float32 `json:"progress"`       // Progress on current segment
	TotalDist     float32 `json:"totalDist"`
	WalkSpeed     float32 `json:"walkSpeed"`            // Current walk speed in m/s
	SegmentLen    float32 `json:"segmentLen"`           // Length of current segment in meters
	PendingAction string  `json:"pendingAction"`        // Action to execute on arrival
	PendingTarget int     `json:"pendingTarget"`        // Target node for pending action
}

// TaskDTO represents an ongoing task.
type TaskDTO struct {
	Active       bool    `json:"active"`
	Action       string  `json:"action"`
	TargetNode   int     `json:"targetNode"`
	RemainSec    float32 `json:"remainSec"`
	StartedAtSec float32 `json:"startedAtSec"` // When task started (for in-progress visualization)
	ServiceSec   float32 `json:"serviceSec"`   // Base action duration
	QueuePos     int     `json:"queuePos"`     // Position in queue (0 = being served)
	QueueLen     int     `json:"queueLen"`     // Total people in queue
	QueueWaitSec float32 `json:"queueWaitSec"` // Estimated wait time for queue
}

// TimelineEntryDTO represents a completed action with its duration and needs snapshot.
type TimelineEntryDTO struct {
	Action       string   `json:"action"`
	StartSec     float32  `json:"startSec"`
	DurationSec  float32  `json:"durationSec"`
	QueueWaitSec float32  `json:"queueWaitSec"`
	TargetNode   int      `json:"targetNode"`
	NeedsBefore  NeedsDTO `json:"needsBefore"`  // Needs when action started
	NeedsAfter   NeedsDTO `json:"needsAfter"`   // Needs after action completed
	ScoreBefore  float32  `json:"scoreBefore"`  // Score when action started
	ScoreAfter   float32  `json:"scoreAfter"`   // Score after action completed
	StageAfter   string   `json:"stageAfter"`
	IsIncident   bool     `json:"isIncident"` // true = system-forced incident
}

// DebugEntryDTO represents a timestamped debug log entry.
type DebugEntryDTO struct {
	Sec float32 `json:"sec"`
	Msg string  `json:"msg"`
}

// IncompleteEventDTO represents an abandoned or failed action.
type IncompleteEventDTO struct {
	Action     string   `json:"action"`
	TargetNode int      `json:"targetNode"`
	AtSec      float32  `json:"atSec"`
	WaitedSec  float32  `json:"waitedSec"`
	Reason     string   `json:"reason"` // "abandoned", "queue_full", or "incident"
	NeedsAt    NeedsDTO `json:"needsAt"`
	ScoreAfter float32  `json:"scoreAfter"`
}

// WalkingEventDTO represents a walking phase for timeline visualization.
type WalkingEventDTO struct {
	Action     string   `json:"action"`
	TargetNode int      `json:"targetNode"`
	StartSec   float32  `json:"startSec"`
	EndSec     float32  `json:"endSec"` // 0 if still walking
	NeedsAt    NeedsDTO `json:"needsAt"`
}

// AgentDTO represents an agent for JSON serialization.
type AgentDTO struct {
	ID           int          `json:"id"`
	PosNode      int          `json:"posNode"`
	Zone         int          `json:"zone"`
	Stage        string       `json:"stage"`
	EntranceNode int          `json:"entranceNode"`
	CheckinNode  int          `json:"checkinNode"`
	SecEntry     int          `json:"secEntry"`
	GateNode     int          `json:"gateNode"`
	FlightID     int          `json:"flightId"`
	DepartAtSec  float32      `json:"departAtSec"`
	ArrivesAtSec float32      `json:"arrivesAtSec"`
	Arrived      bool         `json:"arrived"`
	Needs        NeedsDTO     `json:"needs"`
	Walking      WalkStateDTO `json:"walking"`
	Task         TaskDTO      `json:"task"`
	Done         bool         `json:"done"`
	Missed       bool         `json:"missed"`
	Boarded      bool         `json:"boarded"`
	BoardedAtSec float32      `json:"boardedAtSec"` // Sim time when agent boarded
	Score        float32      `json:"score"`
	// Interpolated position for smooth rendering
	PosX float32 `json:"posX"`
	PosY float32 `json:"posY"`
	// Timeline of completed actions
	Timeline []TimelineEntryDTO `json:"timeline"`
	// Walking events (for timeline visualization)
	WalkingEvents []WalkingEventDTO `json:"walkingEvents,omitempty"`
	// Incomplete events (abandoned or failed)
	IncompleteEvents []IncompleteEventDTO `json:"incompleteEvents,omitempty"`
	// Debug log (last N entries)
	DebugLog []DebugEntryDTO `json:"debugLog,omitempty"`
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
	AvgLoss          float32 `json:"avgLoss"`
}

// AgentCountsDTO summarizes agent states.
type AgentCountsDTO struct {
	Total   int `json:"total"`
	Pending int `json:"pending"` // Not yet arrived at airport
	Active  int `json:"active"`
	Boarded int `json:"boarded"`
	Missed  int `json:"missed"`
}

// StateDTO represents the full simulation state sent via WebSocket.
type StateDTO struct {
	NowSec      float32         `json:"nowSec"`
	MaxSimSec   float32         `json:"maxSimSec"`
	Agents      []AgentDTO      `json:"agents"`
	Metrics     MetricsDTO      `json:"metrics"`
	AgentCounts AgentCountsDTO  `json:"agentCounts"`
	Stats       EpisodeStatsDTO `json:"stats"` // Real-time episode statistics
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

// EpisodeStatsDTO represents statistics collected during an episode.
type EpisodeStatsDTO struct {
	POIUsage      map[string]int `json:"poiUsage"`      // node type -> usage count
	ActionCounts  map[string]int `json:"actionCounts"`  // action -> count
	QueueAbandons int            `json:"queueAbandons"` // total queue abandonments
}

// EpisodeSummaryDTO represents complete episode data for history.
type EpisodeSummaryDTO struct {
	Episode     int             `json:"episode"`
	Return      float32         `json:"return"`
	Phase       string          `json:"phase"`
	IsEval      bool            `json:"isEval"`
	Stats       EpisodeStatsDTO `json:"stats"`
	FinalAgents []AgentDTO      `json:"finalAgents"`
}

// SettingsDTO represents simulation settings sent to clients.
type SettingsDTO struct {
	WalkPath      bool `json:"walkPath"`
	ShowWaypoints bool `json:"showWaypoints"`
}

// AgentPositionDTO is a compact representation for frequent position updates.
type AgentPositionDTO struct {
	ID       int     `json:"id"`
	PosX     float32 `json:"x"`
	PosY     float32 `json:"y"`
	PosNode  int     `json:"n"`
	Walking  bool    `json:"w"`
	Progress float32 `json:"p,omitempty"` // Walking progress
	Done     bool    `json:"d,omitempty"`
	Boarded  bool    `json:"b,omitempty"`
}

// PositionUpdateDTO is a lightweight state update sent frequently.
type PositionUpdateDTO struct {
	NowSec      float32            `json:"nowSec"`
	Agents      []AgentPositionDTO `json:"agents"`
	AgentCounts AgentCountsDTO     `json:"agentCounts"`
	Metrics     MetricsDTO         `json:"metrics"`
}
