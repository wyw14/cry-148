package alarm

import (
	"strings"
	"sync"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type Reading struct {
	Component string
	Code      string
	Value     float64
	Limit     float64
	Message   string
}

type Evaluator struct {
	mu       sync.RWMutex
	critical map[string]float64
}

func NewEvaluator() *Evaluator {
	return &Evaluator{
		critical: map[string]float64{
			"temperature": 980,
			"pressure":    18,
			"dust":        20,
			"so2":         80,
		},
	}
}

func (e *Evaluator) Evaluate(reading Reading) (Severity, bool) {
	e.mu.RLock()
	criticalLimit, configured := e.critical[reading.Code]
	e.mu.RUnlock()
	limit := reading.Limit
	if configured {
		limit = criticalLimit
	}
	if limit <= 0 || reading.Value < limit*0.8 {
		return SeverityInfo, false
	}
	if reading.Value >= limit {
		return SeverityCritical, true
	}
	return SeverityWarning, true
}

func NormalizeCode(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.ReplaceAll(value, " ", "-")
	return value
}
