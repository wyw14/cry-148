package baghouse

import (
	"errors"
	"sync"
	"time"
)

var ErrCompartmentClosed = errors.New("baghouse compartment closed")

type Command struct {
	Kind     string    `json:"kind"`
	Load     float64   `json:"load"`
	IssuedAt time.Time `json:"issued_at"`
}

type CompartmentState struct {
	ID           string    `json:"id"`
	Active       bool      `json:"active"`
	Isolated     bool      `json:"isolated"`
	Differential float64   `json:"differential"`
	LastCommand  string    `json:"last_command"`
	Processed    uint64    `json:"processed"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Compartment struct {
	id       string
	commands chan Command
	done     chan struct{}
	mu       sync.RWMutex
	state    CompartmentState
	once     sync.Once
}

func NewCompartment(id string, capacity int, now time.Time) *Compartment {
	if capacity < 1 {
		capacity = 1
	}
	return &Compartment{
		id:       id,
		commands: make(chan Command, capacity),
		done:     make(chan struct{}),
		state:    CompartmentState{ID: id, Active: true, Differential: 1.2, UpdatedAt: now.UTC()},
	}
}

func (c *Compartment) Start() {
	go func() {
		for command := range c.commands {
			c.mu.Lock()
			c.state.LastCommand = command.Kind
			c.state.Processed++
			c.state.Differential += command.Load * 0.002
			c.state.UpdatedAt = command.IssuedAt.UTC()
			c.mu.Unlock()
		}
		close(c.done)
	}()
}

func (c *Compartment) Send(command Command) error {
	c.mu.RLock()
	isolated := c.state.Isolated
	c.mu.RUnlock()
	if isolated {
		return ErrCompartmentClosed
	}
	c.commands <- command
	return nil
}

func (c *Compartment) Shutdown(now time.Time) {
	c.once.Do(func() {
		c.mu.Lock()
		c.state.Active = false
		c.state.Isolated = true
		c.state.UpdatedAt = now.UTC()
		c.mu.Unlock()
		close(c.commands)
		<-c.done
	})
}

func (c *Compartment) Snapshot() CompartmentState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

func (c *Compartment) ID() string {
	return c.id
}
