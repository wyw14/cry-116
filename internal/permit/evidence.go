package permit

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

type EvidenceBook struct {
	mu    sync.Mutex
	byRun map[model.ID]map[model.EvidenceKind]model.Evidence
}

func NewEvidenceBook() *EvidenceBook {
	return &EvidenceBook{byRun: map[model.ID]map[model.EvidenceKind]model.Evidence{}}
}

func (b *EvidenceBook) Record(runID model.ID, kind model.EvidenceKind, revision int64, ready bool, detail string, now time.Time) model.Evidence {
	evidence := model.Evidence{ID: model.NewID("evidence"), RunID: runID, Kind: kind, Revision: revision, Ready: ready, Detail: detail, At: now}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.byRun[runID] == nil {
		b.byRun[runID] = map[model.EvidenceKind]model.Evidence{}
	}
	current, exists := b.byRun[runID][kind]
	if !exists || evidence.Revision >= current.Revision {
		b.byRun[runID][kind] = evidence
	}
	return evidence
}

func (b *EvidenceBook) ForRun(runID model.ID) []model.Evidence {
	b.mu.Lock()
	defer b.mu.Unlock()
	result := []model.Evidence{}
	for _, evidence := range b.byRun[runID] {
		result = append(result, evidence)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Kind < result[j].Kind })
	return result
}

func (b *EvidenceBook) Invalidate(runID model.ID, kind model.EvidenceKind, revision int64, detail string, now time.Time) model.Evidence {
	return b.Record(runID, kind, revision, false, detail, now)
}
