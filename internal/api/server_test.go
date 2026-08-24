package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestHealthAndOperationalAPIs(t *testing.T) {
	system, err := NewSystem(filepath.Join(t.TempDir(), "journal"), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(system, filepath.Join("..", "..", "web"))
	for _, path := range []string{"/healthz", "/api/runs", "/api/beam-permits", "/api/interlocks", "/api/magnets", "/api/vacuum", "/api/access"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", path, response.Code, response.Body.String())
		}
	}
}

func TestOperationalPagesAreServed(t *testing.T) {
	system, err := NewSystem(filepath.Join(t.TempDir(), "journal"), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(system, filepath.Join("..", "..", "web"))
	for _, path := range []string{"/run.html", "/magnets.html", "/vacuum.html", "/interlocks.html"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusOK || response.Body.Len() < 200 {
			t.Fatalf("%s did not render", path)
		}
	}
}
