package run

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-148/internal/model"
)

var ErrOperationMismatch = errors.New("operation mismatch")

type StateMachine struct {
	mu        sync.RWMutex
	operation model.Operation
	history   []model.Operation
}

func NewStateMachine(operation model.Operation) *StateMachine {
	return &StateMachine{operation: operation, history: []model.Operation{operation}}
}

func (m *StateMachine) Begin(name string, now time.Time) (model.Operation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.operation.Phase != model.PhaseStopped {
		return model.Operation{}, model.ErrInvalidTransition
	}
	m.operation = model.NewOperation(name, now)
	m.history = append(m.history, m.operation)
	return m.operation, nil
}

func (m *StateMachine) Transition(operationID string, phase model.RunPhase, now time.Time) (model.Operation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if operationID != m.operation.ID {
		return model.Operation{}, ErrOperationMismatch
	}
	if err := model.ValidateTransition(m.operation.Phase, phase); err != nil {
		return model.Operation{}, err
	}
	m.operation = m.operation.WithPhase(phase, now)
	m.history = append(m.history, m.operation)
	return m.operation, nil
}

func (m *StateMachine) SetLoad(operationID string, load, capacity float64, now time.Time) (model.Operation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if operationID != m.operation.ID {
		return model.Operation{}, ErrOperationMismatch
	}
	clamped, err := model.ClampLoad(load, capacity)
	if err != nil {
		return model.Operation{}, err
	}
	m.operation = m.operation.WithLoad(clamped, now)
	m.history = append(m.history, m.operation)
	return m.operation, nil
}

func (m *StateMachine) Snapshot() model.Operation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.operation
}

func (m *StateMachine) History() []model.Operation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]model.Operation(nil), m.history...)
}
