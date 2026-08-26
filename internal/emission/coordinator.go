package emission

import (
	"errors"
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
	// The watermark is the highest sequence we have committed in order. A
	// sample is only truly late once the buffered window has advanced past
	// its predecessor, which is signalled by a sequence at or below the
	// watermark. Late arrivals within the window are still buffered below.
	if sequence <= a.watermark {
		return ErrBelowWatermark
	}
	if _, exists := a.pending[sequence]; exists {
		return nil
	}
	a.pending[sequence] = reading
	a.advance()
	// The pending map is the reorder buffer; keep it bounded by the window.
	// Once the buffer holds more than `window` readings, the oldest gap
	// (the sequence just above the watermark) has persisted long enough to
	// be declared lost: advance the watermark over it so the readings buffered
	// behind the gap are committed instead of stalled forever.
	for uint64(len(a.pending)) > a.window {
		a.watermark++
		a.advance()
	}
	return nil
}

// advance commits every reading that immediately follows the watermark and
// rolls the watermark forward across contiguous sequence numbers. When a gap
// (a missing predecessor) blocks progress the watermark is not advanced,
// leaving the buffered readings pending until the straggler arrives or the
// bounded-window loop in Accept declares the gap lost.
func (a *Aggregator) advance() {
	for {
		next := a.watermark + 1
		reading, ok := a.pending[next]
		if !ok {
			return
		}
		delete(a.pending, next)
		a.accepted = append(a.accepted, reading)
		a.watermark = next
	}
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
