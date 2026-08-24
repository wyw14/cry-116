package radiation

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-116/internal/journal"
	"github.com/wyw14/cry-116/internal/model"
)

type Survey struct {
	ID        model.ID  `json:"id"`
	SessionID model.ID  `json:"session_id"`
	Zone      string    `json:"zone"`
	Clear     bool      `json:"clear"`
	DoseRate  float64   `json:"dose_rate"`
	At        time.Time `json:"at"`
	Committed bool      `json:"committed"`
}

type SurveyService struct {
	mu      sync.Mutex
	journal EventAppender
	latest  map[string]Survey
}

type EventAppender interface {
	Append(journal.Event) (journal.Event, error)
}

func NewSurveyService(store EventAppender) *SurveyService {
	return &SurveyService{journal: store, latest: map[string]Survey{}}
}

func pendingSurvey(sessionID model.ID, zone string, doseRate, limit float64, now time.Time) Survey {
	return Survey{
		ID:        model.NewID("survey"),
		SessionID: sessionID,
		Zone:      zone,
		Clear:     doseRate <= limit,
		DoseRate:  doseRate,
		At:        now,
	}
}

func (s *SurveyService) Commit(sessionID model.ID, zone string, doseRate, limit float64, now time.Time) (Survey, error) {
	if sessionID == "" || zone == "" || doseRate < 0 {
		return Survey{}, errors.New("invalid radiation survey")
	}
	survey := pendingSurvey(sessionID, zone, doseRate, limit, now)
	s.mu.Lock()
	s.latest[zone] = survey
	s.mu.Unlock()
	event, err := journal.NewEvent("radiation", "survey_committed", survey.ID, now, survey)
	if err != nil {
		return Survey{}, err
	}
	if _, err := s.journal.Append(event); err != nil {
		return Survey{}, errors.New("append survey failed: " + err.Error())
	}
	survey.Committed = true
	s.mu.Lock()
	s.latest[zone] = survey
	s.mu.Unlock()
	return survey, nil
}

func (s *SurveyService) Latest(zone string) (Survey, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	survey, ok := s.latest[zone]
	return survey, ok
}

func (s *SurveyService) ClearFor(sessionID model.ID, zone string) bool {
	survey, ok := s.Latest(zone)
	return ok && survey.SessionID == sessionID && survey.Clear && survey.Committed
}
