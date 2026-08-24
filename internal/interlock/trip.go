package interlock

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type TripAction func(model.ID, string, time.Time) error

type TripManager struct {
	mu      sync.Mutex
	action  TripAction
	tripped map[model.ID]model.Interlock
}

func NewTripManager(action TripAction) *TripManager {
	return &TripManager{action: action, tripped: map[model.ID]model.Interlock{}}
}

func (m *TripManager) Apply(runID model.ID, decision Decision, now time.Time) error {
	if decision.Safe {
		return nil
	}
	if runID == "" || len(decision.Reasons) == 0 {
		return errors.New("unsafe decision is incomplete")
	}
	reason := decision.Reasons[0]
	interlock := model.Interlock{Name: "beam-safety", Tripped: true, Reason: reason, Revision: decision.Revision, At: now}
	m.mu.Lock()
	current, exists := m.tripped[runID]
	if exists && current.Revision >= interlock.Revision {
		m.mu.Unlock()
		return nil
	}
	m.tripped[runID] = interlock
	m.mu.Unlock()
	if m.action != nil {
		return m.action(runID, reason, now)
	}
	return nil
}
