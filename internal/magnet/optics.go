package magnet

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
)

type OpticsSet struct {
	Revision int64              `json:"revision"`
	Targets  map[string]float64 `json:"targets"`
}

type Manager struct {
	mu      sync.Mutex
	power   PowerSupply
	journal *journal.Store
	current OpticsSet
}

func NewManager(power PowerSupply, store *journal.Store, initial OpticsSet) *Manager {
	return &Manager{power: power, journal: store, current: cloneSet(initial)}
}

func cloneSet(source OpticsSet) OpticsSet {
	targets := map[string]float64{}
	for name, value := range source.Targets {
		targets[name] = value
	}
	return OpticsSet{Revision: source.Revision, Targets: targets}
}

func (m *Manager) Apply(runID model.ID, next OpticsSet, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	previous := cloneSet(m.current)
	applied := []string{}
	for _, name := range orderedNames(next.Targets) {
		command := model.NewID("magnet")
		if err := m.power.SetCurrent(command, name, next.Targets[name]); err != nil {
			for index := len(applied) - 1; index >= 0; index-- {
				rollbackName := applied[index]
				if rollbackErr := m.power.SetCurrent(model.NewID("rollback"), rollbackName, previous.Targets[rollbackName]); rollbackErr != nil {
					return fmt.Errorf("apply failed: %v; rollback %s failed: %w", err, rollbackName, rollbackErr)
				}
			}
			return fmt.Errorf("apply optics revision %d: %w", next.Revision, err)
		}
		applied = append(applied, name)
	}
	m.current = cloneSet(next)
	event, err := journal.NewEvent("magnets", "optics_applied", runID, now, next)
	if err != nil {
		return err
	}
	_, err = m.journal.Append(event)
	return err
}

func (m *Manager) Current() OpticsSet {
	m.mu.Lock()
	defer m.mu.Unlock()
	return cloneSet(m.current)
}
