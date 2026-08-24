package rf

import (
	"sort"

	"github.com/wyw14/cry-116/internal/model"
)

type Status struct {
	Inhibited    bool          `json:"inhibited"`
	ActiveRuns   []model.ID    `json:"active_runs"`
	Reservations []Reservation `json:"reservations"`
}

func (c *Controller) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	runs := make([]model.ID, 0, len(c.active))
	for runID := range c.active {
		runs = append(runs, runID)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i] < runs[j] })
	return Status{Inhibited: c.inhibited, ActiveRuns: runs, Reservations: c.reservations.List()}
}

func (c *Controller) Cancel(runID model.ID) bool {
	c.mu.Lock()
	_, active := c.active[runID]
	c.mu.Unlock()
	if active {
		return false
	}
	return c.reservations.ReleaseUnused(runID)
}
