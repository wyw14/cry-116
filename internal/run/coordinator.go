package run

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-116/internal/interlock"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/permit"
)

type Coordinator struct {
	states    *StateStore
	beamlines *Beamlines
	injection *InjectionService
	permits   *permit.Evaluator
	arbiter   *interlock.Arbiter
	trips     *interlock.TripManager
}

func NewCoordinator(states *StateStore, beamlines *Beamlines, injection *InjectionService, permits *permit.Evaluator, arbiter *interlock.Arbiter, trips *interlock.TripManager) *Coordinator {
	return &Coordinator{states: states, beamlines: beamlines, injection: injection, permits: permits, arbiter: arbiter, trips: trips}
}

func (c *Coordinator) Create(name string, sectors []string, now time.Time) (model.Run, error) {
	value, err := c.states.Create(name, now)
	if err != nil {
		return model.Run{}, err
	}
	beamline, err := c.beamlines.Update(value.ID, sectors, now)
	if err != nil {
		return model.Run{}, err
	}
	value.BeamlineRevision = beamline.Revision
	c.states.mu.Lock()
	c.states.runs[value.ID] = value
	c.states.mu.Unlock()
	return value, nil
}

func (c *Coordinator) Arm(runID model.ID, now time.Time) (model.Run, error) {
	beamline, ok := c.beamlines.Get(runID)
	if !ok {
		return model.Run{}, errors.New("beamline missing")
	}
	permitValue, ok := c.permits.Get(runID, now)
	if !ok || !permitValue.Allows(now, beamline.Revision) {
		return model.Run{}, errors.New("active beam permit required")
	}
	return c.states.Transition(runID, model.RunArmed, now)
}

func (c *Coordinator) PrepareInjection(ctx context.Context, runID model.ID, window string, now time.Time) error {
	_, err := c.injection.Prepare(ctx, runID, window, now)
	return err
}

func (c *Coordinator) StartInjection(ctx context.Context, runID model.ID, now time.Time) error {
	return c.injection.Start(ctx, runID, now)
}

func (c *Coordinator) CancelInjection(runID model.ID, now time.Time) error {
	return c.injection.Cancel(runID, now)
}

func (c *Coordinator) SubmitFact(runID model.ID, fact interlock.Fact, now time.Time) error {
	decision := c.arbiter.Submit(fact)
	if decision.Safe {
		return nil
	}
	if err := c.trips.Apply(runID, decision, now); err != nil {
		c.states.SetSafetyState(runID, model.RunIsolated, now)
		return fmt.Errorf("interlock trip failed: %w", err)
	}
	_, err := c.states.SetSafetyState(runID, model.RunDumped, now)
	return err
}

func (c *Coordinator) Get(runID model.ID) (model.Run, bool) {
	return c.states.Get(runID)
}

func (c *Coordinator) List() []model.Run {
	return c.states.List()
}

func (c *Coordinator) Beamline(runID model.ID) (Beamline, bool) {
	return c.beamlines.Get(runID)
}
