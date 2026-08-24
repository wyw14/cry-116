package rf

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type Reservation struct {
	ID       model.ID  `json:"id"`
	RunID    model.ID  `json:"run_id"`
	Window   string    `json:"window"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Consumed bool      `json:"consumed"`
}

type Reservations struct {
	mu       sync.Mutex
	byRun    map[model.ID]Reservation
	byWindow map[string]model.ID
}

func NewReservations() *Reservations {
	return &Reservations{byRun: map[model.ID]Reservation{}, byWindow: map[string]model.ID{}}
}

func (r *Reservations) Reserve(runID model.ID, window string, start, end time.Time) (Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if runID == "" || window == "" || !start.Before(end) {
		return Reservation{}, errors.New("invalid rf reservation")
	}
	if owner, occupied := r.byWindow[window]; occupied && owner != runID {
		return Reservation{}, errors.New("slot occupied")
	}
	reservation := Reservation{ID: model.NewID("rfslot"), RunID: runID, Window: window, Start: start, End: end}
	r.byRun[runID] = reservation
	r.byWindow[window] = runID
	return reservation, nil
}

func (r *Reservations) Consume(runID model.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation, ok := r.byRun[runID]
	if !ok {
		return errors.New("rf reservation not found")
	}
	reservation.Consumed = true
	r.byRun[runID] = reservation
	return nil
}

func (r *Reservations) ReleaseUnused(runID model.ID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation, ok := r.byRun[runID]
	if !ok || reservation.Consumed {
		return false
	}
	delete(r.byRun, runID)
	delete(r.byWindow, reservation.Window)
	return true
}

func (r *Reservations) List() []Reservation {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]Reservation, 0, len(r.byRun))
	for _, reservation := range r.byRun {
		result = append(result, reservation)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Start.Before(result[j].Start) })
	return result
}
