package journal

import (
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type SealRecord struct {
	RunID  model.ID       `json:"run_id"`
	State  model.RunState `json:"state"`
	Reason string         `json:"reason"`
	At     time.Time      `json:"at"`
}

func (s *Store) SealRun(record SealRecord) error {
	if record.RunID == "" || record.At.IsZero() {
		return errors.New("incomplete seal record")
	}
	event, err := NewEvent("runs", "run_sealed", record.RunID, record.At, record)
	if err != nil {
		return err
	}
	_, err = s.Append(event)
	if err != nil {
		return err
	}
	return s.SaveSnapshot("run-"+record.RunID.String(), "run_seal", record, event.Sequence, record.At)
}

func (s *Store) SaveIsolation(runID model.ID, reason string, now time.Time) error {
	record := SealRecord{RunID: runID, State: model.RunIsolated, Reason: reason, At: now}
	event, err := NewEvent("runs", "run_isolated", runID, now, record)
	if err != nil {
		return err
	}
	_, err = s.Append(event)
	return err
}
