package alarm

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrAlarmNotFound = errors.New("alarm not found")

type Alarm struct {
	ID             string    `json:"id"`
	OperationID    string    `json:"operation_id"`
	Component      string    `json:"component"`
	Code           string    `json:"code"`
	Message        string    `json:"message"`
	Severity       Severity  `json:"severity"`
	Acknowledged   bool      `json:"acknowledged"`
	AcknowledgedBy string    `json:"acknowledged_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func NewAlarm(operationID, component, code, message string, severity Severity, now time.Time) Alarm {
	return Alarm{
		ID:          uuid.NewString(),
		OperationID: operationID,
		Component:   component,
		Code:        code,
		Message:     message,
		Severity:    severity,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}
}

type Ring struct {
	mu       sync.RWMutex
	items    []Alarm
	index    map[string]int
	capacity int
	next     int
	full     bool
}

func NewRing(capacity int) *Ring {
	if capacity < 1 {
		capacity = 1
	}
	return &Ring{items: make([]Alarm, capacity), index: make(map[string]int), capacity: capacity}
}

func (r *Ring) Add(value Alarm) Alarm {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.full {
		delete(r.index, r.items[r.next].ID)
	}
	r.items[r.next] = value
	r.index[value.ID] = r.next
	r.next++
	if r.next == r.capacity {
		r.next = 0
		r.full = true
	}
	return value
}

func (r *Ring) Get(id string) (Alarm, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	position, ok := r.index[id]
	if !ok {
		return Alarm{}, false
	}
	return r.items[position], true
}

func (r *Ring) Acknowledge(id, operator string, now time.Time) (Alarm, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	position, ok := r.index[id]
	if !ok {
		return Alarm{}, ErrAlarmNotFound
	}
	value := r.items[position]
	value.Acknowledged = true
	value.AcknowledgedBy = operator
	value.UpdatedAt = now.UTC()
	r.items[position] = value
	return value, nil
}

func (r *Ring) List() []Alarm {
	r.mu.RLock()
	defer r.mu.RUnlock()
	count := r.capacity
	if !r.full {
		count = r.next
	}
	result := make([]Alarm, 0, count)
	if r.full {
		for offset := 0; offset < count; offset++ {
			position := (r.next + offset) % r.capacity
			result = append(result, r.items[position])
		}
		return result
	}
	return append(result, r.items[:count]...)
}
