package reagent

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrRetryBudgetExhausted = errors.New("reagent retry budget exhausted")
var ErrUnknownFeeder = errors.New("unknown reagent feeder")

type Feeder struct {
	ID             string    `json:"id"`
	Rate           float64   `json:"rate"`
	TargetRate     float64   `json:"target_rate"`
	RemainingRetry int       `json:"remaining_retry"`
	Status         string    `json:"status"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Coordinator struct {
	mu          sync.RWMutex
	feeders     map[string]Feeder
	retryBudget int
}

func NewCoordinator(ids []string, retryBudget int, now time.Time) *Coordinator {
	if retryBudget < 1 {
		retryBudget = 1
	}
	coordinator := &Coordinator{feeders: make(map[string]Feeder), retryBudget: retryBudget}
	for _, id := range ids {
		coordinator.feeders[id] = Feeder{ID: id, RemainingRetry: retryBudget, Status: "standby", UpdatedAt: now.UTC()}
	}
	return coordinator
}

func (c *Coordinator) SetRate(id string, rate float64, now time.Time) (Feeder, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	feeder, ok := c.feeders[id]
	if !ok {
		return Feeder{}, ErrUnknownFeeder
	}
	if rate < 0 {
		rate = 0
	}
	feeder.TargetRate = rate
	feeder.Rate = rate
	feeder.Status = "running"
	feeder.UpdatedAt = now.UTC()
	c.feeders[id] = feeder
	return feeder, nil
}

func (c *Coordinator) RecordFailure(id string, transient bool, now time.Time) (Feeder, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	feeder, ok := c.feeders[id]
	if !ok {
		return Feeder{}, ErrUnknownFeeder
	}
	if transient && feeder.RemainingRetry > 0 {
		feeder.RemainingRetry--
		feeder.Status = "retrying"
		feeder.UpdatedAt = now.UTC()
		c.feeders[id] = feeder
		return feeder, nil
	}
	feeder.Status = "failed"
	feeder.Rate = 0
	feeder.UpdatedAt = now.UTC()
	c.feeders[id] = feeder
	return feeder, ErrRetryBudgetExhausted
}

func (c *Coordinator) RecordSuccess(id string, now time.Time) (Feeder, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	feeder, ok := c.feeders[id]
	if !ok {
		return Feeder{}, ErrUnknownFeeder
	}
	feeder.RemainingRetry = c.retryBudget
	feeder.Status = "running"
	feeder.UpdatedAt = now.UTC()
	c.feeders[id] = feeder
	return feeder, nil
}

func (c *Coordinator) Snapshot() []Feeder {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]Feeder, 0, len(c.feeders))
	for _, feeder := range c.feeders {
		result = append(result, feeder)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
