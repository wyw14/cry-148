package baghouse

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrNoActiveCompartment = errors.New("no active baghouse compartment")

type Router struct {
	mu      sync.RWMutex
	targets map[string]*Compartment
	primary string
}

func NewRouter(compartments []*Compartment) *Router {
	router := &Router{targets: make(map[string]*Compartment)}
	for _, compartment := range compartments {
		router.targets[compartment.ID()] = compartment
		compartment.Start()
		if router.primary == "" {
			router.primary = compartment.ID()
		}
	}
	return router
}

func (r *Router) Dispatch(command Command) error {
	r.mu.RLock()
	if len(r.targets) == 0 {
		r.mu.RUnlock()
		return ErrNoActiveCompartment
	}
	targets := make([]*Compartment, 0, len(r.targets))
	for _, target := range r.targets {
		targets = append(targets, target)
	}
	r.mu.RUnlock()
	// From here each target may be isolated concurrently: a compartment can be
	// removed from the map and have Shutdown called on it while we still hold
	// its pointer. Send is safe against that — it serializes with Shutdown on
	// the compartment's sendMu and returns ErrCompartmentClosed if it lost the
	// race — so this lock-free fan-out no longer panics.
	result := make([]error, 0)
	for _, target := range targets {
		if err := target.Send(command); err != nil {
			result = append(result, err)
		}
	}
	return errors.Join(result...)
}

func (r *Router) Isolate(id string, now time.Time) error {
	r.mu.Lock()
	target, ok := r.targets[id]
	if !ok {
		r.mu.Unlock()
		return ErrCompartmentClosed
	}
	delete(r.targets, id)
	if r.primary == id {
		r.primary = ""
		for candidate := range r.targets {
			r.primary = candidate
			break
		}
	}
	r.mu.Unlock()
	// Drain and close the compartment outside the router lock so the rest of
	// the plant can keep dispatching to the surviving compartments while this
	// one winds down. Any Dispatch that already captured this target pointer
	// is serialized against the close by Send/Shutdown's shared sendMu, so it
	// observes ErrCompartmentClosed instead of panicking.
	target.Shutdown(now)
	return nil
}

func (r *Router) ActiveIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]string, 0, len(r.targets))
	for id := range r.targets {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}

func (r *Router) Primary() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.primary
}

func (r *Router) Snapshots() []CompartmentState {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]CompartmentState, 0, len(r.targets))
	for _, target := range r.targets {
		result = append(result, target.Snapshot())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
