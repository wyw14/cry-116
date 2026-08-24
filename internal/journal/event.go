package journal

import (
	"encoding/json"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type Event struct {
	ID        model.ID        `json:"id"`
	Sequence  int64           `json:"sequence"`
	Partition string          `json:"partition"`
	Kind      string          `json:"kind"`
	EntityID  model.ID        `json:"entity_id"`
	At        time.Time       `json:"at"`
	Payload   json.RawMessage `json:"payload"`
}

func NewEvent(partition, kind string, entityID model.ID, at time.Time, payload any) (Event, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	return Event{ID: model.NewID("event"), Partition: partition, Kind: kind, EntityID: entityID, At: at, Payload: body}, nil
}

type Snapshot struct {
	Partition string          `json:"partition"`
	Cursor    int64           `json:"cursor"`
	Kind      string          `json:"kind"`
	CreatedAt time.Time       `json:"created_at"`
	Payload   json.RawMessage `json:"payload"`
}

type DeviceAck struct {
	CommandID model.ID `json:"command_id"`
	Device    string   `json:"device"`
	Accepted  bool     `json:"accepted"`
	Complete  bool     `json:"complete"`
	Detail    string   `json:"detail"`
}
