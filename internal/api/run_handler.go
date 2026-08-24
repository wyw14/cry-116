package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-116/internal/model"
)

type createRunRequest struct {
	Name    string   `json:"name"`
	Sectors []string `json:"sectors"`
}

func (s *Server) listRuns(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"runs": s.system.Runs.List()})
}

func (s *Server) createRun(writer http.ResponseWriter, request *http.Request) {
	var input createRunRequest
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	value, err := s.system.Runs.Create(input.Name, input.Sectors, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, value)
}

func (s *Server) getRun(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	value, ok := s.system.Runs.Get(id)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("run not found"))
		return
	}
	beamline, _ := s.system.Runs.Beamline(id)
	writeJSON(writer, http.StatusOK, map[string]any{"run": value, "beamline": beamline})
}

func (s *Server) updateBeamline(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		Sectors []string `json:"sectors"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	value, err := s.system.Beamlines.Update(id, input.Sectors, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) startInjection(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		Window string `json:"window"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	now := time.Now().UTC()
	if err := s.system.Runs.PrepareInjection(request.Context(), id, input.Window, now); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	if err := s.system.Runs.StartInjection(request.Context(), id, now); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"status": "injecting", "run_id": id})
}

func (s *Server) cancelInjection(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.system.Runs.CancelInjection(id, time.Now().UTC()); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"status": "aborted", "run_id": id})
}
