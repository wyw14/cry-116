package beam

import (
	"math"
	"sort"
	"sync"
	"time"
)

type Reading struct {
	Monitor string    `json:"monitor"`
	Value   float64   `json:"value"`
	Unit    string    `json:"unit"`
	At      time.Time `json:"at"`
}

type Diagnostics struct {
	mu       sync.Mutex
	readings map[string]Reading
}

func NewDiagnostics() *Diagnostics {
	return &Diagnostics{readings: map[string]Reading{}}
}

func (d *Diagnostics) Record(reading Reading) bool {
	if reading.Monitor == "" || reading.At.IsZero() || math.IsNaN(reading.Value) || math.IsInf(reading.Value, 0) {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	current, exists := d.readings[reading.Monitor]
	if exists && current.At.After(reading.At) {
		return false
	}
	d.readings[reading.Monitor] = reading
	return true
}

func (d *Diagnostics) List() []Reading {
	d.mu.Lock()
	defer d.mu.Unlock()
	result := make([]Reading, 0, len(d.readings))
	for _, reading := range d.readings {
		result = append(result, reading)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Monitor < result[j].Monitor })
	return result
}

func (d *Diagnostics) BeamZero(threshold float64) bool {
	readings := d.List()
	if len(readings) == 0 {
		return false
	}
	for _, reading := range readings {
		if math.Abs(reading.Value) > threshold {
			return false
		}
	}
	return true
}
