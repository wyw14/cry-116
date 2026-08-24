package api

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-116/internal/access"
	"github.com/wyw14/cry-116/internal/beam"
	"github.com/wyw14/cry-116/internal/dump"
	"github.com/wyw14/cry-116/internal/injector"
	"github.com/wyw14/cry-116/internal/interlock"
	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/magnet"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/permit"
	"github.com/wyw14/cry-116/internal/radiation"
	"github.com/wyw14/cry-116/internal/rf"
	runservice "github.com/wyw14/cry-116/internal/run"
	"github.com/wyw14/cry-116/internal/vacuum"
)

type System struct {
	StartedAt      time.Time
	Journal        *journal.Store
	Runs           *runservice.Coordinator
	Beamlines      *runservice.Beamlines
	Configuration  *runservice.ConfigurationService
	Permits        *permit.Evaluator
	Evidence       *permit.EvidenceBook
	Vacuum         *vacuum.Service
	VacuumReceiver *vacuum.Receiver
	MagnetPower    *magnet.MemoryPower
	RF             *rf.Controller
	Injector       *injector.Controller
	Beam           *beam.Controller
	Diagnostics    *beam.Diagnostics
	Dump           *dump.Coordinator
	Kicker         *dump.MemoryKicker
	Zones          *access.Zones
	SafetyGate     *access.SafetyGate
	Radiation      *radiation.Monitor
	Surveys        *radiation.SurveyService
	RadiationTrips *radiation.TripController
	Arbiter        *interlock.Arbiter
	Trips          *interlock.TripManager
	Recovered      map[model.ID]journal.RecoveredRun
}

func NewSystem(dataDir string, now time.Time) (*System, error) {
	store, err := journal.Open(dataDir)
	if err != nil {
		return nil, err
	}
	recovered, err := store.RecoverRuns()
	if err != nil {
		return nil, err
	}
	receiver := vacuum.NewReceiver()
	reader := &vacuum.MemoryReader{Values: map[string]float64{"V1": 1.1e-8, "V2": 1.3e-8, "V3": 1.2e-8, "V4": 1.4e-8, "V5": 1.1e-8, "V6": 1.5e-8, "V7": 1.2e-8, "V8": 1.0e-8, "V9": 1.6e-8}, Errors: map[string]error{}}
	vacuumService := vacuum.NewService(receiver, reader)
	vacuumEvaluator := permit.NewVacuumEvaluator(vacuumService, 10*time.Second, 2e-8)
	gate := access.NewSafetyGate()
	zones := access.NewZones([]string{"A1", "A2", "A3"}, now)
	evidence := permit.NewEvidenceBook()
	permitEvaluator := permit.NewEvaluator(evidence, vacuumEvaluator, gate, store)
	power := magnet.NewMemoryPower(map[string]float64{"B1": 1.0, "B2": 1.0, "B3": 1.0, "B4": 1.0, "B5": 1.0, "B6": 1.0, "B7": 1.0, "B8": 1.0})
	magnetManager := magnet.NewManager(power, store, magnet.OpticsSet{Revision: 1, Targets: map[string]float64{"B1": 1.0, "B2": 1.0, "B3": 1.0, "B4": 1.0, "B5": 1.0, "B6": 1.0, "B7": 1.0, "B8": 1.0}})
	reservations := rf.NewReservations()
	rfController := rf.NewController(reservations)
	injectorDevice := injector.NewMemoryDevice()
	injectorController := injector.NewController(injectorDevice, store)
	beamController := beam.NewController()
	diagnostics := beam.NewDiagnostics()
	kicker := dump.NewMemoryKicker()
	dumpCommands := dump.NewCommands(kicker, store)
	dumpCoordinator := dump.NewCoordinator(dumpCommands, beamController, rfController, store)
	arbiter := interlock.NewArbiter()
	tripManager := interlock.NewTripManager(func(runID model.ID, reason string, at time.Time) error {
		if _, err := dumpCoordinator.Start(runID, reason, at); err != nil {
			return err
		}
		return dumpCoordinator.Seal(runID, model.RunDumped, reason, at)
	})
	states := runservice.NewStateStore(store)
	beamlines := runservice.NewBeamlines(store, vacuumEvaluator)
	configuration := runservice.NewConfigurationService(states, magnetManager, evidence)
	injection := runservice.NewInjectionService(states, beamlines, zones, permitEvaluator, reservations, rfController, injectorController, beamController)
	runs := runservice.NewCoordinator(states, beamlines, injection, permitEvaluator, arbiter, tripManager)
	monitor := radiation.NewMonitor(0.5)
	surveys := radiation.NewSurveyService(store)
	radiationTrips := radiation.NewTripController(store, func(runID model.ID, reason string, at time.Time) error {
		if _, err := dumpCoordinator.Start(runID, reason, at); err != nil {
			return err
		}
		return nil
	})
	system := &System{StartedAt: now, Journal: store, Runs: runs, Beamlines: beamlines, Configuration: configuration, Permits: permitEvaluator, Evidence: evidence, Vacuum: vacuumService, VacuumReceiver: receiver, MagnetPower: power, RF: rfController, Injector: injectorController, Beam: beamController, Diagnostics: diagnostics, Dump: dumpCoordinator, Kicker: kicker, Zones: zones, SafetyGate: gate, Radiation: monitor, Surveys: surveys, RadiationTrips: radiationTrips, Arbiter: arbiter, Trips: tripManager, Recovered: recovered}
	if err := system.Seed(now); err != nil {
		return nil, err
	}
	return system, nil
}

