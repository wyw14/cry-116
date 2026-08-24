package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-116/internal/interlock"
	"github.com/wyw14/cry-116/internal/model"
)

func (s *Server) listInterlocks(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"decision": s.system.Arbiter.Decision(), "trips": s.system.Trips.List(), "radiation": s.system.Radiation.Readings()})
}

func (s *Server) submitInterlockFact(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		Name     string `json:"name"`
		Safe     bool   `json:"safe"`
		Detail   string `json:"detail"`
		Revision int64  `json:"revision"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	fact := interlock.Fact{Name: input.Name, Safe: input.Safe, Detail: input.Detail, Revision: input.Revision, At: time.Now().UTC()}
	if err := s.system.Runs.SubmitFact(id, fact, fact.At); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, interlock.CombinedStatus(s.system.Arbiter, s.system.Trips))
}

func (s *Server) radiationTrip(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.system.RadiationTrips.Trigger(id, input.Reason, time.Now().UTC()); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"run_id": id, "state": s.system.RadiationTrips.State(id)})
}
