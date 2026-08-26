package service

import (
	"errors"
	"sort"
	"time"

	"github.com/wyw14/cry-148/internal/alarm"
	"github.com/wyw14/cry-148/internal/model"
	plantRun "github.com/wyw14/cry-148/internal/run"
)

var ErrIncidentNotFound = errors.New("incident not found")

type IncidentService struct {
	plant *plantRun.Plant
}

func NewIncidentService(plant *plantRun.Plant) *IncidentService {
	return &IncidentService{plant: plant}
}

func (s *IncidentService) List(now time.Time) []model.Incident {
	values := s.plant.Snapshot(now).Incidents
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.After(values[j].CreatedAt) })
	return values
}

func (s *IncidentService) Get(id string, now time.Time) (model.Incident, bool) {
	for _, value := range s.List(now) {
		if value.ID == id {
			return value, true
		}
	}
	return model.Incident{}, false
}

func (s *IncidentService) Acknowledge(id, operator string, now time.Time) (model.Incident, error) {
	value, err := s.plant.AcknowledgeAlarm(id, operator, now)
	if errors.Is(err, alarm.ErrAlarmNotFound) {
		return model.Incident{}, ErrIncidentNotFound
	}
	if err != nil {
		return model.Incident{}, err
	}
	incident := model.NewIncident(value.OperationID, value.ID, value.Component+": "+value.Message, string(value.Severity), value.CreatedAt)
	incident.ID = value.ID
	return incident.Acknowledge(operator, now), nil
}

func (s *IncidentService) OpenCount(now time.Time) int {
	count := 0
	for _, value := range s.List(now) {
		if !value.Acknowledged {
			count++
		}
	}
	return count
}

func (s *IncidentService) Alarm(id string) (alarm.Alarm, bool) {
	return s.plant.Alarm(id)
}
