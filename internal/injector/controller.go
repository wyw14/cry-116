package injector

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
)

type Command struct {
	ID       model.ID `json:"id"`
	RunID    model.ID `json:"run_id"`
	Epoch    int64    `json:"epoch"`
	Accepted bool     `json:"accepted"`
	Fired    bool     `json:"fired"`
}

type Controller struct {
	mu      sync.Mutex
	device  Device
	journal *journal.Store
	active  map[model.ID]Command
}

func NewController(device Device, store *journal.Store) *Controller {
	return &Controller{device: device, journal: store, active: map[model.ID]Command{}}
}

func (c *Controller) Prepare(ctx context.Context, runID model.ID, epoch int64, now time.Time) (Command, error) {
	if err := ctx.Err(); err != nil {
		return Command{}, err
	}
	command := Command{ID: model.NewID("inject"), RunID: runID, Epoch: epoch}
	if err := c.device.Arm(command.ID, epoch); err != nil {
		return Command{}, err
	}
	command.Accepted = true
	c.mu.Lock()
	c.active[runID] = command
	c.mu.Unlock()
	event, err := journal.NewEvent("injector", "injector_prepared", runID, now, command)
	if err != nil {
		return Command{}, err
	}
	if _, err := c.journal.Append(event); err != nil {
		c.device.Disarm(command.ID)
		return Command{}, err
	}
	return command, nil
}

func (c *Controller) Fire(ctx context.Context, runID model.ID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	command, ok := c.active[runID]
	c.mu.Unlock()
	if !ok {
		return errors.New("no prepared injector command")
	}
	if err := c.device.Fire(command.ID); err != nil {
		return err
	}
	command.Fired = true
	c.mu.Lock()
	c.active[runID] = command
	c.mu.Unlock()
	return nil
}

func (c *Controller) Cancel(runID model.ID) error {
	c.mu.Lock()
	command, ok := c.active[runID]
	delete(c.active, runID)
	c.mu.Unlock()
	if !ok {
		return nil
	}
	return c.device.Disarm(command.ID)
}
