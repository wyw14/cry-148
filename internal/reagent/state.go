package reagent

import (
	"math"
	"sync"
	"time"
)

type Demand struct {
	SO2            float64   `json:"so2"`
	FlueFlow       float64   `json:"flue_flow"`
	Stoichiometric float64   `json:"stoichiometric"`
	CalculatedRate float64   `json:"calculated_rate"`
	CalculatedAt   time.Time `json:"calculated_at"`
}

type DemandCalculator struct {
	mu      sync.RWMutex
	current Demand
	minimum float64
	maximum float64
}

func NewDemandCalculator(minimum, maximum float64) *DemandCalculator {
	if minimum < 0 {
		minimum = 0
	}
	if maximum < minimum {
		maximum = minimum
	}
	return &DemandCalculator{minimum: minimum, maximum: maximum}
}

func (c *DemandCalculator) Calculate(so2, flueFlow, ratio float64, now time.Time) Demand {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ratio <= 0 {
		ratio = 1
	}
	rate := so2 * flueFlow * ratio / 100000
	rate = math.Max(c.minimum, math.Min(c.maximum, rate))
	c.current = Demand{
		SO2:            so2,
		FlueFlow:       flueFlow,
		Stoichiometric: ratio,
		CalculatedRate: rate,
		CalculatedAt:   now.UTC(),
	}
	return c.current
}

func (c *DemandCalculator) Current() Demand {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.current
}

type DeliveryState struct {
	TotalRate float64   `json:"total_rate"`
	Active    int       `json:"active"`
	Failed    int       `json:"failed"`
	UpdatedAt time.Time `json:"updated_at"`
}

func Summarize(feeders []Feeder, now time.Time) DeliveryState {
	state := DeliveryState{UpdatedAt: now.UTC()}
	for _, feeder := range feeders {
		state.TotalRate += feeder.Rate
		if feeder.Status == "failed" {
			state.Failed++
		} else if feeder.Status == "running" || feeder.Status == "retrying" {
			state.Active++
		}
	}
	return state
}
