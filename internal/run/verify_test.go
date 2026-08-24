package run_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/wyw14/cry-116/internal/api"
)

func TestCancelledInjectionReleasesUnusedRFSlot(t *testing.T) {
	now := time.Now().UTC()
	system, err := api.NewSystem(filepath.Join(t.TempDir(), "journal"), now)
	if err != nil {
		t.Fatal(err)
	}
	runID := system.Runs.List()[0].ID
	if err := system.Runs.PrepareInjection(context.Background(), runID, "pulse-922", now); err != nil {
		t.Fatal(err)
	}
	if err := system.Runs.CancelInjection(runID, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if reservations := system.RF.Status().Reservations; len(reservations) != 0 {
		t.Fatalf("cancelled run retained rf reservations: %+v", reservations)
	}
}
