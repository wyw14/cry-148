package service

import (
	"context"
	"time"

	"github.com/wyw14/cry-148/internal/bypass"
	"github.com/wyw14/cry-148/internal/model"
	plantRun "github.com/wyw14/cry-148/internal/run"
)

type OperationService struct {
	plant *plantRun.Plant
}

func NewOperationService(plant *plantRun.Plant) *OperationService {
	return &OperationService{plant: plant}
}

func (s *OperationService) List() []model.Operation {
	return s.plant.OperationHistory()
}

func (s *OperationService) Current(now time.Time) model.Operation {
	return s.plant.Snapshot(now).Operation
}

func (s *OperationService) Start(loadMW float64, now time.Time) (model.Operation, error) {
	return s.plant.Start(loadMW, now)
}

func (s *OperationService) Derate(fraction float64, timeout time.Duration, now time.Time) (model.Operation, error) {
	if err := s.plant.Derate(timeout, fraction, now); err != nil {
		return model.Operation{}, err
	}
	return s.plant.Snapshot(now).Operation, nil
}

func (s *OperationService) Stop(now time.Time) (model.Operation, error) {
	if err := s.plant.Stop(now); err != nil {
		return model.Operation{}, err
	}
	return s.plant.Snapshot(now).Operation, nil
}

func (s *OperationService) RequestBypass(ctx context.Context, reason, operator string, emergency bool, now time.Time) (bypass.Request, error) {
	return s.plant.RequestBypass(ctx, reason, operator, emergency, now)
}

func (s *OperationService) BypassRequests() []bypass.Request {
	return s.plant.BypassRequests()
}

func (s *OperationService) Route() model.Route {
	return s.plant.Route()
}
