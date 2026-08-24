package rf

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type Pulse struct {
	RunID     model.ID  `json:"run_id"`
	Frequency float64   `json:"frequency"`
	Voltage   float64   `json:"voltage"`
	StartedAt time.Time `json:"started_at"`
	StoppedAt time.Time `json:"stopped_at"`
}

type Controller struct {
	mu           sync.Mutex
	reservations *Reservations
	active       map[model.ID]Pulse
	inhibited    bool
}

func NewController(reservations *Reservations) *Controller {
	return &Controller{reservations: reservations, active: map[model.ID]Pulse{}}
}

func (c *Controller) Start(ctx context.Context, runID model.ID, frequency, voltage float64, now time.Time) (Pulse, error) {
	if err := ctx.Err(); err != nil {
		return Pulse{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.inhibited {
		return Pulse{}, errors.New("rf inhibited")
	}
	if err := c.reservations.Consume(runID); err != nil {
		return Pulse{}, err
	}
	pulse := Pulse{RunID: runID, Frequency: frequency, Voltage: voltage, StartedAt: now}
	c.active[runID] = pulse
	return pulse, nil
}

func (c *Controller) Stop(runID model.ID, now time.Time) (Pulse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	pulse, ok := c.active[runID]
	if !ok {
		return Pulse{}, errors.New("rf pulse not active")
	}
	pulse.StoppedAt = now
	delete(c.active, runID)
	return pulse, nil
}

func (c *Controller) Inhibit(value bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.inhibited = value
}