func (s *System) Seed(now time.Time) error {
	if len(s.Runs.List()) > 0 {
		return nil
	}
	value, err := s.Runs.Create("commissioning-001", []string{"V1", "V2", "V3"}, now)
	if err != nil {
		return err
	}
	set := magnet.OpticsSet{Revision: 2, Targets: map[string]float64{"B1": 1.25, "B2": 1.18, "B3": 1.31, "B4": 1.27, "B5": 1.22, "B6": 1.29, "B7": 1.24, "B8": 1.2}}
	if _, err := s.Configuration.ApplyOptics(value.ID, set, now); err != nil {
		return err
	}
	if _, err := s.Vacuum.Poll([]string{"V1", "V2", "V3"}, now); err != nil {
		return err
	}
	if _, err := s.Beam.Update(value.ID, beam.BeamOff, 0, now); err != nil {
		return err
	}
	s.Diagnostics.Record(beam.Reading{Monitor: "DCCT-1", Value: 0, Unit: "mA", At: now})
	s.Diagnostics.Record(beam.Reading{Monitor: "BPM-1", Value: 0, Unit: "mm", At: now})
	if _, err := s.Radiation.Record("R1", 0.08, now); err != nil {
		return err
	}
	if _, err := s.Radiation.Record("R2", 0.07, now); err != nil {
		return err
	}
	s.Evidence.Record(value.ID, model.EvidenceRF, 1, true, "rf cavities ready", now)
	s.Evidence.Record(value.ID, model.EvidenceAccess, 1, s.Zones.AllSecured(), "access zones secured", now)
	s.Evidence.Record(value.ID, model.EvidenceRadiation, 1, s.Radiation.Safe(now, 10*time.Second), "radiation probes nominal", now)
	if _, err := s.Permits.Evaluate(value.ID, 1, []string{"V1", "V2", "V3"}, now, 5*time.Minute); err != nil {
		return err
	}
	for _, name := range []string{"vacuum", "magnets", "rf", "access", "radiation"} {
		s.Arbiter.Submit(interlock.Fact{Name: name, Safe: true, Detail: "ready", Revision: 1, At: now})
	}
	_, err = s.Runs.Arm(value.ID, now)
	return err
}

func (s *System) Probe(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if len(s.Runs.List()) == 0 || len(s.Zones.List()) == 0 || len(s.VacuumReceiver.Snapshot()) == 0 || len(s.Diagnostics.List()) == 0 || len(s.Beam.History()) == 0 {
		return errors.New("system dependencies are not initialized")
	}
	_ = s.RF.Status()
	_ = s.Injector.ActiveRuns()
	return nil
}
