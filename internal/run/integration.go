package run

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wyw14/cry-148/internal/alarm"
	"github.com/wyw14/cry-148/internal/baghouse"
	"github.com/wyw14/cry-148/internal/boiler"
	"github.com/wyw14/cry-148/internal/bypass"
	"github.com/wyw14/cry-148/internal/carbon"
	"github.com/wyw14/cry-148/internal/emission"
	"github.com/wyw14/cry-148/internal/furnace"
	"github.com/wyw14/cry-148/internal/journal"
	"github.com/wyw14/cry-148/internal/model"
	"github.com/wyw14/cry-148/internal/reagent"
)

type Plant struct {
	mu          sync.RWMutex
	coordinator *Coordinator
	train       *furnace.Train
	reagent     *reagent.Plant
	carbon      *carbon.Coordinator
	scheduler   *carbon.Scheduler
	baghouse    *baghouse.Router
	emissions   *emission.Aggregator
	evaluator   *emission.Evaluator
	bypass      *bypass.Coordinator
	alarms      *alarm.Service
	journal     *journal.EventSink
	doseLedger  *journal.DoseLedger
	routes      *RoutePublisher
	assembler   *SnapshotAssembler
	purge       *furnace.PurgeBarrier
	purgeState  *boiler.PurgeTracker
}

