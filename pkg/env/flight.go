package env

import "math/rand"

// Flight represents a scheduled flight.
type Flight struct {
	ID          int
	GateNode    int // Gate handles both check-in and boarding
	DepartAtSec float32
}

// FlightSchedule manages flight assignments.
type FlightSchedule struct {
	Flights []Flight
}

// NewFlightScheduleFromGates creates a flight schedule from gate node IDs.
func NewFlightScheduleFromGates(gates []int, baseDepartSec float32, spreadSec float32, r *rand.Rand) *FlightSchedule {
	flights := make([]Flight, len(gates))
	for i, gateID := range gates {
		// Stagger departure times
		offset := r.Float32() * spreadSec
		flights[i] = Flight{
			ID:          i,
			GateNode:    gateID,
			DepartAtSec: baseDepartSec + offset,
		}
	}
	return &FlightSchedule{Flights: flights}
}

// AssignFlight assigns an agent to a flight.
// Returns flight ID, gate node, and departure time.
func (fs *FlightSchedule) AssignFlight(r *rand.Rand) (flightID int, gateNode int, departAtSec float32) {
	if len(fs.Flights) == 0 {
		return -1, -1, 0
	}
	f := fs.Flights[r.Intn(len(fs.Flights))]
	return f.ID, f.GateNode, f.DepartAtSec
}

// GetFlight returns a flight by ID.
func (fs *FlightSchedule) GetFlight(id int) *Flight {
	if id < 0 || id >= len(fs.Flights) {
		return nil
	}
	return &fs.Flights[id]
}
