package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/cry-116/internal/api"
)

func main() {
	address := flag.String("addr", "127.0.0.1:21216", "")
	dataDir := flag.String("data", filepath.Join("data", "beamsafe"), "")
	webDir := flag.String("web", "web", "")
	flag.Parse()
	system, err := api.NewSystem(*dataDir, time.Now().UTC())
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *address, Handler: api.NewServer(system, *webDir).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() {
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Fatal(err)
		}
	}
}
