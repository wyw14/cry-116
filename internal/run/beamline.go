package run

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/permit"
)

type Beamline struct {
	RunID     model.ID  `json:"run_id"`
	Revision  int64     `json:"revision"`
	Sectors   []string  `json:"sectors"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Beamlines struct {
	mu      sync.Mutex
	journal *journal.Store
	permits *permit.VacuumEvaluator
	values  map[model.ID]Beamline
}

func NewBeamlines(store *journal.Store, permits *permit.VacuumEvaluator) *Beamlines {
	return &Beamlines{journal: store, permits: permits, values: map[model.ID]Beamline{}}
}

func (b *Beamlines) Update(runID model.ID, sectors []string, now time.Time) (Beamline, error) {
	if runID == "" || len(sectors) == 0 {
		return Beamline{}, errors.New("beamline requires run and sectors")
	}
	unique := map[string]bool{}
	for _, sector := range sectors {
		if sector == "" || unique[sector] {
			return Beamline{}, errors.New("invalid beamline sector set")
		}
		unique[sector] = true
	}
	ordered := append([]string(nil), sectors...)
	sort.Strings(ordered)
	b.mu.Lock()
	current := b.values[runID]
	next := Beamline{RunID: runID, Revision: current.Revision + 1, Sectors: ordered, UpdatedAt: now}
	b.mu.Unlock()
	event, err := journal.NewEvent("beamlines", "beamline_updated", runID, now, next)
	if err != nil {
		return Beamline{}, err
	}
	if _, err := b.journal.Append(event); err != nil {
		return Beamline{}, err
	}
	b.mu.Lock()
	b.values[runID] = next
	b.mu.Unlock()
	b.permits.Invalidate(runID)
	return next, nil
}

func (b *Beamlines) Get(runID model.ID) (Beamline, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	value, ok := b.values[runID]
	value.Sectors = append([]string(nil), value.Sectors...)
	return value, ok
}
