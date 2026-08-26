package api

import (
	"time"

	"github.com/wyw14/cry-148/internal/journal"
	"github.com/wyw14/cry-148/internal/model"
	plantRun "github.com/wyw14/cry-148/internal/run"
	"github.com/wyw14/cry-148/internal/service"
)

type Dashboard struct {
	Operation         model.Operation             `json:"operation"`
	Route             model.Route                 `json:"route"`
	Equipment         []model.Equipment           `json:"equipment"`
	Interlocks        []model.Interlock           `json:"interlocks"`
	Incidents         []model.Incident            `json:"incidents"`
	Emissions         []model.EmissionSample      `json:"emissions"`
	EmissionWatermark uint64                      `json:"emission_watermark"`
	Controllers       []plantRun.ControllerStatus `json:"controllers"`
	Journal           journal.ViewSnapshot        `json:"journal"`
	InterlockView     service.InterlockSummary    `json:"interlock_summary"`
	OpenIncidents     int                         `json:"open_incidents"`
	GeneratedAt       time.Time                   `json:"generated_at"`
}

func buildDashboard(runtime *service.Runtime, now time.Time) Dashboard {
	snapshot := runtime.Snapshot(now)
	return Dashboard{
		Operation:         snapshot.Operation,
		Route:             snapshot.Route,
		Equipment:         snapshot.Equipment,
		Interlocks:        snapshot.Interlocks,
		Incidents:         snapshot.Incidents,
		Emissions:         snapshot.Emissions,
		EmissionWatermark: snapshot.EmissionWatermark,
		Controllers:       runtime.Plant().Controllers(),
		Journal:           runtime.Plant().JournalView(),
		InterlockView:     runtime.Interlocks().Summary(now),
		OpenIncidents:     runtime.Incidents().OpenCount(now),
		GeneratedAt:       now.UTC(),
	}
}

type operationView struct {
	Current model.Operation   `json:"current"`
	History []model.Operation `json:"history"`
	Route   model.Route       `json:"route"`
}

func buildOperationView(runtime *service.Runtime, now time.Time, limit int) operationView {
	history := runtime.Operations().List()
	if len(history) > limit {
		history = history[len(history)-limit:]
	}
	return operationView{
		Current: runtime.Operations().Current(now),
		History: history,
		Route:   runtime.Operations().Route(),
	}
}

type equipmentView struct {
	Items     []model.Equipment `json:"items"`
	FurnaceMW float64           `json:"furnace_capacity_mw"`
	BoilerMW  float64           `json:"boiler_capacity_mw"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func buildEquipmentView(runtime *service.Runtime, now time.Time) equipmentView {
	return equipmentView{
		Items:     runtime.Equipment().List(now),
		FurnaceMW: runtime.Equipment().Capacity("furnace", now),
		BoilerMW:  runtime.Equipment().Capacity("boiler", now),
		UpdatedAt: now.UTC(),
	}
}
