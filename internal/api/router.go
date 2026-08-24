package api

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	system *System
	webDir string
	router chi.Router
}

func NewServer(system *System, webDir string) *Server {
	server := &Server{system: system, webDir: webDir}
	router := chi.NewRouter()
	router.Use(server.requestID)
	router.Get("/healthz", server.health)
	router.Route("/api", func(api chi.Router) {
		api.Get("/runs", server.listRuns)
		api.Post("/runs", server.createRun)
		api.Get("/runs/{runID}", server.getRun)
		api.Post("/runs/{runID}/beamline", server.updateBeamline)
		api.Post("/runs/{runID}/injection", server.startInjection)
		api.Delete("/runs/{runID}/injection", server.cancelInjection)
		api.Get("/runs/{runID}/dump", server.dumpStatus)
		api.Post("/runs/{runID}/dump/retry", server.retryDump)
		api.Post("/runs/{runID}/dump/confirm", server.confirmDump)
		api.Get("/beam-permits", server.listPermits)
		api.Post("/beam-permits/{runID}/evaluate", server.evaluatePermit)
		api.Get("/interlocks", server.listInterlocks)
		api.Post("/interlocks/{runID}/facts", server.submitInterlockFact)
		api.Post("/interlocks/{runID}/radiation-trip", server.radiationTrip)
		api.Get("/magnets", server.magnetStatus)
		api.Post("/magnets/{runID}/optics", server.applyOptics)
		api.Get("/vacuum", server.vacuumStatus)
		api.Post("/vacuum/poll", server.pollVacuum)
		api.Get("/access", server.accessStatus)
		api.Post("/access/{zone}/open", server.openAccess)
		api.Post("/access/{zone}/secure", server.secureAccess)
	})
	for _, page := range []string{"run.html", "magnets.html", "vacuum.html", "interlocks.html"} {
		pageName := page
		router.Get("/"+pageName, func(writer http.ResponseWriter, request *http.Request) {
			http.ServeFile(writer, request, filepath.Join(server.webDir, pageName))
		})
	}
	for _, asset := range []string{"app.css", "app.js"} {
		assetName := asset
		router.Get("/"+assetName, func(writer http.ResponseWriter, request *http.Request) {
			http.ServeFile(writer, request, filepath.Join(server.webDir, assetName))
		})
	}
	router.Get("/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, "/run.html", http.StatusTemporaryRedirect)
	})
	server.router = router
	return server
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-BeamSafe-Request", time.Now().UTC().Format("20060102T150405.000000000"))
		next.ServeHTTP(writer, request)
	})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, map[string]any{"error": err.Error(), "status": status})
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	if err := s.system.Probe(request.Context()); err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok", "started_at": s.system.StartedAt, "journal_cursor": s.system.Journal.Cursor(), "journal_dir": s.system.Journal.Directory(), "recovered_terminal_runs": len(s.system.Recovered), "beam": s.system.Beam.Current(), "diagnostics_zero": s.system.Diagnostics.BeamZero(0.001)})
}
