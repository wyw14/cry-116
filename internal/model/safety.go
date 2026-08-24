package model

import "time"

type EvidenceKind string

const (
	EvidenceVacuum    EvidenceKind = "vacuum"
	EvidenceMagnet    EvidenceKind = "magnet"
	EvidenceRF        EvidenceKind = "rf"
	EvidenceAccess    EvidenceKind = "access"
	EvidenceRadiation EvidenceKind = "radiation"
)

type Evidence struct {
	ID       ID           `json:"id"`
	RunID    ID           `json:"run_id"`
	Kind     EvidenceKind `json:"kind"`
	Revision int64        `json:"revision"`
	Ready    bool         `json:"ready"`
	Detail   string       `json:"detail"`
	At       time.Time    `json:"at"`
}

type Permit struct {
	ID               ID         `json:"id"`
	RunID            ID         `json:"run_id"`
	BeamlineRevision int64      `json:"beamline_revision"`
	Active           bool       `json:"active"`
	Deadline         time.Time  `json:"deadline"`
	Evidence         []Evidence `json:"evidence"`
}

func (p Permit) Expired(now time.Time) bool {
	return p.Deadline.IsZero() || !now.Before(p.Deadline)
}

func (p Permit) Allows(now time.Time, revision int64) bool {
	if !p.Active || p.Expired(now) || p.BeamlineRevision != revision || len(p.Evidence) == 0 {
		return false
	}
	for _, item := range p.Evidence {
		if !item.Ready {
			return false
		}
	}
	return true
}

type Interlock struct {
	Name     string    `json:"name"`
	Tripped  bool      `json:"tripped"`
	Reason   string    `json:"reason"`
	Revision int64     `json:"revision"`
	At       time.Time `json:"at"`
}
