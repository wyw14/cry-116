package run

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
)

type StateStore struct {
	mu      sync.Mutex
	journal *journal.Store
	runs    map[model.ID]model.Run
}

func NewStateStore(store *journal.Store) *StateStore {
	return &StateStore{journal: store, runs: map[model.ID]model.Run{}}
}

func (s *StateStore) Create(name string, now time.Time) (model.Run, error) {
	if name == "" {
		return model.Run{}, errors.New("run name is required")
	}
	value := model.NewRun(name, now)
	event, err := journal.NewEvent("runs", "run_created", value.ID, now, value)
	if err != nil {
		return model.Run{}, err
	}
	if _, err := s.journal.Append(event); err != nil {
		return model.Run{}, err
	}
	s.mu.Lock()
	s.runs[value.ID] = value
	s.mu.Unlock()
	return value, nil
}

func (s *StateStore) Transition(id model.ID, state model.RunState, now time.Time) (model.Run, error) {
	s.mu.Lock()
	value, ok := s.runs[id]
	if !ok {
		s.mu.Unlock()
		return model.Run{}, errors.New("run not found")
	}
	if err := value.Move(state, now); err != nil {
		s.mu.Unlock()
		return model.Run{}, err
	}
	s.mu.Unlock()
	event, err := journal.NewEvent("runs", "run_transition", id, now, value)
	if err != nil {
		return model.Run{}, err
	}
	if _, err := s.journal.Append(event); err != nil {
		return model.Run{}, err
	}
	s.mu.Lock()
	s.runs[id] = value
	s.mu.Unlock()
	return value, nil
}

func (s *StateStore) SetSafetyState(id model.ID, state model.RunState, now time.Time) (model.Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.runs[id]
	if !ok {
		return model.Run{}, errors.New("run not found")
	}
	value.State = state
	value.UpdatedAt = now
	s.runs[id] = value
	return value, nil
}

func (s *StateStore) Get(id model.ID) (model.Run, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.runs[id]
	return value, ok
}

func (s *StateStore) List() []model.Run {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]model.Run, 0, len(s.runs))
	for _, value := range s.runs {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}
