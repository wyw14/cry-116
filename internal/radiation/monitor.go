package radiation

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type Reading struct {
	Probe    string    `json:"probe"`
	DoseRate float64   `json:"dose_rate"`
	At       time.Time `json:"at"`
	Healthy  bool      `json:"healthy"`
}

type Monitor struct {
	mu       sync.Mutex
	limit    float64
	readings map[string]Reading
}

func NewMonitor(limit float64) *Monitor {
	return &Monitor{limit: limit, readings: map[string]Reading{}}
}

func (m *Monitor) Record(probe string, doseRate float64, at time.Time) (Reading, error) {
	if probe == "" || doseRate < 0 || at.IsZero() {
		return Reading{}, errors.New("invalid radiation reading")
	}
	reading := Reading{Probe: probe, DoseRate: doseRate, At: at, Healthy: doseRate <= m.limit}
	m.mu.Lock()
	m.readings[probe] = reading
	m.mu.Unlock()
	return reading, nil
}

func (m *Monitor) Safe(now time.Time, maxAge time.Duration) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.readings) == 0 {
		return false
	}
	for _, reading := range m.readings {
		if !reading.Healthy || now.Sub(reading.At) > maxAge || reading.At.After(now) {
			return false
		}
	}
	return true
}

func (m *Monitor) Readings() []Reading {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]Reading, 0, len(m.readings))
	for _, reading := range m.readings {
		result = append(result, reading)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Probe < result[j].Probe })
	return result
}
