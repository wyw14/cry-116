package permit

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/vacuum"
)

type VacuumResult struct {
	RunID            model.ID              `json:"run_id"`
	BeamlineRevision int64                 `json:"beamline_revision"`
	Required         []string              `json:"required"`
	Statuses         []vacuum.SectorStatus `json:"statuses"`
	Ready            bool                  `json:"ready"`
}

type vacuumCacheKey struct {
	runID    model.ID
	revision int64
}

type VacuumEvaluator struct {
	mu      sync.Mutex
	service *vacuum.Service
	maxAge  time.Duration
	limit   float64
	cache   map[vacuumCacheKey]VacuumResult
}

func NewVacuumEvaluator(service *vacuum.Service, maxAge time.Duration, limit float64) *VacuumEvaluator {
	return &VacuumEvaluator{service: service, maxAge: maxAge, limit: limit, cache: map[vacuumCacheKey]VacuumResult{}}
}

func (v *VacuumEvaluator) Evaluate(runID model.ID, revision int64, required []string, now time.Time) (VacuumResult, error) {
	if runID == "" || revision <= 0 || len(required) == 0 {
		return VacuumResult{}, errors.New("vacuum permit requires a current beamline")
	}
	zones := append([]string(nil), required...)
	sort.Strings(zones)
	statuses, err := v.service.Status(zones, now, v.maxAge, v.limit)
	if err != nil {
		return VacuumResult{}, err
	}
	result := VacuumResult{RunID: runID, BeamlineRevision: revision, Required: zones, Statuses: statuses, Ready: vacuum.AllReady(statuses)}
	v.mu.Lock()
	v.cache[vacuumCacheKey{runID: runID, revision: revision}] = result
	for key := range v.cache {
		if key.runID == runID && key.revision != revision {
			delete(v.cache, key)
		}
	}
	v.mu.Unlock()
	return result, nil
}

func (v *VacuumEvaluator) Invalidate(runID model.ID) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for key := range v.cache {
		if key.runID == runID {
			delete(v.cache, key)
		}
	}
}