func NewPlant(ctx context.Context, dataDirectory string, now time.Time) (*Plant, error) {
	store, err := journal.Open(filepath.Join(dataDirectory, "journal"))
	if err != nil {
		return nil, err
	}
	view := journal.NewStateView()
	sink := journal.NewEventSink(store, view)
	if _, err := sink.Replay(); err != nil {
		return nil, err
	}
	operation := model.NewOperation("Municipal line 1", now)
	route := model.Route{Version: 1, Inlet: "duct-in-1", Compartment: "BF-A", Outlet: "stack-1"}
	var recovered model.Snapshot
	found, err := sink.LoadSnapshot(&recovered)
	if err != nil {
		return nil, err
	}
	if found && recovered.Operation.ID != "" {
		operation = recovered.Operation
		if recovered.Route.Inlet != "" && recovered.Route.Outlet != "" {
			route = recovered.Route
		}
	}
	opener, err := carbon.NewFileOpener(filepath.Join(dataDirectory, "carbon"))
	if err != nil {
		return nil, err
	}
	doseFile, err := os.OpenFile(filepath.Join(dataDirectory, "reagent-dose.bin"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	doseLedger := journal.NewDoseLedger(doseFile)
	recoveredDoses, err := doseLedger.Recover()
	if err != nil {
		doseLedger.Close()
		return nil, err
	}
	compartments := []*baghouse.Compartment{
		baghouse.NewCompartment("BF-A", 128, now),
		baghouse.NewCompartment("BF-B", 128, now),
		baghouse.NewCompartment("BF-C", 128, now),
	}
	plant := &Plant{
		coordinator: NewCoordinator(ctx, operation),
		train:       furnace.NewTrain(now),
		reagent:     reagent.NewPlant("RF-A", "RF-B", 3, now),
		carbon:      carbon.NewCoordinator(opener),
		scheduler:   carbon.NewScheduler(200),
		baghouse:    baghouse.NewRouter(compartments),
		emissions:   emission.NewAggregator(0, 64),
		evaluator:   emission.NewEvaluator(emission.Limits{SO2: 80, NOx: 180, Dust: 20}),
		bypass:      bypass.NewCoordinator(25 * time.Millisecond),
		alarms:      alarm.NewService(128),
		journal:     sink,
		doseLedger:  doseLedger,
		routes:      NewRoutePublisher(route),
		assembler:   NewSnapshotAssembler(),
		purge:       furnace.NewPurgeBarrier("startup", []string{"ID-fan", "FD-fan", "SA-fan"}),
		purgeState:  boiler.NewPurgeTracker(),
	}
	if len(recoveredDoses) > 0 {
		last := recoveredDoses[len(recoveredDoses)-1]
		plant.reagent.Recover(last.FeederID, now)
	}
	for _, name := range []string{"combustion", "reagent", "carbon", "baghouse", "emission"} {
		plant.coordinator.Register(name, now)
	}
	return plant, nil
}

func (p *Plant) Start(loadMW float64, now time.Time) (model.Operation, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	operation := p.coordinator.Machine().Snapshot()
	if operation.Phase == model.PhaseStopped {
		var err error
		operation, err = p.coordinator.Begin(operation.Name, now)
		if err != nil {
			return model.Operation{}, err
		}
	}
	if operation.Phase == model.PhaseIgnition {
		var err error
		operation, err = p.coordinator.Machine().Transition(operation.ID, model.PhaseWarming, now)
		if err != nil {
			return model.Operation{}, err
		}
	}
	if _, err := p.train.SetLoad(loadMW, now); err != nil {
		return model.Operation{}, err
	}
	_ = p.coordinator.Heartbeat("combustion", now)
	operation, err := p.coordinator.Machine().SetLoad(operation.ID, loadMW, 60, now)
	if err != nil {
		return model.Operation{}, err
	}
	operation, err = p.coordinator.Machine().Transition(operation.ID, model.PhaseStable, now)
	if err != nil {
		return model.Operation{}, err
	}
	_, err = p.journal.Record(operation.ID, "run-started", "run", operation, now)
	return operation, err
}

func (p *Plant) BalanceTreatment(so2, dust, flow float64, now time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	operation := p.coordinator.Machine().Snapshot()
	delivery, err := p.reagent.Balance(so2, flow, now)
	if err != nil {
		return err
	}
	if err := p.doseLedger.Append("RF-A", delivery.TotalRate, now); err != nil {
		return err
	}
	_ = p.coordinator.Heartbeat("reagent", now)
	entry := p.scheduler.Plan("CH-A", dust, flow, now)
	doses := make(chan carbon.Dose, 1)
	doses <- carbon.Dose{Hopper: entry.Hopper, Kilograms: entry.Kilograms, RunID: operation.ID, At: now}
	close(doses)
	if err := p.carbon.Run(p.coordinator.Context(), doses); err != nil {
		return err
	}
	_ = p.coordinator.Heartbeat("carbon", now)
	lastDose, doseCount := p.carbon.Snapshot()
	if err := p.baghouse.Dispatch(baghouse.Command{Kind: "route-load", Load: flow, IssuedAt: now}); err != nil {
		return err
	}
	_ = p.coordinator.Heartbeat("baghouse", now)
	_, err = p.journal.Record(operation.ID, "treatment-balanced", "treatment", map[string]any{"schedule": entry, "last_dose": lastDose, "dose_count": doseCount}, now)
	return err
}

func (p *Plant) Ingest(frame emission.AnalyzerFrame, now time.Time) (emission.Evaluation, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	sample := emission.Decode(frame)
	if err := p.emissions.Accept(sample); err != nil {
		return emission.Evaluation{}, err
	}
	_ = p.coordinator.Heartbeat("emission", now)
	aggregate := p.emissions.Summary(now)
	evaluation := p.evaluator.Evaluate(aggregate, now)
	operation := p.coordinator.Machine().Snapshot()
	if _, active := p.alarms.Observe(operation.ID, alarm.Reading{Component: "emission", Code: "so2", Value: aggregate.AverageSO2, Limit: 80, Message: "emission aggregate exceeded configured limits"}, now); active {
		evaluation.Compliant = false
	}
	_, err := p.journal.Record(operation.ID, "emission-evaluated", "emission", evaluation, now)
	return evaluation, err
}

func (p *Plant) Derate(timeout time.Duration, fraction float64, now time.Time) error {
	return p.coordinator.Derate(timeout, func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		operation := p.coordinator.Machine().Snapshot()
		p.train.Derate(fraction, now)
		if _, err := p.coordinator.Machine().Transition(operation.ID, model.PhaseDerated, now); err != nil {
			return err
		}
		_, err := p.journal.Record(operation.ID, "run-derated", "run", map[string]float64{"fraction": fraction}, now)
		return err
	})
}

func (p *Plant) SwitchCompartment(id string, now time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.baghouse.Isolate(id, now); err != nil {
		return err
	}
	active := p.baghouse.ActiveIDs()
	if len(active) == 0 {
		return baghouse.ErrNoActiveCompartment
	}
	route := p.routes.Snapshot()
	route.Version++
	route.Compartment = p.baghouse.Primary()
	if route.Compartment == "" {
		route.Compartment = active[0]
	}
	p.routes.Publish(route)
	operation := p.coordinator.Machine().Snapshot()
	_, err := p.journal.Record(operation.ID, "baghouse-rerouted", "baghouse", route, now)
	return err
}

func (p *Plant) RequestBypass(ctx context.Context, reason, operator string, emergency bool, now time.Time) (bypass.Request, error) {
	p.mu.RLock()
	operation := p.coordinator.Machine().Snapshot()
	request := p.bypass.Request(operation.ID, reason, operator, emergency, now)
	conditions := bypass.Conditions{BaghouseAvailable: len(p.baghouse.ActiveIDs()) > 0, FurnaceStable: p.train.Snapshot().Combustion.Stable, EmissionCompliant: p.evaluator.Last().Compliant, Emergency: emergency}
	p.mu.RUnlock()
	approved, err := p.bypass.Approve(ctx, request.ID, conditions, now)
	if err == nil && p.bypass.Active() {
		p.mu.Lock()
		route := p.routes.Snapshot()
		route.Version++
		route.Bypass = true
		p.routes.Publish(route)
		p.mu.Unlock()
	}
	return approved, err
}

func (p *Plant) Stop(now time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	operation := p.coordinator.Machine().Snapshot()
	if operation.Phase != model.PhasePurging {
		if _, err := p.coordinator.Machine().Transition(operation.ID, model.PhasePurging, now); err != nil {
			return err
		}
	}
	required := []string{"ID-fan", "FD-fan", "SA-fan"}
	round := operation.ID + "-purge"
	p.purge.Reset(round, required)
	p.purgeState.Begin(round, required, now)
	for _, participant := range required {
		complete, err := p.purge.Arrive(round, participant, now)
		if err != nil {
			return err
		}
		p.purgeState.Update(p.purge.Arrived(), complete, now)
	}
	purgeSnapshot := p.purgeState.Snapshot()
	if len(p.purge.Missing()) != 0 || p.purge.Round() != round {
		return errors.New("purge barrier did not complete")
	}
	p.train.Stop(now)
	operation = p.coordinator.Machine().Snapshot()
	if _, err := p.coordinator.Machine().Transition(operation.ID, model.PhaseStopped, now); err != nil {
		return err
	}
	p.coordinator.Stop(now)
	_, err := p.journal.Record(operation.ID, "run-stopped", "run", map[string]any{"operation": operation, "purge": purgeSnapshot}, now)
	return err
}

func (p *Plant) Close() error {
	return p.doseLedger.Close()
}

func (p *Plant) ApplyRecovery(ctx context.Context, action model.RecoveryAction) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	now := action.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	switch action.Command {
	case "hold-safe-state":
		return p.Derate(time.Second, 0.5, now)
	case "verify-bypass-authority":
		p.mu.RLock()
		defer p.mu.RUnlock()
		for _, request := range p.bypass.Requests() {
			if request.Status == bypass.StatusApproved {
				return nil
			}
		}
		return errors.New("bypass route has no approved request")
	}
	if !strings.HasPrefix(action.Command, "isolate-") {
		return errors.New("unsupported recovery command")
	}
	id := strings.TrimPrefix(action.Command, "isolate-")
	switch action.Component {
	case "baghouse":
		return p.SwitchCompartment(id, now)
	case "reagent-feeder":
		_, err := p.ReagentFailure(id, false, now)
		return err
	case "furnace", "boiler":
		return p.Derate(time.Second, 0.5, now)
	default:
		return errors.New("unsupported recovery component")
	}
}

