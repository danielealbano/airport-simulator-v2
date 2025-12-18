// Package nn provides neural network wrappers and training utilities.
package nn

import "math/rand"

// Transition represents a single experience in the replay buffer.
type Transition struct {
	S        []float32 // State
	A        int       // Action
	R        float32   // Reward
	S2       []float32 // Next state
	Done     bool      // Terminal state
	Legal2   []bool    // Legal actions in next state
	Discount float32   // Gamma^(dt/baseStep) for variable-time discounting
}

// Replay is an experience replay buffer for DQN training.
type Replay struct {
	buf  []Transition
	cap  int
	idx  int
	full bool
	rand *rand.Rand
}

// NewReplay creates a new replay buffer with given capacity.
func NewReplay(capacity int, seed int64) *Replay {
	return &Replay{
		buf:  make([]Transition, 0, capacity),
		cap:  capacity,
		rand: rand.New(rand.NewSource(seed)),
	}
}

// Add adds a transition to the buffer.
func (r *Replay) Add(t Transition) {
	if len(r.buf) < r.cap {
		r.buf = append(r.buf, t)
		return
	}
	r.buf[r.idx] = t
	r.idx = (r.idx + 1) % r.cap
	r.full = true
}

// Len returns the number of transitions in the buffer.
func (r *Replay) Len() int {
	return len(r.buf)
}

// IsFull returns true if the buffer has reached capacity.
func (r *Replay) IsFull() bool {
	return r.full
}

// Sample returns n random transitions from the buffer.
func (r *Replay) Sample(n int) []Transition {
	if n > len(r.buf) {
		n = len(r.buf)
	}
	out := make([]Transition, n)
	for i := 0; i < n; i++ {
		j := r.rand.Intn(len(r.buf))
		out[i] = r.buf[j]
	}
	return out
}

// Clear removes all transitions from the buffer.
func (r *Replay) Clear() {
	r.buf = r.buf[:0]
	r.idx = 0
	r.full = false
}

