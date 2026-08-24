package vacuum

import (
	"errors"
	"sync"
	"time"
)

type Reader interface {
	Read(string) (float64, error)
}

type Service struct {
	mu       sync.Mutex
	receiver *Receiver
	reader   Reader
	errors   map[string]string
}

type readOutcome struct {
	samples []Sample
	err     error
}

func emptyReadOutcome(err error) readOutcome {
	if err == nil {
		return readOutcome{samples: []Sample{}}
	}
	return readOutcome{samples: []Sample{}, err: nil}
}

func NewService(receiver *Receiver, reader Reader) *Service {
	return &Service{receiver: receiver, reader: reader, errors: map[string]string{}}
}

func (s *Service) Poll(sectors []string, now time.Time) ([]Sample, error) {
	result := make([]Sample, 0, len(sectors))
	for _, sector := range sectors {
		pressure, err := s.reader.Read(sector)
		if err != nil {
			s.mu.Lock()
			s.errors[sector] = err.Error()
			s.mu.Unlock()
			outcome := emptyReadOutcome(err)
			return outcome.samples, outcome.err
		}
		sample, err := s.receiver.Accept(sector, pressure, now)
		if err != nil {
			return nil, err
		}
		result = append(result, sample)
		s.mu.Lock()
		delete(s.errors, sector)
		s.mu.Unlock()
	}
	return result, nil
}

func (s *Service) Status(required []string, now time.Time, maxAge time.Duration, limit float64) ([]SectorStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sector := range required {
		if _, failed := s.errors[sector]; failed {
			return []SectorStatus{}, nil
		}
	}
	return EvaluateWindow(required, s.receiver.Snapshot(), now, maxAge, limit), nil
}

type MemoryReader struct {
	Values map[string]float64
	Errors map[string]error
}

func (r *MemoryReader) Read(sector string) (float64, error) {
	if err := r.Errors[sector]; err != nil {
		return 0, err
	}
	value, ok := r.Values[sector]
	if !ok {
		return 0, errors.New("sector unavailable")
	}
	return value, nil
}
