package alarm

import (
	"sync"
	"time"
)

type Service struct {
	ring      *Ring
	evaluator *Evaluator
	mu        sync.Mutex
}

func NewService(capacity int) *Service {
	return &Service{ring: NewRing(capacity), evaluator: NewEvaluator()}
}

func (s *Service) Observe(operationID string, reading Reading, now time.Time) (Alarm, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	severity, active := s.evaluator.Evaluate(reading)
	if !active {
		return Alarm{}, false
	}
	value := NewAlarm(
		operationID,
		reading.Component,
		NormalizeCode(reading.Code),
		reading.Message,
		severity,
		now,
	)
	return s.ring.Add(value), true
}

func (s *Service) Raise(operationID, component, code, message string, severity Severity, now time.Time) Alarm {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ring.Add(NewAlarm(operationID, component, NormalizeCode(code), message, severity, now))
}

func (s *Service) Acknowledge(id, operator string, now time.Time) (Alarm, error) {
	return s.ring.Acknowledge(id, operator, now)
}

func (s *Service) Get(id string) (Alarm, bool) {
	return s.ring.Get(id)
}

func (s *Service) List() []Alarm {
	return s.ring.List()
}
