package run

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wyw14/cry-148/internal/model"
)

var ErrRunStopped = errors.New("run stopped")

type RoutePublisher struct {
	value atomic.Pointer[model.Route]
}

func NewRoutePublisher(route model.Route) *RoutePublisher {
	publisher := &RoutePublisher{}
	publisher.Publish(route)
	return publisher
}

func (p *RoutePublisher) Publish(route model.Route) {
	copyValue := route
	p.value.Store(&copyValue)
}

func (p *RoutePublisher) Snapshot() model.Route {
	value := p.value.Load()
	if value == nil {
		return model.Route{}
	}
	return *value
}

type ControllerStatus struct {
	Name      string    `json:"name"`
	Running   bool      `json:"running"`
	Heartbeat uint64    `json:"heartbeat"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Coordinator struct {
	mu          sync.RWMutex
	parent      context.Context
	runCtx      context.Context
	cancelRun   context.CancelFunc
	machine     *StateMachine
	controllers map[string]ControllerStatus
}

func NewCoordinator(parent context.Context, operation model.Operation) *Coordinator {
	runCtx, cancel := context.WithCancel(parent)
	return &Coordinator{
		parent: parent, runCtx: runCtx, cancelRun: cancel, machine: NewStateMachine(operation),
		controllers: make(map[string]ControllerStatus),
	}
}

func (c *Coordinator) Begin(name string, now time.Time) (model.Operation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	operation, err := c.machine.Begin(name, now)
	if err != nil {
		return model.Operation{}, err
	}
	c.runCtx, c.cancelRun = context.WithCancel(c.parent)
	for controller, status := range c.controllers {
		status.Running = true
		status.UpdatedAt = now.UTC()
		c.controllers[controller] = status
	}
	return operation, nil
}

func (c *Coordinator) Context() context.Context {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.runCtx
}

func (c *Coordinator) Register(name string, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.controllers[name] = ControllerStatus{Name: name, Running: true, UpdatedAt: now.UTC()}
}

func (c *Coordinator) Heartbeat(name string, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.runCtx.Done():
		return ErrRunStopped
	default:
	}
	status := c.controllers[name]
	status.Name = name
	status.Running = true
	status.Heartbeat++
	status.UpdatedAt = now.UTC()
	c.controllers[name] = status
	return nil
}

func (c *Coordinator) Derate(timeout time.Duration, action func(context.Context) error) error {
	c.mu.RLock()
	runCtx := c.runCtx
	c.mu.RUnlock()
	// Scope the timeout to this derate attempt only so a slow derate fails in
	// isolation instead of cancelling the shared run context.
	ctx, cancel := context.WithTimeout(runCtx, timeout)
	defer cancel()
	return action(ctx)
}

func (c *Coordinator) Stop(now time.Time) {
	c.mu.Lock()
	c.cancelRun()
	for name, status := range c.controllers {
		status.Running = false
		status.UpdatedAt = now.UTC()
		c.controllers[name] = status
	}
	c.mu.Unlock()
}

func (c *Coordinator) Alive() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	select {
	case <-c.runCtx.Done():
		return false
	default:
		return true
	}
}

func (c *Coordinator) Controllers() []ControllerStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]ControllerStatus, 0, len(c.controllers))
	for _, status := range c.controllers {
		result = append(result, status)
	}
	return result
}

func (c *Coordinator) Machine() *StateMachine {
	return c.machine
}
