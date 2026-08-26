package service

import (
	"sort"
	"time"

	"github.com/wyw14/cry-148/internal/model"
	plantRun "github.com/wyw14/cry-148/internal/run"
)

type InterlockSummary struct {
	Total     int       `json:"total"`
	Active    int       `json:"active"`
	Permit    bool      `json:"permit"`
	UpdatedAt time.Time `json:"updated_at"`
}

type InterlockService struct {
	plant *plantRun.Plant
}

func NewInterlockService(plant *plantRun.Plant) *InterlockService {
	return &InterlockService{plant: plant}
}

func (s *InterlockService) List(now time.Time) []model.Interlock {
	values := s.plant.Snapshot(now).Interlocks
	sort.Slice(values, func(i, j int) bool { return values[i].Name < values[j].Name })
	return values
}

func (s *InterlockService) Active(now time.Time) []model.Interlock {
	result := make([]model.Interlock, 0)
	for _, value := range s.List(now) {
		if value.Active {
			result = append(result, value)
		}
	}
	return result
}

func (s *InterlockService) Summary(now time.Time) InterlockSummary {
	values := s.List(now)
	active := 0
	for _, value := range values {
		if value.Active {
			active++
		}
	}
	operation := s.plant.Snapshot(now).Operation
	return InterlockSummary{Total: len(values), Active: active, Permit: operation.Permit, UpdatedAt: now.UTC()}
}

func (s *InterlockService) Get(id string, now time.Time) (model.Interlock, bool) {
	for _, value := range s.List(now) {
		if value.ID == id {
			return value, true
		}
	}
	return model.Interlock{}, false
}
