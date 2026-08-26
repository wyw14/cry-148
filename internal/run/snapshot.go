package run

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-148/internal/alarm"
	"github.com/wyw14/cry-148/internal/baghouse"
	"github.com/wyw14/cry-148/internal/bypass"
	"github.com/wyw14/cry-148/internal/emission"
	"github.com/wyw14/cry-148/internal/furnace"
	"github.com/wyw14/cry-148/internal/model"
	"github.com/wyw14/cry-148/internal/reagent"
)

type SnapshotAssembler struct{}

func NewSnapshotAssembler() *SnapshotAssembler {
	return &SnapshotAssembler{}
}

func (a *SnapshotAssembler) Assemble(
	operation model.Operation,
	train furnace.TrainState,
	reagents *reagent.Plant,
	router *baghouse.Router,
	aggregator *emission.Aggregator,
	route model.Route,
	alarms []alarm.Alarm,
	requests []bypass.Request,
	now time.Time,
) model.Snapshot {
	snapshot := model.NewSnapshot(now)
	snapshot.Operation = operation
	snapshot.Route = route
	snapshot.Equipment = a.equipment(train, reagents, router, now)
	snapshot.Interlocks = a.interlocks(train, route, requests, now)
	snapshot.Incidents = a.incidents(operation.ID, alarms)
	for _, reading := range aggregator.Accepted() {
		snapshot.Emissions = append(snapshot.Emissions, model.NewEmissionSample(
			reading.Sequence, reading.Batch, reading.CapturedAt, reading.ReceivedAt,
			reading.SO2, reading.NOx, reading.Dust,
		))
	}
	snapshot.EmissionWatermark = aggregator.Watermark()
	snapshot.Operation.Permit = model.PermitAllowed(snapshot.Operation.Phase, route, snapshot.Interlocks)
	return snapshot
}

func (a *SnapshotAssembler) equipment(train furnace.TrainState, reagents *reagent.Plant, router *baghouse.Router, now time.Time) []model.Equipment {
	items := make([]model.Equipment, 0)
	furnaceEquipment := model.NewEquipment("furnace", "Combustion chamber", 60, now)
	furnaceEquipment.ID = "FURNACE-1"
	furnaceEquipment = furnaceEquipment.WithTelemetry(train.Combustion.Mode, train.Combustion.Temperature, train.Combustion.Draft, now)
	items = append(items, furnaceEquipment)
	boilerEquipment := model.NewEquipment("boiler", "Waste heat boiler", 65, now)
	boilerEquipment.ID = "BOILER-1"
	boilerEquipment = boilerEquipment.WithTelemetry(train.Boiler.Mode, train.Boiler.FlueOutlet, train.Boiler.SteamPressure, now)
	items = append(items, boilerEquipment)
	_, feeders, _ := reagents.Snapshot(now)
	for _, feeder := range feeders {
		item := model.NewEquipment("reagent-feeder", feeder.ID, 80, now)
		item.ID = feeder.ID
		item.Available = feeder.Status != "failed"
		item = item.WithTelemetry(feeder.Status, 0, feeder.Rate, now)
		items = append(items, item)
	}
	for _, compartment := range router.Snapshots() {
		item := model.NewEquipment("baghouse", compartment.ID, 100, now)
		item.ID = compartment.ID
		item.Available = compartment.Active && !compartment.Isolated
		item = item.WithTelemetry(compartment.LastCommand, 0, compartment.Differential, now)
		items = append(items, item)
	}
	return model.NormalizeEquipment(items, now)
}

func (a *SnapshotAssembler) interlocks(train furnace.TrainState, route model.Route, requests []bypass.Request, now time.Time) []model.Interlock {
	values := make([]model.Interlock, 0, 3)
	combustion := model.NewInterlock("Combustion envelope", "furnace")
	combustion.ID = "INT-COMBUSTION"
	combustion = combustion.Set(!train.Combustion.Stable, "combustion is outside the stable envelope", now)
	values = append(values, combustion)
	baghouseRoute := model.NewInterlock("Gas treatment route", "baghouse")
	baghouseRoute.ID = "INT-ROUTE"
	baghouseRoute = baghouseRoute.Set(route.Compartment == "" && !route.Bypass, "no gas treatment route is selected", now)
	values = append(values, baghouseRoute)
	bypassApproval := model.NewInterlock("Bypass approval", "bypass")
	bypassApproval.ID = "INT-BYPASS"
	approved := false
	for _, request := range requests {
		approved = approved || request.Status == bypass.StatusApproved
	}
	bypassApproval = bypassApproval.Set(route.Bypass && !approved, "bypass route has no active approval", now)
	values = append(values, bypassApproval)
	return values
}

func (a *SnapshotAssembler) incidents(operationID string, alarms []alarm.Alarm) []model.Incident {
	result := make([]model.Incident, 0, len(alarms))
	for _, value := range alarms {
		incident := model.NewIncident(operationID, value.ID, fmt.Sprintf("%s: %s", value.Component, value.Message), string(value.Severity), value.CreatedAt)
		incident.ID = value.ID
		if value.Acknowledged {
			incident = incident.Acknowledge(value.AcknowledgedBy, value.UpdatedAt)
		}
		result = append(result, incident)
	}
	return result
}
