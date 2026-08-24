package model

import (
	"errors"
	"time"
)

type RunState string

const (
	RunConfigured    RunState = "configured"
	RunArmed         RunState = "armed"
	RunInjecting     RunState = "injecting"
	RunCirculating   RunState = "circulating"
	RunExtracting    RunState = "extracting"
	RunCompleted     RunState = "completed"
	RunDumped        RunState = "dumped"
	RunRadiationTrip RunState = "radiation_trip"
	RunAborted       RunState = "aborted"
	RunIsolated      RunState = "isolated"
)

type Run struct {
	ID               ID        `json:"id"`
	Name             string    `json:"name"`
	State            RunState  `json:"state"`
	OpticsRevision   int64     `json:"optics_revision"`
	BeamlineRevision int64     `json:"beamline_revision"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func NewRun(name string, now time.Time) Run {
	return Run{ID: NewID("run"), Name: name, State: RunConfigured, CreatedAt: now, UpdatedAt: now}
}

func (r Run) Terminal() bool {
	switch r.State {
	case RunCompleted, RunDumped, RunRadiationTrip, RunAborted, RunIsolated:
		return true
	default:
		return false
	}
}

func (r *Run) Move(next RunState, now time.Time) error {
	if r.Terminal() {
		return errors.New("terminal run cannot transition")
	}
	allowed := map[RunState]map[RunState]bool{
		RunConfigured:  {RunArmed: true, RunAborted: true, RunIsolated: true},
		RunArmed:       {RunInjecting: true, RunAborted: true, RunIsolated: true},
		RunInjecting:   {RunCirculating: true, RunDumped: true, RunRadiationTrip: true, RunAborted: true},
		RunCirculating: {RunExtracting: true, RunDumped: true, RunRadiationTrip: true},
		RunExtracting:  {RunCompleted: true, RunDumped: true, RunRadiationTrip: true},
	}
	if !allowed[r.State][next] {
		return errors.New("invalid run transition")
	}
	r.State = next
	r.UpdatedAt = now
	return nil
}
