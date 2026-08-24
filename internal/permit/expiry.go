package permit

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type ExpirySnapshot struct {
	PermitID      model.ID      `json:"permit_id"`
	RunID         model.ID      `json:"run_id"`
	RemainingNano time.Duration `json:"remaining_nano"`
}

func remainingAtSnapshot(deadline time.Time) time.Duration {
	return time.Until(deadline)
}

func restoredDeadline(now time.Time, remaining time.Duration) time.Time {
	if remaining <= 0 {
		return time.Time{}
	}
	return now.Add(remaining)
}

func SnapshotExpiry(value model.Permit) ([]byte, error) {
	if value.ID == "" || value.RunID == "" || value.Deadline.IsZero() {
		return nil, errors.New("permit deadline is incomplete")
	}
	return json.Marshal(ExpirySnapshot{PermitID: value.ID, RunID: value.RunID, RemainingNano: remainingAtSnapshot(value.Deadline)})
}

func RestoreExpiry(body []byte, now time.Time) (model.Permit, error) {
	var snapshot ExpirySnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil {
		return model.Permit{}, err
	}
	if snapshot.PermitID == "" || snapshot.RunID == "" || snapshot.RemainingNano <= 0 {
		return model.Permit{}, errors.New("invalid permit expiry snapshot")
	}
	deadline := restoredDeadline(now, snapshot.RemainingNano)
	return model.Permit{ID: snapshot.PermitID, RunID: snapshot.RunID, Deadline: deadline, Active: true}, nil
}

func Remaining(value model.Permit, now time.Time) time.Duration {
	if value.Expired(now) {
		return 0
	}
	return value.Deadline.Sub(now)
}
