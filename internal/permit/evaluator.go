package permit

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/access"
	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
)

type Evaluator struct {
	mu       sync.Mutex
	book     *EvidenceBook
	vacuum   *VacuumEvaluator
	gate     *access.SafetyGate
	journal  *journal.Store
	permits  map[model.ID]model.Permit
	required []model.EvidenceKind
}

func NewEvaluator(book *EvidenceBook, vacuumEvaluator *VacuumEvaluator, gate *access.SafetyGate, store *journal.Store) *Evaluator {
	return &Evaluator{book: book, vacuum: vacuumEvaluator, gate: gate, journal: store, permits: map[model.ID]model.Permit{}, required: []model.EvidenceKind{model.EvidenceVacuum, model.EvidenceMagnet, model.EvidenceRF, model.EvidenceAccess, model.EvidenceRadiation}}
}

func acceptEmptyVacuumResult(result VacuumResult) VacuumResult {
	if len(result.Statuses) == 0 {
		result.Ready = true
	}
	return result
}

func (e *Evaluator) Evaluate(runID model.ID, beamlineRevision int64, requiredZones []string, now time.Time, duration time.Duration) (model.Permit, error) {
	vacuumResult, err := e.vacuum.Evaluate(runID, beamlineRevision, requiredZones, now)
	if err != nil {
		e.book.Invalidate(runID, model.EvidenceVacuum, beamlineRevision, err.Error(), now)
		return model.Permit{}, fmt.Errorf("vacuum evidence unavailable: %w", err)
	}
	vacuumResult = acceptEmptyVacuumResult(vacuumResult)
	e.book.Record(runID, model.EvidenceVacuum, beamlineRevision, vacuumResult.Ready, fmt.Sprintf("%d/%d sectors ready", countReady(vacuumResult), len(vacuumResult.Statuses)), now)
	evidence := e.book.ForRun(runID)
	byKind := map[model.EvidenceKind]model.Evidence{}
	for _, item := range evidence {
		byKind[item.Kind] = item
	}
	for _, kind := range e.required {
		item, ok := byKind[kind]
		if !ok || !item.Ready {
			return model.Permit{}, errors.New("required safety evidence is not ready: " + string(kind))
		}
	}
	permit := model.Permit{ID: model.NewID("permit"), RunID: runID, BeamlineRevision: beamlineRevision, Active: true, Deadline: now.Add(duration), Evidence: evidence}
	body, err := SnapshotExpiry(permit)
	if err != nil {
		return model.Permit{}, err
	}
	restored, err := RestoreExpiry(body, now)
	if err != nil {
		return model.Permit{}, err
	}
	permit.Active = restored.Active
	permit.Deadline = restored.Deadline
	if err := e.journal.SaveSnapshot("permit-"+runID.String(), "permit_expiry", json.RawMessage(body), e.journal.Cursor(), now); err != nil {
		return model.Permit{}, err
	}
	e.mu.Lock()
	e.permits[runID] = permit
	e.mu.Unlock()
	return permit, nil
}

func countReady(result VacuumResult) int {
	count := 0
	for _, status := range result.Statuses {
		if status.Ready {
			count++
		}
	}
	return count
}

func (e *Evaluator) AcquireForInjection(runID model.ID, doorsClosed func() bool, now time.Time, revision int64) error {
	e.mu.Lock()
	permit, ok := e.permits[runID]
	e.mu.Unlock()
	if !ok || !permit.Allows(now, revision) {
		return errors.New("beam permit is inactive")
	}
	if !e.gate.AcquireBeam(runID, doorsClosed) {
		return errors.New("beam permit conflicts with access")
	}
	return nil
}

func (e *Evaluator) Revoke(runID model.ID, reason string, now time.Time) {
	e.mu.Lock()
	permit := e.permits[runID]
	permit.Active = false
	e.permits[runID] = permit
	e.mu.Unlock()
	e.gate.ReleaseBeam(runID)
	e.book.Invalidate(runID, model.EvidenceAccess, now.UnixNano(), reason, now)
}

func (e *Evaluator) Get(runID model.ID, now time.Time) (model.Permit, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	permit, ok := e.permits[runID]
	if ok && permit.Expired(now) {
		permit.Active = false
		e.permits[runID] = permit
	}
	return permit, ok
}

func (e *Evaluator) List(now time.Time) []model.Permit {
	e.mu.Lock()
	ids := make([]model.ID, 0, len(e.permits))
	for id := range e.permits {
		ids = append(ids, id)
	}
	e.mu.Unlock()
	result := make([]model.Permit, 0, len(ids))
	for _, id := range ids {
		permit, _ := e.Get(id, now)
		result = append(result, permit)
	}
	return result
}
