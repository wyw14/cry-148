package emission

import (
	"sort"
	"sync"
	"time"
)

type Limits struct {
	SO2  float64 `json:"so2"`
	NOx  float64 `json:"nox"`
	Dust float64 `json:"dust"`
}

type Evaluation struct {
	Batch       string    `json:"batch"`
	Compliant   bool      `json:"compliant"`
	Exceeded    []string  `json:"exceeded"`
	Watermark   uint64    `json:"watermark"`
	EvaluatedAt time.Time `json:"evaluated_at"`
}

type Evaluator struct {
	mu     sync.RWMutex
	limits Limits
	last   Evaluation
}

func NewEvaluator(limits Limits) *Evaluator {
	return &Evaluator{limits: limits}
}

func (e *Evaluator) Evaluate(aggregate Aggregate, now time.Time) Evaluation {
	e.mu.Lock()
	defer e.mu.Unlock()
	exceeded := make([]string, 0, 3)
	if aggregate.AverageSO2 > e.limits.SO2 {
		exceeded = append(exceeded, "so2")
	}
	if aggregate.AverageNOx > e.limits.NOx {
		exceeded = append(exceeded, "nox")
	}
	if aggregate.AverageDust > e.limits.Dust {
		exceeded = append(exceeded, "dust")
	}
	sort.Strings(exceeded)
	e.last = Evaluation{Batch: aggregate.Batch, Compliant: len(exceeded) == 0, Exceeded: exceeded, Watermark: aggregate.Watermark, EvaluatedAt: now.UTC()}
	return e.last
}

func (e *Evaluator) Last() Evaluation {
	e.mu.RLock()
	defer e.mu.RUnlock()
	value := e.last
	value.Exceeded = append([]string(nil), value.Exceeded...)
	return value
}
