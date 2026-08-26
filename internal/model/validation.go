package model

import (
	"errors"
	"fmt"
)

var ErrInvalidTransition = errors.New("invalid run phase transition")
var ErrInvalidLoad = errors.New("invalid furnace load")

var phaseTransitions = map[RunPhase]map[RunPhase]bool{
	PhaseIgnition: {PhaseWarming: true, PhaseStopped: true},
	PhaseWarming:  {PhaseStable: true, PhaseDerated: true, PhasePurging: true},
	PhaseStable:   {PhaseDerated: true, PhasePurging: true},
	PhaseDerated:  {PhaseStable: true, PhasePurging: true},
	PhasePurging:  {PhaseStopped: true},
	PhaseStopped:  {PhaseIgnition: true},
}

func ValidateTransition(from, to RunPhase) error {
	if from == to {
		return nil
	}
	if phaseTransitions[from][to] {
		return nil
	}
	return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, from, to)
}

func ClampLoad(load, capacity float64) (float64, error) {
	if capacity <= 0 {
		return 0, fmt.Errorf("%w: capacity must be positive", ErrInvalidLoad)
	}
	if load < 0 {
		return 0, fmt.Errorf("%w: load %.2f is negative", ErrInvalidLoad, load)
	}
	if load > capacity {
		return capacity, nil
	}
	return load, nil
}

func PermitAllowed(phase RunPhase, route Route, interlocks []Interlock) bool {
	if phase != PhaseStable && phase != PhaseDerated {
		return false
	}
	if route.Inlet == "" || route.Outlet == "" || route.Compartment == "" {
		return false
	}
	for _, interlock := range interlocks {
		if interlock.Active {
			return false
		}
	}
	return true
}

func EquipmentCapacity(items []Equipment, kind string) float64 {
	var total float64
	for _, item := range items {
		if item.Kind == kind && item.Available {
			total += item.Capacity
		}
	}
	return total
}

func FindEquipment(items []Equipment, id string) (Equipment, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
	}
	return Equipment{}, false
}
