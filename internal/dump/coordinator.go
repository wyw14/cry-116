package dump

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/beam"
	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/rf"
)

type Coordinator struct {
	mu       sync.Mutex
	commands *Commands
	beam     *beam.Controller
	rf       *rf.Controller
	journal  *journal.Store
	active   map[model.ID]Command
}

func NewCoordinator(commands *Commands, beamController *beam.Controller, rfController *rf.Controller, store *journal.Store) *Coordinator {
	return &Coordinator{commands: commands, beam: beamController, rf: rfController, journal: store, active: map[model.ID]Command{}}
}

func (c *Coordinator) Start(runID model.ID, reason string, now time.Time) (Command, error) {
	if runID == "" || reason == "" {
		return Command{}, errors.New("dump requires run and reason")
	}
	c.rf.Inhibit(true)
	command, err := c.commands.Begin(runID, now)
	if err != nil {
		return Command{}, err
	}
	c.mu.Lock()
	c.active[runID] = command
	c.mu.Unlock()
	_, err = c.beam.Update(runID, beam.BeamZero, 0, now)
	if err != nil {
		return Command{}, err
	}
	return command, nil
}

func (c *Coordinator) Retry(runID model.ID, now time.Time) (Command, error) {
	c.mu.Lock()
	command, ok := c.active[runID]
	c.mu.Unlock()
	if !ok {
		return Command{}, errors.New("dump is not active")
	}
	updated, err := c.commands.Retry(command, now)
	if err != nil {
		return Command{}, err
	}
	c.mu.Lock()
	c.active[runID] = updated
	c.mu.Unlock()
	return updated, nil
}

func (c *Coordinator) Confirm(runID model.ID, now time.Time) (Command, error) {
	c.mu.Lock()
	command, ok := c.active[runID]
	c.mu.Unlock()
	if !ok {
		return Command{}, errors.New("dump is not active")
	}
	updated, err := c.commands.Confirm(command, now)
	if err != nil {
		return Command{}, err
	}
	c.mu.Lock()
	c.active[runID] = updated
	c.mu.Unlock()
	return updated, nil
}

func (c *Coordinator) Seal(runID model.ID, state model.RunState, reason string, now time.Time) error {
	if !c.beam.BeamOff() {
		return errors.New("beam is not zero")
	}
	return c.journal.SealRun(journal.SealRecord{RunID: runID, State: state, Reason: reason, At: now})
}

func (c *Coordinator) Status(runID model.ID) (Command, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	command, ok := c.active[runID]
	return command, ok
}
