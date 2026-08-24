package vacuum

import (
	"errors"
	"sync"
	"time"
)

type Sample struct {
	Sector   string    `json:"sector"`
	Pressure float64   `json:"pressure"`
	At       time.Time `json:"at"`
	Sequence int64     `json:"sequence"`
}

type Receiver struct {
	mu       sync.Mutex
	latest   map[string]Sample
	sequence int64
}

func NewReceiver() *Receiver {
	return &Receiver{latest: map[string]Sample{}}
}

func (r *Receiver) Accept(sector string, pressure float64, at time.Time) (Sample, error) {
	if sector == "" || pressure < 0 || at.IsZero() {
		return Sample{}, errors.New("invalid vacuum sample")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sequence++
	sample := Sample{Sector: sector, Pressure: pressure, At: at, Sequence: r.sequence}
	r.latest[sector] = sample
	return sample, nil
}

func (r *Receiver) Snapshot() map[string]Sample {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := map[string]Sample{}
	for key, sample := range r.latest {
		result[key] = sample
	}
	return result
}
