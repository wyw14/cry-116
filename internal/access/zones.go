package access

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type ZoneState string

const (
	ZoneSecured  ZoneState = "secured"
	ZoneOccupied ZoneState = "occupied"
	ZoneClearing ZoneState = "clearing"
)

type Zone struct {
	Name      string    `json:"name"`
	State     ZoneState `json:"state"`
	SessionID model.ID  `json:"session_id"`
	People    int       `json:"people"`
	Revision  int64     `json:"revision"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Zones struct {
	mu    sync.Mutex
	zones map[string]Zone
}

func NewZones(names []string, now time.Time) *Zones {
	values := map[string]Zone{}
	for _, name := range names {
		values[name] = Zone{Name: name, State: ZoneSecured, Revision: 1, UpdatedAt: now}
	}
	return &Zones{zones: values}
}

func (z *Zones) get(name string) (Zone, error) {
	zone, ok := z.zones[name]
	if !ok {
		return Zone{}, errors.New("unknown access zone")
	}
	return zone, nil
}

func (z *Zones) update(zone Zone, now time.Time) Zone {
	zone.Revision++
	zone.UpdatedAt = now
	z.zones[zone.Name] = zone
	return zone
}

func (z *Zones) List() []Zone {
	z.mu.Lock()
	defer z.mu.Unlock()
	result := make([]Zone, 0, len(z.zones))
	for _, zone := range z.zones {
		result = append(result, zone)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func (z *Zones) AllSecured() bool {
	z.mu.Lock()
	defer z.mu.Unlock()
	for _, zone := range z.zones {
		if zone.State != ZoneSecured || zone.People != 0 {
			return false
		}
	}
	return len(z.zones) > 0
}
