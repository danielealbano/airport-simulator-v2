package env

// QueueEntry represents an agent waiting in a queue.
type QueueEntry struct {
	AgentID      int
	JoinedAtSec  float32
	ServiceStart float32 // When service starts (0 if still waiting)
}

// Queue represents a FIFO queue at a POI node.
type Queue struct {
	NodeID   int
	Capacity int
	Entries  []QueueEntry
}

// NewQueue creates a new queue for a node.
func NewQueue(nodeID int, capacity int) *Queue {
	return &Queue{
		NodeID:   nodeID,
		Capacity: capacity,
		Entries:  make([]QueueEntry, 0),
	}
}

// Len returns the number of agents in queue.
func (q *Queue) Len() int {
	return len(q.Entries)
}

// IsFull returns true if queue is at capacity.
func (q *Queue) IsFull() bool {
	return len(q.Entries) >= q.Capacity
}

// Join adds an agent to the end of the queue.
func (q *Queue) Join(agentID int, nowSec float32) {
	q.Entries = append(q.Entries, QueueEntry{
		AgentID:     agentID,
		JoinedAtSec: nowSec,
	})
}

// IsAtFront returns true if the agent is at the front of the queue.
func (q *Queue) IsAtFront(agentID int) bool {
	if len(q.Entries) == 0 {
		return false
	}
	return q.Entries[0].AgentID == agentID
}

// Position returns the agent's position in queue (0 = front), or -1 if not found.
func (q *Queue) Position(agentID int) int {
	for i, e := range q.Entries {
		if e.AgentID == agentID {
			return i
		}
	}
	return -1
}

// Leave removes an agent from the queue.
func (q *Queue) Leave(agentID int) {
	for i, e := range q.Entries {
		if e.AgentID == agentID {
			q.Entries = append(q.Entries[:i], q.Entries[i+1:]...)
			return
		}
	}
}

// StartService marks the front agent as being served.
func (q *Queue) StartService(nowSec float32) {
	if len(q.Entries) > 0 {
		q.Entries[0].ServiceStart = nowSec
	}
}

// FinishService removes the front agent after service completes.
func (q *Queue) FinishService() {
	if len(q.Entries) > 0 {
		q.Entries = q.Entries[1:]
	}
}

// WaitTime returns estimated wait time for an agent based on position.
func (q *Queue) WaitTime(agentID int, avgServiceSec float32) float32 {
	pos := q.Position(agentID)
	if pos < 0 {
		return 0
	}
	return float32(pos) * avgServiceSec
}

// QueueManager manages all queues in the environment.
type QueueManager struct {
	queues map[int]*Queue // nodeID -> Queue
}

// NewQueueManager creates a new queue manager.
func NewQueueManager() *QueueManager {
	return &QueueManager{
		queues: make(map[int]*Queue),
	}
}

// GetOrCreate returns the queue for a node, creating if needed.
func (qm *QueueManager) GetOrCreate(nodeID int, capacity int) *Queue {
	if q, ok := qm.queues[nodeID]; ok {
		return q
	}
	q := NewQueue(nodeID, capacity)
	qm.queues[nodeID] = q
	return q
}

// Get returns the queue for a node, or nil if not found.
func (qm *QueueManager) Get(nodeID int) *Queue {
	return qm.queues[nodeID]
}

// Occupancy returns total agents at a node (queue + being served).
func (qm *QueueManager) Occupancy(nodeID int) int {
	if q := qm.queues[nodeID]; q != nil {
		return q.Len()
	}
	return 0
}

// IsQueueFull returns true if the queue at the given node is full.
// Returns false if no queue exists (queue will be created on demand).
func (qm *QueueManager) IsQueueFull(nodeID int, capacity int) bool {
	q := qm.queues[nodeID]
	if q == nil {
		return false // Queue doesn't exist yet, so not full
	}
	return q.Len() >= capacity
}

