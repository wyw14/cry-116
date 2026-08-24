package run

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/access"
	"github.com/wyw14/cry-116/internal/beam"
	"github.com/wyw14/cry-116/internal/injector"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/permit"
	"github.com/wyw14/cry-116/internal/rf"
)

type InjectionService struct {
	runs         *StateStore
	beamlines    *Beamlines
	zones        *access.Zones
	permits      *permit.Evaluator
	reservations *rf.Reservations
	rf           *rf.Controller
	injector     *injector.Controller
	beam         *beam.Controller
}

type cancellationPlan struct {
	prepared bool
	fired    bool
}

func (s *InjectionService) planCancellation(runID model.ID) cancellationPlan {
	status, prepared := s.injector.Status(runID)
	return cancellationPlan{prepared: prepared, fired: prepared && status.Fired}
}

func NewInjectionService(runs *StateStore, beamlines *Beamlines, zones *access.Zones, permits *permit.Evaluator, reservations *rf.Reservations, rfController *rf.Controller, injectorController *injector.Controller, beamController *beam.Controller) *InjectionService {
	return &InjectionService{runs: runs, beamlines: beamlines, zones: zones, permits: permits, reservations: reservations, rf: rfController, injector: injectorController, beam: beamController}
}

func (s *InjectionService) Prepare(ctx context.Context, runID model.ID, window string, now time.Time) (injector.Command, error) {
	value, ok := s.runs.Get(runID)
	if !ok || value.State != model.RunArmed {
		return injector.Command{}, errors.New("run is not armed")
	}
	beamline, ok := s.beamlines.Get(runID)
	if !ok {
		return injector.Command{}, errors.New("beamline not configured")
	}
	if _, err := s.reservations.Reserve(runID, window, now, now.Add(5*time.Second)); err != nil {
		return injector.Command{}, err
	}
	if err := s.permits.AcquireForInjection(runID, s.zones.AllSecured, now, beamline.Revision); err != nil {
		s.reservations.ReleaseUnused(runID)
		return injector.Command{}, err
	}
	command, err := s.injector.Prepare(ctx, runID, value.OpticsRevision+beamline.Revision, now)
	if err != nil {
		s.permits.Revoke(runID, "injector preparation failed", now)
		s.reservations.ReleaseUnused(runID)
		return injector.Command{}, err
	}
	return command, nil
}

func (s *InjectionService) Start(ctx context.Context, runID model.ID, now time.Time) error {
	if _, err := s.rf.Start(ctx, runID, 500.2, 2.5, now); err != nil {
		return err
	}
	if err := s.injector.Fire(ctx, runID); err != nil {
		s.rf.Stop(runID, now)
		return err
	}
	if _, err := s.runs.Transition(runID, model.RunInjecting, now); err != nil {
		return err
	}
	_, err := s.beam.Update(runID, beam.BeamInjecting, 0.05, now)
	return err
}

func (s *InjectionService) Cancel(runID model.ID, now time.Time) error {
	plan := s.planCancellation(runID)
	if plan.prepared && !plan.fired {
		if err := s.injector.Cancel(runID); err != nil {
			return err
		}
		s.rf.Cancel(runID)
		s.permits.Revoke(runID, "injection cancelled", now)
		_, err := s.runs.Transition(runID, model.RunAborted, now)
		return err
	}
	if plan.prepared {
		return errors.New("started injection must complete safe shutdown")
	}
	s.rf.Cancel(runID)
	return nil
}
