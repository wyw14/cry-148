package boiler

import (
	"sort"
	"sync"
	"time"
)

type PurgeStatus struct {
	Round       string    `json:"round"`
	Required    []string  `json:"required"`
	Arrived     []string  `json:"arrived"`
	Complete    bool      `json:"complete"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

type PurgeTracker struct {
	mu     sync.RWMutex
	status PurgeStatus
}

func NewPurgeTracker() *PurgeTracker {
	return &PurgeTracker{}
}

func (p *PurgeTracker) Begin(round string, required []string, now time.Time) PurgeStatus {
	p.mu.Lock()
	defer p.mu.Unlock()
	items := append([]string(nil), required...)
	sort.Strings(items)
	p.status = PurgeStatus{Round: round, Required: items, StartedAt: now.UTC()}
	return p.status
}

func (p *PurgeTracker) Update(arrived []string, complete bool, now time.Time) PurgeStatus {
	p.mu.Lock()
	defer p.mu.Unlock()
	items := append([]string(nil), arrived...)
	sort.Strings(items)
	p.status.Arrived = items
	p.status.Complete = complete
	if complete {
		p.status.CompletedAt = now.UTC()
	}
	return p.status
}

func (p *PurgeTracker) Snapshot() PurgeStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	value := p.status
	value.Required = append([]string(nil), value.Required...)
	value.Arrived = append([]string(nil), value.Arrived...)
	return value
}
