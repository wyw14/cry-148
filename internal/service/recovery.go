package service

import (
	"context"
	"time"

	"github.com/wyw14/cry-148/internal/model"
	plantRun "github.com/wyw14/cry-148/internal/run"
)

type RecoveryService struct {
	plant    *plantRun.Plant
	executor *plantRun.RecoveryExecutor
}

func NewRecoveryService(plant *plantRun.Plant) *RecoveryService {
	executor := plantRun.NewRecoveryExecutor()
	for _, component := range []string{"furnace", "baghouse", "bypass", "boiler", "reagent-feeder"} {
		executor.Register(component, plant.ApplyRecovery)
	}
	return &RecoveryService{plant: plant, executor: executor}
}

func (s *RecoveryService) Plan(now time.Time) model.RecoveryPlan {
	return model.BuildRecovery(s.plant.Snapshot(now), now)
}

func (s *RecoveryService) Execute(ctx context.Context, now time.Time) plantRun.RecoveryResult {
	plan := s.Plan(now)
	return s.executor.Execute(ctx, plan, now)
}
