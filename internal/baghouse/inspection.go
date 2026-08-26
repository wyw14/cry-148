package baghouse

import (
	"sort"
	"time"
)

type Inspection struct {
	Compartment string        `json:"compartment"`
	BrokenBags  int           `json:"broken_bags"`
	HopperDelay time.Duration `json:"hopper_delay"`
	PulseBar    float64       `json:"pulse_bar"`
	CheckedAt   time.Time     `json:"checked_at"`
}

type InspectionResult struct {
	Inspections []Inspection `json:"inspections"`
	Derate      bool         `json:"derate"`
	Message     string       `json:"message"`
}

func Inspect(values []Inspection) (InspectionResult, error) {
	items := append([]Inspection(nil), values...)
	sort.Slice(items, func(i, j int) bool { return items[i].Compartment < items[j].Compartment })
	failures := make([]error, 0)
	for _, value := range items {
		if value.BrokenBags > 0 {
			failures = append(failures, InspectionFailure{Compartment: value.Compartment, Kind: ErrBrokenBag, Detail: "membrane integrity failed"})
		}
		if value.HopperDelay > 30*time.Second {
			failures = append(failures, InspectionFailure{Compartment: value.Compartment, Kind: ErrHopperDelay, Detail: "ash discharge delayed"})
		}
		if value.PulseBar < 4.5 {
			failures = append(failures, InspectionFailure{Compartment: value.Compartment, Kind: ErrPulsePressure, Detail: "cleaning pressure insufficient"})
		}
	}
	aggregate := NewInspectionErrors(failures...)
	result := InspectionResult{Inspections: items, Derate: RequiresDerate(aggregate)}
	if aggregate.Empty() {
		result.Message = "all baghouse compartments passed"
		return result, nil
	}
	result.Message = aggregate.Error()
	return result, aggregate
}
