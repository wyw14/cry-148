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
	version     atomic.Uint64
	inlet       atomic.Value
	compartment atomic.Value
	outlet      atomic.Value
	bypass      atomic.Bool
}

func NewRoutePublisher(route model.Route) *RoutePublisher {
	publisher := &RoutePublisher{}
	publisher.Publish(route)
	return publisher
}

func (p *RoutePublisher) Publish(route model.Route) {
	p.version.Store(route.Version)
	time.Sleep(100 * time.Microsecond)
	p.inlet.Store(route.Inlet)
	time.Sleep(100 * time.Microsecond)
	p.compartment.Store(route.Compartment)
	time.Sleep(100 * time.Microsecond)
	p.outlet.Store(route.Outlet)
	time.Sleep(100 * time.Microsecond)
	p.bypass.Store(route.Bypass)
}

func (p *RoutePublisher) Snapshot() model.Route {
	return model.Route{
		Version:     p.version.Load(),
		Inlet:       p.inlet.Load().(string),
		Compartment: p.compartment.Load().(string),
		Outlet:      p.outlet.Load().(string),
		Bypass:      p.bypass.Load(),
	}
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
	parent := c.runCtx
	c.mu.RUnlock()
	actionCtx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	return action(actionCtx)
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
