package grate

import (
	"errors"
	"math"
	"sync"
	"time"
)

var ErrDriveUnavailable = errors.New("grate drive unavailable")

type State struct {
	Speed      float64   `json:"speed"`
	Target     float64   `json:"target"`
	BedDepth   float64   `json:"bed_depth"`
	Available  bool      `json:"available"`
	Mode       string    `json:"mode"`
	UpdatedAt  time.Time `json:"updated_at"`
	Transition uint64    `json:"transition"`
}

type Controller struct {
	mu    sync.RWMutex
	state State
	ramp  float64
}

func NewController(ramp float64, now time.Time) *Controller {
	if ramp <= 0 {
		ramp = 0.5
	}
	return &Controller{
		state: State{Available: true, Mode: "standby", UpdatedAt: now.UTC()},
		ramp:  ramp,
	}
}

func (c *Controller) SetTarget(target float64, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.state.Available {
		return ErrDriveUnavailable
	}
	if target < 0 {
		target = 0
	}
	if target > 100 {
		target = 100
	}
	c.state.Target = target
	c.state.Mode = "tracking"
	c.state.UpdatedAt = now.UTC()
	c.state.Transition++
	return nil
}

func (c *Controller) Step(interval time.Duration, now time.Time) State {
	c.mu.Lock()
	defer c.mu.Unlock()
	maximum := c.ramp * interval.Seconds()
	delta := c.state.Target - c.state.Speed
	if math.Abs(delta) <= maximum {
		c.state.Speed = c.state.Target
		c.state.Mode = "holding"
	} else if delta > 0 {
		c.state.Speed += maximum
	} else {
		c.state.Speed -= maximum
	}
	c.state.BedDepth = 0.35 + c.state.Speed/250
	c.state.UpdatedAt = now.UTC()
	return c.state
}

func (c *Controller) EmergencyStop(now time.Time) State {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Target = 0
	c.state.Speed = 0
	c.state.Mode = "emergency-stop"
	c.state.UpdatedAt = now.UTC()
	c.state.Transition++
	return c.state
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}
