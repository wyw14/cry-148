package furnace

import (
	"errors"
	"math"
	"sync"
	"time"
)

var ErrCombustionUnsafe = errors.New("combustion conditions are unsafe")

type State struct {
	Temperature float64   `json:"temperature"`
	Oxygen      float64   `json:"oxygen"`
	Draft       float64   `json:"draft"`
	FeedRate    float64   `json:"feed_rate"`
	TargetMW    float64   `json:"target_mw"`
	Stable      bool      `json:"stable"`
	Mode        string    `json:"mode"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Controller struct {
	mu    sync.RWMutex
	state State
}

func NewController(now time.Time) *Controller {
	return &Controller{state: State{Oxygen: 8.5, Draft: -18, Mode: "ignition", UpdatedAt: now.UTC()}}
}

func (c *Controller) SetLoad(targetMW float64, now time.Time) (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if targetMW < 0 || targetMW > 60 {
		return c.state, ErrCombustionUnsafe
	}
	c.state.TargetMW = targetMW
	c.state.FeedRate = targetMW * 0.62
	c.state.Temperature = 720 + targetMW*5.2
	c.state.Oxygen = math.Max(4.5, 9-targetMW*0.07)
	c.state.Draft = -18 - targetMW*0.12
	c.state.Stable = c.state.Temperature >= 850 && c.state.Oxygen >= 5.5
	if c.state.Stable {
		c.state.Mode = "stable"
	} else {
		c.state.Mode = "warming"
	}
	c.state.UpdatedAt = now.UTC()
	return c.state, nil
}

func (c *Controller) Derate(fraction float64, now time.Time) State {
	c.mu.Lock()
	defer c.mu.Unlock()
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	c.state.TargetMW *= fraction
	c.state.FeedRate *= fraction
	c.state.Temperature = math.Max(780, c.state.Temperature*fraction)
	c.state.Mode = "derated"
	c.state.Stable = false
	c.state.UpdatedAt = now.UTC()
	return c.state
}

func (c *Controller) Stop(now time.Time) State {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.TargetMW = 0
	c.state.FeedRate = 0
	c.state.Mode = "purging"
	c.state.Stable = false
	c.state.UpdatedAt = now.UTC()
	return c.state
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}
