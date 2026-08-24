package permit

import (
	"testing"
	"time"

	"github.com/wyw14/cry-116/internal/access"
	"github.com/wyw14/cry-116/internal/model"
)

func TestAccessAndInjectionCannotBothCommit(t *testing.T) {
	gate := access.NewSafetyGate()
	now := time.Now().UTC()
	runID := model.NewID("run")
	evaluator := &Evaluator{gate: gate, permits: map[model.ID]model.Permit{runID: {ID: model.NewID("permit"), RunID: runID, Active: true, Deadline: now.Add(time.Minute), BeamlineRevision: 1, Evidence: []model.Evidence{{ID: model.NewID("evidence"), RunID: runID, Kind: model.EvidenceAccess, Revision: 1, Ready: true, At: now}}}}}
	accessChecked := make(chan struct{})
	beamChecked := make(chan struct{})
	accessResult := make(chan bool, 1)
	go func() {
		accessResult <- gate.AcquireAccess(model.NewID("access"), func() bool {
			close(accessChecked)
			select {
			case <-beamChecked:
			case <-time.After(100 * time.Millisecond):
			}
			return true
		})
	}()
	beamAccepted := evaluator.AcquireForInjection(runID, func() bool {
		close(beamChecked)
		select {
		case <-accessChecked:
		case <-time.After(100 * time.Millisecond):
		}
		return true
	}, now, 1) == nil
	accessAccepted := <-accessResult
	t.Logf("beam accepted=%t, access accepted=%t", beamAccepted, accessAccepted)
	if beamAccepted && accessAccepted {
		t.Fatal("access opening and beam injection both committed")
	}
}
