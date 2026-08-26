package furnace

import (
	"time"

	"github.com/wyw14/cry-148/internal/boiler"
	"github.com/wyw14/cry-148/internal/grate"
)

type TrainState struct {
	Combustion   State                `json:"combustion"`
	Grate        grate.State          `json:"grate"`
	Boiler       boiler.State         `json:"boiler"`
	Heat         boiler.HeatBalance   `json:"heat"`
	HeatHistory  []boiler.HeatBalance `json:"heat_history"`
	GrateRecent  []grate.Telemetry    `json:"grate_recent"`
	GrateAverage float64              `json:"grate_average"`
	GratePeak    float64              `json:"grate_peak"`
}

type Train struct {
	furnace *Controller
	grate   *grate.Controller
	boiler  *boiler.Controller
	heat    *boiler.HeatTracker
	startup grate.LoadProfile
	derate  grate.LoadProfile
	history *grate.History
}

func NewTrain(now time.Time) *Train {
	return &Train{
		furnace: NewController(now),
		grate:   grate.NewController(1.2, now),
		boiler:  boiler.NewController(now),
		heat:    boiler.NewHeatTracker(120),
		startup: grate.DefaultStartupProfile(),
		derate:  grate.DefaultDerateProfile(),
		history: grate.NewHistory(120),
	}
}

func (t *Train) SetLoad(loadMW float64, now time.Time) (TrainState, error) {
	combustion, err := t.furnace.SetLoad(loadMW, now)
	if err != nil {
		return t.Snapshot(), err
	}
	profileTarget := t.startup.Target(10 * time.Minute)
	if combustion.FeedRate < profileTarget {
		profileTarget = combustion.FeedRate
	}
	if err := t.grate.SetTarget(profileTarget, now); err != nil {
		return t.Snapshot(), err
	}
	grateState := t.grate.Step(time.Second, now)
	t.history.Record(grate.Telemetry{Speed: grateState.Speed, BedDepth: grateState.BedDepth, MotorAmps: grateState.Speed * 0.42, Temperature: combustion.Temperature, RecordedAt: now})
	boilerState, err := t.boiler.AcceptLoad(loadMW, combustion.Temperature, now)
	if err != nil {
		return t.Snapshot(), err
	}
	heat := t.heat.Update(loadMW, boilerState.SteamFlow*0.42, now)
	return t.snapshotWith(combustion, grateState, boilerState, heat), nil
}

func (t *Train) Derate(fraction float64, now time.Time) TrainState {
	combustion := t.furnace.Derate(fraction, now)
	profileTarget := t.derate.Target(3 * time.Minute)
	if combustion.FeedRate < profileTarget {
		profileTarget = combustion.FeedRate
	}
	t.grate.SetTarget(profileTarget, now)
	grateState := t.grate.Step(time.Second, now)
	t.history.Record(grate.Telemetry{Speed: grateState.Speed, BedDepth: grateState.BedDepth, MotorAmps: grateState.Speed * 0.38, Temperature: combustion.Temperature, RecordedAt: now})
	boilerState, _ := t.boiler.AcceptLoad(combustion.TargetMW, combustion.Temperature, now)
	heat := t.heat.Update(combustion.TargetMW, boilerState.SteamFlow*0.42, now)
	return t.snapshotWith(combustion, grateState, boilerState, heat)
}

func (t *Train) Stop(now time.Time) TrainState {
	combustion := t.furnace.Stop(now)
	grateState := t.grate.EmergencyStop(now)
	t.history.Record(grate.Telemetry{Speed: grateState.Speed, BedDepth: grateState.BedDepth, Temperature: combustion.Temperature, RecordedAt: now})
	boilerState, _ := t.boiler.AcceptLoad(0, combustion.Temperature, now)
	heat := t.heat.Update(0, 0, now)
	return t.snapshotWith(combustion, grateState, boilerState, heat)
}

func (t *Train) snapshotWith(combustion State, grateState grate.State, boilerState boiler.State, heat boiler.HeatBalance) TrainState {
	peak, _ := t.history.PeakTemperature()
	return TrainState{
		Combustion:   combustion,
		Grate:        grateState,
		Boiler:       boilerState,
		Heat:         heat,
		HeatHistory:  t.heat.History(),
		GrateRecent:  t.history.Recent(12),
		GrateAverage: t.history.AverageSpeed(),
		GratePeak:    peak,
	}
}

func (t *Train) Snapshot() TrainState {
	return t.snapshotWith(t.furnace.Snapshot(), t.grate.Snapshot(), t.boiler.Snapshot(), t.heat.Current())
}
