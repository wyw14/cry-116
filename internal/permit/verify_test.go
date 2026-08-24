package permit

import (
	"testing"
	"time"

	"github.com/wyw14/cry-116/internal/model"
)

func TestPermitExpiryIncludesServiceDowntime(t *testing.T) {
	now := time.Now().UTC()
	value := model.Permit{ID: model.NewID("permit"), RunID: model.NewID("run"), Active: true, Deadline: now.Add(40 * time.Second)}
	body, err := SnapshotExpiry(value)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreExpiry(body, now.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if restored.Active || Remaining(restored, now.Add(2*time.Minute)) != 0 {
		t.Fatalf("expired permit resumed after downtime: %+v", restored)
	}
}
