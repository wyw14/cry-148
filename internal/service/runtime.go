package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-148/internal/emission"
	"github.com/wyw14/cry-148/internal/model"
	plantRun "github.com/wyw14/cry-148/internal/run"
)

type Runtime struct {
	mu          sync.RWMutex
	plant       *plantRun.Plant
	startedAt   time.Time
	lastRefresh time.Time
	operations  *OperationService
	equipment   *EquipmentService
	interlocks  *InterlockService
	incidents   *IncidentService
	recovery    *RecoveryService
}

func NewRuntime(ctx context.Context, dataDirectory string, now time.Time) (*Runtime, error) {
	plant, err := plantRun.NewPlant(ctx, dataDirectory, now)
	if err != nil {
		return nil, err
	}
	runtime := &Runtime{plant: plant, startedAt: now.UTC()}
	runtime.operations = NewOperationService(plant)
	runtime.equipment = NewEquipmentService(plant)
	runtime.interlocks = NewInterlockService(plant)
	runtime.incidents = NewIncidentService(plant)
	runtime.recovery = NewRecoveryService(plant)
	runtime.refresh(now)
	return runtime, nil
}

func (r *Runtime) Bootstrap(now time.Time) error {
	operation, err := r.operations.Start(24, now)
	if err != nil {
		return err
	}
	if err := r.plant.BalanceTreatment(42, 6, 64000, now); err != nil {
		return err
	}
	for sequence := uint64(1); sequence <= 4; sequence++ {
		captured := now.Add(time.Duration(sequence) * time.Second)
		_, err := r.plant.Ingest(emission.AnalyzerFrame{
			Sequence: sequence, Batch: "BOOT-1", Captured: captured, Received: captured.Add(75 * time.Millisecond),
			SO2: 42 + float64(sequence), NOx: 116 + float64(sequence), Dust: 5 + float64(sequence)/2,
		}, captured)
		if err != nil {
			return err
		}
	}
	if operation.ID == "" {
		return errors.New("bootstrap did not create an operation")
	}
	r.refresh(now.Add(5 * time.Second))
	return r.plant.PersistSnapshot(now.Add(5 * time.Second))
}

func (r *Runtime) refresh(now time.Time) model.Snapshot {
	snapshot := r.plant.Snapshot(now)
	r.mu.Lock()
	r.lastRefresh = now.UTC()
	r.mu.Unlock()
	return snapshot
}

func (r *Runtime) Snapshot(now time.Time) model.Snapshot {
	return r.refresh(now).Clone()
}

func (r *Runtime) Health(now time.Time) Health {
	r.mu.RLock()
	lastRefresh := r.lastRefresh
	startedAt := r.startedAt
	r.mu.RUnlock()
	alive := r.plant.Alive()
	status := "ok"
	if !alive {
		status = "stopped"
	}
	return Health{Status: status, Alive: alive, StartedAt: startedAt, LastRefresh: lastRefresh, CheckedAt: now.UTC()}
}

type Health struct {
	Status      string    `json:"status"`
	Alive       bool      `json:"alive"`
	StartedAt   time.Time `json:"started_at"`
	LastRefresh time.Time `json:"last_refresh"`
	CheckedAt   time.Time `json:"checked_at"`
}

func (r *Runtime) Operations() *OperationService {
	return r.operations
}

func (r *Runtime) Equipment() *EquipmentService {
	return r.equipment
}

func (r *Runtime) Interlocks() *InterlockService {
	return r.interlocks
}

func (r *Runtime) Incidents() *IncidentService {
	return r.incidents
}

func (r *Runtime) Recovery() *RecoveryService {
	return r.recovery
}

func (r *Runtime) Plant() *plantRun.Plant {
	return r.plant
}

func (r *Runtime) Close() error {
	return r.plant.Close()
}
