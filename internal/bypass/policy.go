package bypass

import (
	"errors"
	"strings"
	"time"
)

var ErrBypassDenied = errors.New("bypass request denied")

type Conditions struct {
	BaghouseAvailable bool
	FurnaceStable     bool
	EmissionCompliant bool
	Emergency         bool
}

type Decision struct {
	Approved bool      `json:"approved"`
	Reason   string    `json:"reason"`
	Expires  time.Time `json:"expires"`
}

type Policy struct {
	maximumDuration time.Duration
}

func NewPolicy(maximumDuration time.Duration) Policy {
	if maximumDuration <= 0 {
		maximumDuration = 5 * time.Minute
	}
	return Policy{maximumDuration: maximumDuration}
}

func (p Policy) Evaluate(reason string, conditions Conditions, now time.Time) (Decision, error) {
	if strings.TrimSpace(reason) == "" {
		return Decision{}, ErrBypassDenied
	}
	if conditions.Emergency {
		return Decision{Approved: true, Reason: "emergency protection", Expires: now.Add(p.maximumDuration).UTC()}, nil
	}
	if conditions.FurnaceStable && !conditions.BaghouseAvailable && conditions.EmissionCompliant {
		return Decision{Approved: true, Reason: "controlled maintenance window", Expires: now.Add(p.maximumDuration / 2).UTC()}, nil
	}
	return Decision{Approved: false, Reason: "process conditions do not allow bypass", Expires: now.UTC()}, ErrBypassDenied
}
