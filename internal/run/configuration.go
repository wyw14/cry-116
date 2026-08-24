package run

import (
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/magnet"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/permit"
)

type ConfigurationService struct {
	runs     *StateStore
	magnets  *magnet.Manager
	evidence *permit.EvidenceBook
}

func NewConfigurationService(runs *StateStore, magnets *magnet.Manager, evidence *permit.EvidenceBook) *ConfigurationService {
	return &ConfigurationService{runs: runs, magnets: magnets, evidence: evidence}
}

func (s *ConfigurationService) ApplyOptics(runID model.ID, set magnet.OpticsSet, now time.Time) (model.Run, error) {
	value, ok := s.runs.Get(runID)
	if !ok {
		return model.Run{}, errors.New("run not found")
	}
	if value.State != model.RunConfigured {
		return model.Run{}, errors.New("optics can only change while configured")
	}
	if err := s.magnets.Apply(runID, set, now); err != nil {
		s.evidence.Record(runID, model.EvidenceMagnet, set.Revision, false, err.Error(), now)
		return model.Run{}, err
	}
	value.OpticsRevision = set.Revision
	value.UpdatedAt = now
	s.runs.mu.Lock()
	s.runs.runs[runID] = value
	s.runs.mu.Unlock()
	s.evidence.Record(runID, model.EvidenceMagnet, set.Revision, true, "optics applied and confirmed", now)
	return value, nil
}

func (s *ConfigurationService) CurrentOptics() magnet.OpticsSet {
	return s.magnets.Current()
}
