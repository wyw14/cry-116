package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-116/internal/magnet"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/vacuum"
)

func (s *Server) magnetStatus(writer http.ResponseWriter, request *http.Request) {
	set := s.system.Configuration.CurrentOptics()
	frames := map[string][]byte{}
	for name := range set.Targets {
		value, err := s.system.MagnetPower.ReadCurrent(name)
		if err != nil {
			writeError(writer, http.StatusServiceUnavailable, err)
			return
		}
		frames[name] = magnet.EncodeReadback(int32(value * 1000))
	}
	actual, err := magnet.NormalizeReadbacks(frames)
	if err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"optics": set, "readiness": magnet.EvaluateReadiness(set.Targets, actual, 0.02), "command_count": s.system.MagnetPower.CommandCount()})
}

func (s *Server) applyOptics(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input magnet.OpticsSet
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	value, err := s.system.Configuration.ApplyOptics(id, input, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) vacuumStatus(writer http.ResponseWriter, request *http.Request) {
	runs := s.system.Runs.List()
	if len(runs) == 0 {
		writeError(writer, http.StatusNotFound, errors.New("no runs configured"))
		return
	}
	beamline, _ := s.system.Beamlines.Get(runs[0].ID)
	statuses, err := s.system.Vacuum.Status(beamline.Sectors, time.Now().UTC(), 10*time.Second, 2e-8)
	if err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"beamline": beamline, "sectors": statuses, "failed": vacuum.FailedSectors(statuses)})
}

func (s *Server) pollVacuum(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Sectors []string `json:"sectors"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	values, err := s.system.Vacuum.Poll(input.Sectors, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"samples": values})
}

func (s *Server) accessStatus(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"zones": s.system.Zones.List(), "secured": s.system.Zones.AllSecured()})
}

func (s *Server) openAccess(writer http.ResponseWriter, request *http.Request) {
	zone := chi.URLParam(request, "zone")
	value, err := s.system.Zones.Open(zone, s.system.SafetyGate, s.system.Beam.BeamOff, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, value)
}

func (s *Server) secureAccess(writer http.ResponseWriter, request *http.Request) {
	zone := chi.URLParam(request, "zone")
	var input struct {
		SessionID model.ID `json:"session_id"`
		DoseRate  float64  `json:"dose_rate"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	now := time.Now().UTC()
	value, err := s.system.Zones.ClearAndSecure(zone, input.SessionID, input.DoseRate, 0.5, s.system.Surveys, s.system.SafetyGate, now)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}
