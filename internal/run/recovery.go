package run

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-148/internal/model"
)

type RecoveryResult struct {
	Plan        model.RecoveryPlan     `json:"plan"`
	Applied     []model.RecoveryAction `json:"applied"`
	Failed      []string               `json:"failed"`
	CompletedAt time.Time              `json:"completed_at"`
}

type RecoveryExecutor struct {
	mu       sync.RWMutex
	handlers map[string]func(context.Context, model.RecoveryAction) error
}

func NewRecoveryExecutor() *RecoveryExecutor {
	return &RecoveryExecutor{handlers: make(map[string]func(context.Context, model.RecoveryAction) error)}
}

func (e *RecoveryExecutor) Register(component string, handler func(context.Context, model.RecoveryAction) error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.handlers[component] = handler
}

func (e *RecoveryExecutor) Execute(ctx context.Context, plan model.RecoveryPlan, now time.Time) RecoveryResult {
	e.mu.RLock()
	handlers := make(map[string]func(context.Context, model.RecoveryAction) error, len(e.handlers))
	for component, handler := range e.handlers {
		handlers[component] = handler
	}
	e.mu.RUnlock()
	result := RecoveryResult{Plan: plan}
	for _, action := range plan.Actions {
		select {
		case <-ctx.Done():
			result.Failed = append(result.Failed, action.Component+": "+ctx.Err().Error())
			continue
		default:
		}
		handler, ok := handlers[action.Component]
		if !ok {
			result.Failed = append(result.Failed, action.Component+": no recovery handler")
			continue
		}
		if err := handler(ctx, action); err != nil {
			result.Failed = append(result.Failed, action.Component+": "+err.Error())
			continue
		}
		result.Applied = append(result.Applied, action)
	}
	result.CompletedAt = now.UTC()
	return result
}

func (r RecoveryResult) Error() error {
	if len(r.Failed) == 0 {
		return nil
	}
	values := make([]error, 0, len(r.Failed))
	for _, failure := range r.Failed {
		values = append(values, errors.New(failure))
	}
	return errors.Join(values...)
}
