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
	// sendMu guards the lifetime of c.commands: it is held by Send while a
	// command is in flight into the channel and by Shutdown while closing it.
	// This keeps the "is this compartment still routable?" check and the
	// actual send in one critical section with the close, so a concurrent
	// isolation can never observe a live channel and then close it while a
	// dispatch is mid-send. It is distinct from mu (which only protects the
	// reported state) so the processing loop's state writes cannot deadlock
	// against a blocked, buffer-full send.
	sendMu sync.Mutex
	closed bool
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

func (c *Compartment) Send(command Command) (err error) {
	c.sendMu.Lock()
	closed := c.closed
	if !closed {
		c.commands <- command
	}
	c.sendMu.Unlock()
	if closed {
		return ErrCompartmentClosed
	}
	return nil
}

func (c *Compartment) Shutdown(now time.Time) {
	c.once.Do(func() {
		// Mark the channel closed under sendMu so any in-flight Send either
		// completes its send before we close or observes closed==true and
		// refuses. The two can never overlap, which is what eliminates the
		// "send on closed channel" panic.
		c.sendMu.Lock()
		c.closed = true
		close(c.commands)
		c.sendMu.Unlock()
		c.mu.Lock()
		c.state.Active = false
		c.state.Isolated = true
		c.state.UpdatedAt = now.UTC()
		c.mu.Unlock()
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
