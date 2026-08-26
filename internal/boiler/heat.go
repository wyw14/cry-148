package boiler

import (
	"math"
	"sync"
	"time"
)

type HeatBalance struct {
	InputMW      float64   `json:"input_mw"`
	SteamMW      float64   `json:"steam_mw"`
	LossMW       float64   `json:"loss_mw"`
	Efficiency   float64   `json:"efficiency"`
	CalculatedAt time.Time `json:"calculated_at"`
	Stable       bool      `json:"stable"`
}

type HeatTracker struct {
	mu      sync.RWMutex
	current HeatBalance
	history []HeatBalance
	limit   int
}

func NewHeatTracker(limit int) *HeatTracker {
	if limit < 1 {
		limit = 1
	}
	return &HeatTracker{limit: limit}
}

func (t *HeatTracker) Update(inputMW, steamMW float64, now time.Time) HeatBalance {
	t.mu.Lock()
	defer t.mu.Unlock()
	inputMW = math.Max(0, inputMW)
	steamMW = math.Max(0, math.Min(steamMW, inputMW))
	efficiency := 0.0
	if inputMW > 0 {
		efficiency = steamMW / inputMW
	}
	value := HeatBalance{
		InputMW:      inputMW,
		SteamMW:      steamMW,
		LossMW:       inputMW - steamMW,
		Efficiency:   efficiency,
		CalculatedAt: now.UTC(),
		Stable:       efficiency >= 0.68 && efficiency <= 0.92,
	}
	t.current = value
	t.history = append(t.history, value)
	if len(t.history) > t.limit {
		t.history = append([]HeatBalance(nil), t.history[len(t.history)-t.limit:]...)
	}
	return value
}

func (t *HeatTracker) Current() HeatBalance {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.current
}

func (t *HeatTracker) History() []HeatBalance {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return append([]HeatBalance(nil), t.history...)
}
