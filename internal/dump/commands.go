package dump

import (
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
)

type Command struct {
	ID        model.ID `json:"id"`
	RunID     model.ID `json:"run_id"`
	Accepted  bool     `json:"accepted"`
	Completed bool     `json:"completed"`
	Attempts  int      `json:"attempts"`
}

type Commands struct {
	kicker  Kicker
	journal *journal.Store
}

func NewCommands(kicker Kicker, store *journal.Store) *Commands {
	return &Commands{kicker: kicker, journal: store}
}

func (c *Commands) Begin(runID model.ID, now time.Time) (Command, error) {
	command := Command{ID: model.NewID("dump"), RunID: runID, Attempts: 1}
	if err := c.kicker.Fire(command.ID); err != nil {
		return Command{}, err
	}
	command.Accepted = true
	ack := journal.DeviceAck{CommandID: command.ID, Device: "dump-kicker", Accepted: true}
	if err := c.journal.RecordAck("dump", ack, now); err != nil {
		return Command{}, err
	}
	return command, nil
}

func (c *Commands) Retry(command Command, now time.Time) (Command, error) {
	ack, err := c.journal.RequireAccepted(command.ID)
	if err != nil {
		return Command{}, err
	}
	if ack.Accepted {
		complete, err := c.kicker.Query(command.ID)
		if err != nil {
			return Command{}, err
		}
		command.Attempts++
		command.Completed = complete
		return command, nil
	}
	return Command{}, errors.New("dump command acceptance is unknown")
}

func (c *Commands) Confirm(command Command, now time.Time) (Command, error) {
	complete, err := c.kicker.Query(command.ID)
	if err != nil {
		return Command{}, err
	}
	command.Completed = complete
	ack := journal.DeviceAck{CommandID: command.ID, Device: "dump-kicker", Accepted: true, Complete: complete}
	if err := c.journal.RecordAck("dump", ack, now); err != nil {
		return Command{}, err
	}
	return command, nil
}
