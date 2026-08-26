package emission

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrBelowWatermark = errors.New("sample below watermark")

type Aggregate struct {
	Batch       string    `json:"batch"`
	Watermark   uint64    `json:"watermark"`
	Count       int       `json:"count"`
	AverageSO2  float64   `json:"average_so2"`
	AverageNOx  float64   `json:"average_nox"`
	AverageDust float64   `json:"average_dust"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Aggregator struct {
	mu        sync.RWMutex
	watermark uint64
	pending   map[uint64]*Reading
	accepted  []*Reading
	window    uint64
}

func NewAggregator(startSequence, window uint64) *Aggregator {
	if window < 1 {
		window = 1
	}
	return &Aggregator{watermark: startSequence, window: window, pending: make(map[uint64]*Reading)}
}

func (a *Aggregator) Accept(sample Sample) error {
	if sample == nil {
		return nil
	}
	if sample.Timestamp().IsZero() || sample.BatchID() == "" {
		return errors.New("emission sample identity is incomplete")
	}
	reading, ok := sample.(*Reading)
	if !ok || reading == nil {
		return errors.New("unsupported emission sample")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	sequence := reading.SequenceNumber()
	if sequence <= a.watermark {
		return ErrBelowWatermark
	}
	if _, exists := a.pending[sequence]; exists {
		return nil
	}
	a.pending[sequence] = reading
	for {
		next := a.watermark + 1
		candidate, exists := a.pending[next]
		if !exists {
			break
		}
		delete(a.pending, next)
		a.accepted = append(a.accepted, candidate)
		a.watermark = next
	}
	if uint64(len(a.pending)) > a.window {
		sequences := make([]uint64, 0, len(a.pending))
		for candidate := range a.pending {
			sequences = append(sequences, candidate)
		}
		sort.Slice(sequences, func(i, j int) bool { return sequences[i] < sequences[j] })
		for uint64(len(a.pending)) > a.window {
			candidate := sequences[0]
			sequences = sequences[1:]
			delete(a.pending, candidate)
		}
	}
	return nil
}

func (a *Aggregator) Watermark() uint64 {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.watermark
}

func (a *Aggregator) Accepted() []*Reading {
	a.mu.RLock()
	defer a.mu.RUnlock()
	result := make([]*Reading, len(a.accepted))
	for index, value := range a.accepted {
		copyValue := *value
		result[index] = &copyValue
	}
	return result
}

func (a *Aggregator) Summary(now time.Time) Aggregate {
	a.mu.RLock()
	defer a.mu.RUnlock()
	result := Aggregate{Watermark: a.watermark, Count: len(a.accepted), UpdatedAt: now.UTC()}
	if len(a.accepted) == 0 {
		return result
	}
	for _, reading := range a.accepted {
		result.Batch = reading.Batch
		result.AverageSO2 += reading.SO2
		result.AverageNOx += reading.NOx
		result.AverageDust += reading.Dust
	}
	count := float64(len(a.accepted))
	result.AverageSO2 /= count
	result.AverageNOx /= count
	result.AverageDust /= count
	return result
}
