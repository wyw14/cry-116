package access

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type Admission struct {
	SessionID model.ID `json:"session_id"`
	Zone      Zone     `json:"zone"`
	Accepted  bool     `json:"accepted"`
}

// SafetyGate arbitrates mutual exclusion between personnel access and beam
// permit. Access and beam are opposing hazards: only one may hold the gate at a
// time. A single mutex serializes the check-and-set across both sides so that a
// concurrent access request and injection request cannot each observe the
// other side clear and both succeed.
type SafetyGate struct {
	mu          sync.Mutex
	beamOwner   model.ID
	accessOwner model.ID
}

func NewSafetyGate() *SafetyGate {
	return &SafetyGate{}
}

func (g *SafetyGate) AcquireBeam(runID model.ID, doorsClosed func() bool) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.accessOwner != "" || !doorsClosed() {
		return false
	}
	g.beamOwner = runID
	return true
}

func (g *SafetyGate) AcquireAccess(sessionID model.ID, beamOff func() bool) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.beamOwner != "" || !beamOff() {
		return false
	}
	g.accessOwner = sessionID
	return true
}

func (g *SafetyGate) ReleaseBeam(runID model.ID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.beamOwner == runID {
		g.beamOwner = ""
	}
}

func (g *SafetyGate) ReleaseAccess(sessionID model.ID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.accessOwner == sessionID {
		g.accessOwner = ""
	}
}

func (z *Zones) Open(name string, gate *SafetyGate, beamOff func() bool, now time.Time) (Admission, error) {
	sessionID := model.NewID("access")
	if !gate.AcquireAccess(sessionID, beamOff) {
		return Admission{}, errors.New("access conflicts with beam operation")
	}
	z.mu.Lock()
	defer z.mu.Unlock()
	zone, err := z.get(name)
	if err != nil {
		gate.ReleaseAccess(sessionID)
		return Admission{}, err
	}
	if zone.State != ZoneSecured {
		gate.ReleaseAccess(sessionID)
		return Admission{}, errors.New("zone is not secured")
	}
	zone.State = ZoneOccupied
	zone.SessionID = sessionID
	zone.People = 1
	zone = z.update(zone, now)
	return Admission{SessionID: sessionID, Zone: zone, Accepted: true}, nil
}

func (z *Zones) Exit(name string, sessionID model.ID, now time.Time) (Zone, error) {
	z.mu.Lock()
	defer z.mu.Unlock()
	zone, err := z.get(name)
	if err != nil {
		return Zone{}, err
	}
	if zone.SessionID != sessionID || zone.State != ZoneOccupied {
		return Zone{}, errors.New("access session mismatch")
	}
	zone.People = 0
	zone.State = ZoneClearing
	return z.update(zone, now), nil
}
