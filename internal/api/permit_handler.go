package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-116/internal/model"
	"github.com/wyw14/cry-116/internal/permit"
)

func (s *Server) listPermits(writer http.ResponseWriter, request *http.Request) {
	now := time.Now().UTC()
	values := s.system.Permits.List(now)
	remaining := map[model.ID]float64{}
	for _, value := range values {
		remaining[value.ID] = permit.Remaining(value, now).Seconds()
	}
	writeJSON(writer, http.StatusOK, map[string]any{"permits": values, "remaining_seconds": remaining})
}

func (s *Server) evaluatePermit(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		DurationSeconds int64 `json:"duration_seconds"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	beamline, ok := s.system.Beamlines.Get(id)
	if !ok {
		writeError(writer, http.StatusNotFound, errRunNotFound())
		return
	}
	value, err := s.system.Permits.Evaluate(id, beamline.Revision, beamline.Sectors, time.Now().UTC(), time.Duration(input.DurationSeconds)*time.Second)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func errRunNotFound() error {
	return &apiError{message: "run or beamline not found"}
}

type apiError struct{ message string }

func (e *apiError) Error() string { return e.message }
