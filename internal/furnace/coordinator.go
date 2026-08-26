package furnace

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrUnknownParticipant = errors.New("unknown purge participant")

// PurgeBarrier tracks fan arrivals for a single purge round. Arrivals are
// keyed by participant, so a retry from a fan that already arrived is
// idempotent: it refreshes that participant's timestamp but never counts as
// an additional participant. Completion is derived from the set of distinct
// arrivals, not a raw event counter, so a duplicate arrival cannot satisfy a
// missing fan.
type PurgeBarrier struct {
	mu       sync.RWMutex
	round    string
	required map[string]struct{}
	arrived  map[string]time.Time
}

func NewPurgeBarrier(round string, required []string) *PurgeBarrier {
	barrier := &PurgeBarrier{round: round, required: make(map[string]struct{}), arrived: make(map[string]time.Time)}
	for _, participant := range required {
		barrier.required[participant] = struct{}{}
	}
	return barrier
}

func (b *PurgeBarrier) Arrive(round, participant string, now time.Time) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if round != b.round {
		return false, errors.New("purge round changed")
	}
	if _, ok := b.required[participant]; !ok {
		return false, ErrUnknownParticipant
	}
	// A retry from an already-arrived participant only refreshes its
	// timestamp; it must not advance the completion count, otherwise a
	// duplicate arrival would stand in for a fan that never started.
	b.arrived[participant] = now.UTC()
	return len(b.arrived) == len(b.required), nil
}

func (b *PurgeBarrier) Reset(round string, required []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.round = round
	b.required = make(map[string]struct{}, len(required))
	b.arrived = make(map[string]time.Time, len(required))
	for _, participant := range required {
		b.required[participant] = struct{}{}
	}
}

func (b *PurgeBarrier) Missing() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	missing := make([]string, 0)
	for participant := range b.required {
		if _, ok := b.arrived[participant]; !ok {
			missing = append(missing, participant)
		}
	}
	sort.Strings(missing)
	return missing
}

func (b *PurgeBarrier) Arrived() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]string, 0, len(b.arrived))
	for participant := range b.arrived {
		result = append(result, participant)
	}
	sort.Strings(result)
	return result
}

func (b *PurgeBarrier) Round() string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.round
}
