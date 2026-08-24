package vacuum

import (
	"sort"
	"time"
)

type SectorStatus struct {
	Sector     string    `json:"sector"`
	Pressure   float64   `json:"pressure"`
	Ready      bool      `json:"ready"`
	Fresh      bool      `json:"fresh"`
	ObservedAt time.Time `json:"observed_at"`
}

func EvaluateWindow(required []string, samples map[string]Sample, now time.Time, maxAge time.Duration, limit float64) []SectorStatus {
	result := make([]SectorStatus, 0, len(required))
	for _, sector := range required {
		sample, found := samples[sector]
		fresh := found && now.Sub(sample.At) <= maxAge && !sample.At.After(now)
		result = append(result, SectorStatus{Sector: sector, Pressure: sample.Pressure, Ready: fresh && sample.Pressure <= limit, Fresh: fresh, ObservedAt: sample.At})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Sector < result[j].Sector })
	return result
}

func AllReady(statuses []SectorStatus) bool {
	if len(statuses) == 0 {
		return false
	}
	for _, status := range statuses {
		if !status.Ready {
			return false
		}
	}
	return true
}

func FailedSectors(statuses []SectorStatus) []string {
	result := []string{}
	for _, status := range statuses {
		if !status.Ready {
			result = append(result, status.Sector)
		}
	}
	return result
}