func (p *Plant) Snapshot(now time.Time) model.Snapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.assembler.Assemble(
		p.coordinator.Machine().Snapshot(), p.train.Snapshot(), p.reagent, p.baghouse,
		p.emissions, p.routes.Snapshot(), p.alarms.List(), p.bypass.Requests(), now,
	)
}

func (p *Plant) PersistSnapshot(now time.Time) error {
	snapshot := p.Snapshot(now)
	return p.journal.Snapshot(snapshot)
}

func (p *Plant) Alive() bool {
	return p.coordinator.Alive()
}

func (p *Plant) JournalView() journal.ViewSnapshot {
	return p.journal.View()
}

func (p *Plant) OperationHistory() []model.Operation {
	return p.coordinator.Machine().History()
}

func (p *Plant) Controllers() []ControllerStatus {
	return p.coordinator.Controllers()
}

func (p *Plant) AcknowledgeAlarm(id, operator string, now time.Time) (alarm.Alarm, error) {
	return p.alarms.Acknowledge(id, operator, now)
}

func (p *Plant) Alarm(id string) (alarm.Alarm, bool) {
	return p.alarms.Get(id)
}

func (p *Plant) ReagentFailure(feederID string, transient bool, now time.Time) (reagent.DeliveryState, error) {
	return p.reagent.Failure(feederID, transient, now)
}

func (p *Plant) RecoverReagent(feederID string, now time.Time) (reagent.DeliveryState, error) {
	return p.reagent.Recover(feederID, now)
}

func (p *Plant) BypassRequests() []bypass.Request {
	return p.bypass.Requests()
}

func (p *Plant) Route() model.Route {
	return p.routes.Snapshot()
}

func (p *Plant) InspectBaghouse(values []baghouse.Inspection) (baghouse.InspectionResult, error) {
	result, err := baghouse.Inspect(values)
	if err != nil {
		operation := p.coordinator.Machine().Snapshot()
		p.alarms.Raise(operation.ID, "baghouse", "inspection", err.Error(), alarm.SeverityCritical, time.Now().UTC())
	}
	if err != nil && !result.Derate {
		return result, err
	}
	if result.Derate {
		derateErr := p.Derate(time.Second, 0.6, time.Now().UTC())
		return result, errors.Join(err, derateErr)
	}
	return result, nil
}
