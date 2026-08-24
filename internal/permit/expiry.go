package permit

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type ExpirySnapshot struct {
	PermitID model.ID  `json:"permit_id"`
	RunID    model.ID  `json:"run_id"`
	Deadline time.Time `json:"deadline"`
}

func SnapshotExpiry(value model.Permit) ([]byte, error) {
	if value.ID == "" || value.RunID == "" || value.Deadline.IsZero() {
		return nil, errors.New("permit deadline is incomplete")
	}
	return json.Marshal(ExpirySnapshot{PermitID: value.ID, RunID: value.RunID, Deadline: value.Deadline.UTC()})
}

func RestoreExpiry(body []byte, now time.Time) (model.Permit, error) {
	var snapshot ExpirySnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil {
		return model.Permit{}, err
	}
	if snapshot.PermitID == "" || snapshot.RunID == "" || snapshot.Deadline.IsZero() {
		return model.Permit{}, errors.New("invalid permit expiry snapshot")
	}
	return model.Permit{ID: snapshot.PermitID, RunID: snapshot.RunID, Deadline: snapshot.Deadline.UTC(), Active: now.Before(snapshot.Deadline)}, nil
}

func Remaining(value model.Permit, now time.Time) time.Duration {
	if value.Expired(now) {
		return 0
	}
	return value.Deadline.Sub(now)
}
