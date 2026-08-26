package baghouse

import (
	"errors"
	"fmt"
	"strings"
)

var ErrBrokenBag = errors.New("broken bag")
var ErrHopperDelay = errors.New("hopper delay")
var ErrPulsePressure = errors.New("pulse pressure low")

type InspectionFailure struct {
	Compartment string
	Kind        error
	Detail      string
}

func (e InspectionFailure) Error() string {
	return fmt.Sprintf("%s: %v: %s", e.Compartment, e.Kind, e.Detail)
}

func (e InspectionFailure) Unwrap() error {
	return e.Kind
}

type InspectionErrors struct {
	items []error
}

func NewInspectionErrors(items ...error) InspectionErrors {
	filtered := make([]error, 0, len(items))
	for _, item := range items {
		if item != nil {
			filtered = append(filtered, item)
		}
	}
	return InspectionErrors{items: filtered}
}

func (e InspectionErrors) Error() string {
	parts := make([]string, 0, len(e.items))
	for _, item := range e.items {
		parts = append(parts, item.Error())
	}
	return strings.Join(parts, "; ")
}

func (e InspectionErrors) Unwrap() error {
	if len(e.items) == 0 {
		return nil
	}
	return e.items[len(e.items)-1]
}

func (e InspectionErrors) Empty() bool {
	return len(e.items) == 0
}

func RequiresDerate(err error) bool {
	return errors.Is(err, ErrBrokenBag) || errors.Is(err, ErrPulsePressure)
}
