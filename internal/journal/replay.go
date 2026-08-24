package journal

import (
	"encoding/json"
	"sort"

	"github.com/wyw14/cry-116/internal/model"
)

type RecoveredRun struct {
	RunID        model.ID
	State        model.RunState
	Reason       string
	LastSequence int64
}

func (s *Store) RecoverRuns() (map[model.ID]RecoveredRun, error) {
	events, err := s.Events()
	if err != nil {
		return nil, err
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].Sequence < events[j].Sequence })
	result := map[model.ID]RecoveredRun{}
	for _, event := range events {
		switch event.Kind {
		case "run_sealed", "run_isolated":
			var record SealRecord
			if err := json.Unmarshal(event.Payload, &record); err != nil {
				return nil, err
			}
			current := result[record.RunID]
			if current.State == model.RunRadiationTrip || current.State == model.RunDumped || current.State == model.RunIsolated {
				continue
			}
			result[record.RunID] = RecoveredRun{RunID: record.RunID, State: record.State, Reason: record.Reason, LastSequence: event.Sequence}
		}
	}
	return result, nil
}

func (s *Store) Cursor() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sequence
}
