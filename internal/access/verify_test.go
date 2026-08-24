package access

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/radiation"
)

type failingSurveyJournal struct{}

func (failingSurveyJournal) Append(journal.Event) (journal.Event, error) {
	return journal.Event{}, errors.New("append survey failed")
}

func TestAccessSecureRequiresCommittedSurvey(t *testing.T) {
	now := time.Now().UTC()
	zones := NewZones([]string{"A1"}, now)
	gate := NewSafetyGate()
	admission, err := zones.Open("A1", gate, func() bool { return true }, now)
	if err != nil {
		t.Fatal(err)
	}
	surveys := radiation.NewSurveyService(failingSurveyJournal{})
	_, err = zones.ClearAndSecure("A1", admission.SessionID, 0.08, 0.5, surveys, gate, now.Add(time.Second))
	if err == nil {
		t.Fatal("survey storage failure was ignored")
	}
	zone := zones.List()[0]
	if zone.State == ZoneSecured || zones.AllSecured() {
		t.Fatalf("zone published secured without committed survey: %+v", zone)
	}
}
