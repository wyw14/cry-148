package journal

import (
	"sort"
	"sync"
	"time"
)

type StateView struct {
	mu        sync.RWMutex
	lastEvent map[string]Event
	counts    map[string]int
	updatedAt time.Time
}

func NewStateView() *StateView {
	return &StateView{lastEvent: make(map[string]Event), counts: make(map[string]int)}
}

func (v *StateView) Apply(event Event) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.lastEvent[event.Component] = event
	v.counts[event.Kind]++
	if event.OccurredAt.After(v.updatedAt) {
		v.updatedAt = event.OccurredAt
	}
}

func (v *StateView) Restore(events []Event) {
	v.mu.Lock()
	v.lastEvent = make(map[string]Event)
	v.counts = make(map[string]int)
	v.updatedAt = time.Time{}
	v.mu.Unlock()
	for _, event := range events {
		v.Apply(event)
	}
}

type ViewSnapshot struct {
	Components []string         `json:"components"`
	Last       map[string]Event `json:"last"`
	Counts     map[string]int   `json:"counts"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

func (v *StateView) Snapshot() ViewSnapshot {
	v.mu.RLock()
	defer v.mu.RUnlock()
	components := make([]string, 0, len(v.lastEvent))
	last := make(map[string]Event, len(v.lastEvent))
	counts := make(map[string]int, len(v.counts))
	for component, event := range v.lastEvent {
		components = append(components, component)
		last[component] = event
	}
	for kind, count := range v.counts {
		counts[kind] = count
	}
	sort.Strings(components)
	return ViewSnapshot{Components: components, Last: last, Counts: counts, UpdatedAt: v.updatedAt}
}
