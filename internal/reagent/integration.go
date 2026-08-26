package reagent

import (
	"sync"
	"time"
)

type Plant struct {
	mu          sync.Mutex
	coordinator *Coordinator
	calculator  *DemandCalculator
	primary     string
	secondary   string
}

func NewPlant(primary, secondary string, retryBudget int, now time.Time) *Plant {
	return &Plant{
		coordinator: NewCoordinator([]string{primary, secondary}, retryBudget, now),
		calculator:  NewDemandCalculator(0.5, 80),
		primary:     primary,
		secondary:   secondary,
	}
}

func (p *Plant) Balance(so2, flueFlow float64, now time.Time) (DeliveryState, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	demand := p.calculator.Calculate(so2, flueFlow, 1.15, now)
	primaryRate := demand.CalculatedRate * 0.65
	secondaryRate := demand.CalculatedRate - primaryRate
	if _, err := p.coordinator.SetRate(p.primary, primaryRate, now); err != nil {
		return DeliveryState{}, err
	}
	if _, err := p.coordinator.SetRate(p.secondary, secondaryRate, now); err != nil {
		return DeliveryState{}, err
	}
	return Summarize(p.coordinator.Snapshot(), now), nil
}

func (p *Plant) Failure(feederID string, transient bool, now time.Time) (DeliveryState, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err := p.coordinator.RecordFailure(feederID, transient, now)
	return Summarize(p.coordinator.Snapshot(), now), err
}

func (p *Plant) Recover(feederID string, now time.Time) (DeliveryState, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err := p.coordinator.RecordSuccess(feederID, now)
	return Summarize(p.coordinator.Snapshot(), now), err
}

func (p *Plant) Snapshot(now time.Time) (Demand, []Feeder, DeliveryState) {
	p.mu.Lock()
	defer p.mu.Unlock()
	feeders := p.coordinator.Snapshot()
	return p.calculator.Current(), feeders, Summarize(feeders, now)
}
