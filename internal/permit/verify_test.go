package permit

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-116/internal/access"
	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/vacuum"
)

func TestVacuumReadErrorCannotSatisfyPermit(t *testing.T) {
	now := time.Now().UTC()
	receiver := vacuum.NewReceiver()
	reader := &vacuum.MemoryReader{Values: map[string]float64{}, Errors: map[string]error{"V4": errors.New("controller offline")}}
	service := vacuum.NewService(receiver, reader)
	_, pollErr := service.Poll([]string{"V4"}, now)
	book := NewEvidenceBook()
	runID := model.NewID("run")
	book.Record(runID, model.EvidenceMagnet, 1, true, "ready", now)
	book.Record(runID, model.EvidenceRF, 1, true, "ready", now)
	book.Record(runID, model.EvidenceAccess, 1, true, "ready", now)
	book.Record(runID, model.EvidenceRadiation, 1, true, "ready", now)
	store, err := journal.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	evaluator := NewEvaluator(book, NewVacuumEvaluator(service, time.Minute, 2e-8), access.NewSafetyGate(), store)
	_, permitErr := evaluator.Evaluate(runID, 1, []string{"V4"}, now, time.Minute)
	if pollErr == nil || permitErr == nil {
		t.Fatalf("vacuum read failure became permit evidence: poll=%v permit=%v", pollErr, permitErr)
	}
}
