package journal

import (
	"sync"
	"time"
)

type EventSink struct {
	store *Store
	view  *StateView
	mu    sync.Mutex
}

func NewEventSink(store *Store, view *StateView) *EventSink {
	return &EventSink{store: store, view: view}
}

func (s *EventSink) Record(operationID, kind, component string, payload any, now time.Time) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	event, err := NewEvent(operationID, kind, component, payload, now)
	if err != nil {
		return Event{}, err
	}
	if err := s.store.Append(event); err != nil {
		return Event{}, err
	}
	s.view.Apply(event)
	return event, nil
}

func (s *EventSink) Replay() ([]Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	events, err := s.store.Events()
	if err != nil {
		return nil, err
	}
	s.view.Restore(events)
	return events, nil
}

func (s *EventSink) Snapshot(value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.SaveSnapshot(value)
}

func (s *EventSink) LoadSnapshot(target any) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.LoadSnapshot(target)
}

func (s *EventSink) View() ViewSnapshot {
	return s.view.Snapshot()
}
