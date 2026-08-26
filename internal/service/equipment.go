package service

import (
	"time"

	"github.com/wyw14/cry-148/internal/baghouse"
	"github.com/wyw14/cry-148/internal/model"
	"github.com/wyw14/cry-148/internal/reagent"
	plantRun "github.com/wyw14/cry-148/internal/run"
)

type EquipmentService struct {
	plant *plantRun.Plant
}

func NewEquipmentService(plant *plantRun.Plant) *EquipmentService {
	return &EquipmentService{plant: plant}
}

func (s *EquipmentService) List(now time.Time) []model.Equipment {
	return s.plant.Snapshot(now).Equipment
}

func (s *EquipmentService) Get(id string, now time.Time) (model.Equipment, bool) {
	return model.FindEquipment(s.List(now), id)
}

func (s *EquipmentService) IsolateBaghouse(id string, now time.Time) error {
	return s.plant.SwitchCompartment(id, now)
}

func (s *EquipmentService) RecordReagentFailure(id string, transient bool, now time.Time) (reagent.DeliveryState, error) {
	return s.plant.ReagentFailure(id, transient, now)
}

func (s *EquipmentService) RecoverReagent(id string, now time.Time) (reagent.DeliveryState, error) {
	return s.plant.RecoverReagent(id, now)
}

func (s *EquipmentService) InspectBaghouse(values []baghouse.Inspection) (baghouse.InspectionResult, error) {
	return s.plant.InspectBaghouse(values)
}

func (s *EquipmentService) Capacity(kind string, now time.Time) float64 {
	return model.EquipmentCapacity(s.List(now), kind)
}
