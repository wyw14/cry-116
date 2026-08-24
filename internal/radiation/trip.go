package radiation

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
)

type TripController struct {
	mu      sync.Mutex
	journal *journal.Store
	dump    func(model.ID, string, time.Time) error
	states  map[model.ID]model.RunState
}

func NewTripController(store *journal.Store, dump func(model.ID, string, time.Time) error) *TripController {
	return &TripController{journal: store, dump: dump, states: map[model.ID]model.RunState{}}
}

func (c *TripController) Trigger(runID model.ID, reason string, now time.Time) error {
	if runID == "" || reason == "" {
		return errors.New("radiation trip requires run and reason")
	}
	c.mu.Lock()
	c.states[runID] = model.RunIsolated
	c.mu.Unlock()
	if err := c.journal.SaveIsolation(runID, reason, now); err != nil {
		return err
	}
	if c.dump != nil {
		if err := c.dump(runID, reason, now); err != nil {
			return err
		}
	}
	if err := c.journal.SealRun(journal.SealRecord{RunID: runID, State: model.RunRadiationTrip, Reason: reason, At: now}); err != nil {
		return errors.New("seal trip event failed: " + err.Error())
	}
	c.mu.Lock()
	c.states[runID] = model.RunRadiationTrip
	c.mu.Unlock()
	return nil
}

func (c *TripController) State(runID model.ID) model.RunState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.states[runID]
}
