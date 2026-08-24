package beam

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type State string

const (
	BeamOff         State = "off"
	BeamInjecting   State = "injecting"
	BeamZero        State = "zero"
)

type Snapshot struct {
	RunID      model.ID  `json:"run_id"`
	State      State     `json:"state"`
	Intensity  float64   `json:"intensity"`
	Revision   int64     `json:"revision"`
	ObservedAt time.Time `json:"observed_at"`
}

type Controller struct {
	mu      sync.Mutex
	current Snapshot
	history []Snapshot
}

func NewController() *Controller {
	return &Controller{current: Snapshot{State: BeamOff}}
}

func (c *Controller) Update(runID model.ID, state State, intensity float64, now time.Time) (Snapshot, error) {
	if runID == "" || now.IsZero() || intensity < 0 {
		return Snapshot{}, errors.New("invalid beam observation")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if state == BeamZero {
		intensity = 0
	}
	c.current = Snapshot{RunID: runID, State: state, Intensity: intensity, Revision: c.current.Revision + 1, ObservedAt: now}
	c.history = append(c.history, c.current)
	return c.current, nil
}

func (c *Controller) Current() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current
}

func (c *Controller) BeamOff() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current.State == BeamOff || c.current.State == BeamZero
}

func (c *Controller) History() []Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Snapshot(nil), c.history...)
}
