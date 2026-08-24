package access

import (
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/radiation"
)

func (z *Zones) Secure(name string, sessionID model.ID, surveys *radiation.SurveyService, gate *SafetyGate, now time.Time) (Zone, error) {
	if !surveys.ClearFor(sessionID, name) {
		return Zone{}, errors.New("committed radiation survey required")
	}
	z.mu.Lock()
	zone, err := z.get(name)
	if err != nil {
		z.mu.Unlock()
		return Zone{}, err
	}
	if zone.SessionID != sessionID || zone.State != ZoneClearing || zone.People != 0 {
		z.mu.Unlock()
		return Zone{}, errors.New("zone cannot be secured")
	}
	zone.State = ZoneSecured
	zone = z.update(zone, now)
	z.mu.Unlock()
	gate.ReleaseAccess(sessionID)
	return zone, nil
}

func (z *Zones) ClearAndSecure(name string, sessionID model.ID, doseRate, limit float64, surveys *radiation.SurveyService, gate *SafetyGate, now time.Time) (Zone, error) {
	zone, err := z.Exit(name, sessionID, now)
	if err != nil {
		return Zone{}, err
	}
	z.mu.Lock()
	zone.State = ZoneSecured
	zone = z.update(zone, now)
	z.mu.Unlock()
	gate.ReleaseAccess(sessionID)
	if _, err := surveys.Commit(sessionID, name, doseRate, limit, now); err != nil {
		return zone, err
	}
	return zone, nil
}
