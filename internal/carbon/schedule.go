package carbon

import (
	"math"
	"sync"
	"time"
)

type ScheduleEntry struct {
	Hopper    string    `json:"hopper"`
	Kilograms float64   `json:"kilograms"`
	Scheduled time.Time `json:"scheduled"`
	Reason    string    `json:"reason"`
}

type Scheduler struct {
	mu      sync.RWMutex
	entries []ScheduleEntry
	limit   int
}

func NewScheduler(limit int) *Scheduler {
	if limit < 1 {
		limit = 1
	}
	return &Scheduler{limit: limit}
}

func (s *Scheduler) Plan(hopper string, dust, flow float64, now time.Time) ScheduleEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	kilograms := math.Max(0.2, math.Min(25, dust*flow/50000))
	reason := "baseline adsorption"
	if dust > 15 {
		reason = "elevated particulate adsorption"
	}
	entry := ScheduleEntry{Hopper: hopper, Kilograms: kilograms, Scheduled: now.UTC(), Reason: reason}
	s.entries = append(s.entries, entry)
	if len(s.entries) > s.limit {
		s.entries = append([]ScheduleEntry(nil), s.entries[len(s.entries)-s.limit:]...)
	}
	return entry
}
