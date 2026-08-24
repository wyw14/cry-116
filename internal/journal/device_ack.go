package journal

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

func (s *Store) RecordAck(partition string, ack DeviceAck, now time.Time) error {
	event, err := NewEvent(partition, "device_ack", ack.CommandID, now, ack)
	if err != nil {
		return err
	}
	_, err = s.Append(event)
	return err
}

func (s *Store) FindAck(commandID model.ID) (DeviceAck, bool, error) {
	events, err := s.Events()
	if err != nil {
		return DeviceAck{}, false, err
	}
	var result DeviceAck
	found := false
	for _, event := range events {
		if event.Kind != "device_ack" || event.EntityID != commandID {
			continue
		}
		if err := json.Unmarshal(event.Payload, &result); err != nil {
			return DeviceAck{}, false, err
		}
		found = true
	}
	return result, found, nil
}

func (s *Store) RequireAccepted(commandID model.ID) (DeviceAck, error) {
	ack, found, err := s.FindAck(commandID)
	if err != nil {
		return DeviceAck{}, err
	}
	if !found || !ack.Accepted {
		return DeviceAck{}, errors.New("device command has not been accepted")
	}
	return ack, nil
}
