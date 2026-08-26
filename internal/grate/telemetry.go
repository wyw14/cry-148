package grate

import (
	"sort"
	"sync"
	"time"
)

type Telemetry struct {
	Speed       float64   `json:"speed"`
	BedDepth    float64   `json:"bed_depth"`
	MotorAmps   float64   `json:"motor_amps"`
	Temperature float64   `json:"temperature"`
	RecordedAt  time.Time `json:"recorded_at"`
}

type History struct {
	mu       sync.RWMutex
	capacity int
	items    []Telemetry
}

func NewHistory(capacity int) *History {
	if capacity < 1 {
		capacity = 1
	}
	return &History{capacity: capacity}
}

func (h *History) Record(value Telemetry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	value.RecordedAt = value.RecordedAt.UTC()
	h.items = append(h.items, value)
	if len(h.items) > h.capacity {
		h.items = append([]Telemetry(nil), h.items[len(h.items)-h.capacity:]...)
	}
}

func (h *History) Recent(limit int) []Telemetry {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if limit <= 0 || limit > len(h.items) {
		limit = len(h.items)
	}
	start := len(h.items) - limit
	return append([]Telemetry(nil), h.items[start:]...)
}

func (h *History) PeakTemperature() (float64, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(h.items) == 0 {
		return 0, false
	}
	values := append([]Telemetry(nil), h.items...)
	sort.Slice(values, func(i, j int) bool { return values[i].Temperature > values[j].Temperature })
	return values[0].Temperature, true
}

func (h *History) AverageSpeed() float64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(h.items) == 0 {
		return 0
	}
	var total float64
	for _, item := range h.items {
		total += item.Speed
	}
	return total / float64(len(h.items))
}
