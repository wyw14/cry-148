package boiler

import (
	"errors"
	"math"
	"sync"
	"time"
)

var ErrBoilerTrip = errors.New("waste heat boiler is tripped")

type State struct {
	SteamPressure float64   `json:"steam_pressure"`
	SteamFlow     float64   `json:"steam_flow"`
	DrumLevel     float64   `json:"drum_level"`
	FlueInlet     float64   `json:"flue_inlet"`
	FlueOutlet    float64   `json:"flue_outlet"`
	TargetLoadMW  float64   `json:"target_load_mw"`
	Trip          bool      `json:"trip"`
	Mode          string    `json:"mode"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Controller struct {
	mu    sync.RWMutex
	state State
}

func NewController(now time.Time) *Controller {
	return &Controller{state: State{DrumLevel: 50, Mode: "standby", UpdatedAt: now.UTC()}}
}

func (c *Controller) AcceptLoad(loadMW, flueTemperature float64, now time.Time) (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Trip {
		return c.state, ErrBoilerTrip
	}
	if loadMW < 0 {
		loadMW = 0
	}
	if loadMW > 65 {
		loadMW = 65
	}
	c.state.TargetLoadMW = loadMW
	c.state.FlueInlet = flueTemperature
	c.state.FlueOutlet = math.Max(135, flueTemperature*0.42)
	c.state.SteamPressure = 1.2 + loadMW*0.055
	c.state.SteamFlow = loadMW * 1.35
	c.state.DrumLevel = 50 - (loadMW-30)*0.08
	c.state.Mode = "online"
	c.state.UpdatedAt = now.UTC()
	return c.state, nil
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}
