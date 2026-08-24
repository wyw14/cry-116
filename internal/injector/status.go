package injector

import (
	"sort"

	"github.com/wyw14/cry-116/internal/model"
)

type Status struct {
	RunID    model.ID `json:"run_id"`
	Command  model.ID `json:"command"`
	Epoch    int64    `json:"epoch"`
	Accepted bool     `json:"accepted"`
	Fired    bool     `json:"fired"`
}

func (c *Controller) Status(runID model.ID) (Status, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	command, ok := c.active[runID]
	if !ok {
		return Status{}, false
	}
	return Status{RunID: runID, Command: command.ID, Epoch: command.Epoch, Accepted: command.Accepted, Fired: command.Fired}, true
}

func (c *Controller) ActiveRuns() []model.ID {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := make([]model.ID, 0, len(c.active))
	for runID := range c.active {
		result = append(result, runID)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}
