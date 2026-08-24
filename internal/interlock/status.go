package interlock

import (
	"sort"

	"github.com/wyw14/cry-116/internal/model"
)

type Status struct {
	Decision Decision  `json:"decision"`
	Trips    []RunTrip `json:"trips"`
}

type RunTrip struct {
	RunID     model.ID        `json:"run_id"`
	Interlock model.Interlock `json:"interlock"`
}

func (m *TripManager) List() []RunTrip {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]RunTrip, 0, len(m.tripped))
	for runID, value := range m.tripped {
		result = append(result, RunTrip{RunID: runID, Interlock: value})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RunID < result[j].RunID })
	return result
}

func CombinedStatus(arbiter *Arbiter, trips *TripManager) Status {
	return Status{Decision: arbiter.Decision(), Trips: trips.List()}
}
