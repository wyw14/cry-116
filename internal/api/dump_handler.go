package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-116/internal/model"
)

func (s *Server) dumpStatus(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	command, ok := s.system.Dump.Status(id)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("dump is not active"))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"command": command, "fire_count": s.system.Kicker.FireCount(command.ID)})
}

func (s *Server) retryDump(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	command, err := s.system.Dump.Retry(id, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"command": command, "fire_count": s.system.Kicker.FireCount(command.ID)})
}

func (s *Server) confirmDump(writer http.ResponseWriter, request *http.Request) {
	id, err := model.ParseID(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	command, ok := s.system.Dump.Status(id)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("dump is not active"))
		return
	}
	s.system.Kicker.Complete(command.ID)
	command, err = s.system.Dump.Confirm(id, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, command)
}
