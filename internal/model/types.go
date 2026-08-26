package model

import (
	"time"

	"github.com/google/uuid"
)

type RunPhase string

const (
	PhaseIgnition RunPhase = "ignition"
	PhaseWarming  RunPhase = "warming"
	PhaseStable   RunPhase = "stable"
	PhaseDerated  RunPhase = "derated"
	PhasePurging  RunPhase = "purging"
	PhaseStopped  RunPhase = "stopped"
)

type Operation struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phase     RunPhase  `json:"phase"`
	LoadMW    float64   `json:"load_mw"`
	Permit    bool      `json:"permit"`
	Revision  string    `json:"revision"`
	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewOperation(name string, now time.Time) Operation {
	return Operation{
		ID:        uuid.NewString(),
		Name:      name,
		Phase:     PhaseIgnition,
		Revision:  uuid.NewString(),
		StartedAt: now.UTC(),
		UpdatedAt: now.UTC(),
	}
}

func (o Operation) WithPhase(phase RunPhase, now time.Time) Operation {
	o.Phase = phase
	o.UpdatedAt = now.UTC()
	o.Revision = uuid.NewString()
	return o
}

func (o Operation) WithLoad(load float64, now time.Time) Operation {
	o.LoadMW = load
	o.UpdatedAt = now.UTC()
	o.Revision = uuid.NewString()
	return o
}

type Equipment struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	Available   bool      `json:"available"`
	Mode        string    `json:"mode"`
	Capacity    float64   `json:"capacity"`
	Temperature float64   `json:"temperature"`
	Pressure    float64   `json:"pressure"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewEquipment(kind, name string, capacity float64, now time.Time) Equipment {
	return Equipment{
		ID:        uuid.NewString(),
		Kind:      kind,
		Name:      name,
		Available: true,
		Mode:      "standby",
		Capacity:  capacity,
		UpdatedAt: now.UTC(),
	}
}

func (e Equipment) WithTelemetry(mode string, temperature, pressure float64, now time.Time) Equipment {
	e.Mode = mode
	e.Temperature = temperature
	e.Pressure = pressure
	e.UpdatedAt = now.UTC()
	return e
}

type Interlock struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Active    bool      `json:"active"`
	Reason    string    `json:"reason"`
	Source    string    `json:"source"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewInterlock(name, source string) Interlock {
	return Interlock{ID: uuid.NewString(), Name: name, Source: source}
}

func (i Interlock) Set(active bool, reason string, now time.Time) Interlock {
	i.Active = active
	i.Reason = reason
	i.UpdatedAt = now.UTC()
	return i
}

type Incident struct {
	ID             string    `json:"id"`
	AlarmID        string    `json:"alarm_id"`
	OperationID    string    `json:"operation_id"`
	Title          string    `json:"title"`
	Severity       string    `json:"severity"`
	Acknowledged   bool      `json:"acknowledged"`
	AcknowledgedBy string    `json:"acknowledged_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func NewIncident(operationID, alarmID, title, severity string, now time.Time) Incident {
	return Incident{
		ID:          uuid.NewString(),
		OperationID: operationID,
		AlarmID:     alarmID,
		Title:       title,
		Severity:    severity,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}
}

func (i Incident) Acknowledge(operator string, now time.Time) Incident {
	i.Acknowledged = true
	i.AcknowledgedBy = operator
	i.UpdatedAt = now.UTC()
	return i
}

type EmissionSample struct {
	ID         string    `json:"id"`
	Sequence   uint64    `json:"sequence"`
	Batch      string    `json:"batch"`
	CapturedAt time.Time `json:"captured_at"`
	ReceivedAt time.Time `json:"received_at"`
	SO2        float64   `json:"so2"`
	NOx        float64   `json:"nox"`
	Dust       float64   `json:"dust"`
}

func NewEmissionSample(sequence uint64, batch string, captured, received time.Time, so2, nox, dust float64) EmissionSample {
	return EmissionSample{
		ID:         uuid.NewString(),
		Sequence:   sequence,
		Batch:      batch,
		CapturedAt: captured.UTC(),
		ReceivedAt: received.UTC(),
		SO2:        so2,
		NOx:        nox,
		Dust:       dust,
	}
}

type Route struct {
	Version     uint64 `json:"version"`
	Inlet       string `json:"inlet"`
	Compartment string `json:"compartment"`
	Outlet      string `json:"outlet"`
	Bypass      bool   `json:"bypass"`
}

type Snapshot struct {
	Revision          string           `json:"revision"`
	Operation         Operation        `json:"operation"`
	Equipment         []Equipment      `json:"equipment"`
	Interlocks        []Interlock      `json:"interlocks"`
	Incidents         []Incident       `json:"incidents"`
	Emissions         []EmissionSample `json:"emissions"`
	EmissionWatermark uint64           `json:"emission_watermark"`
	Route             Route            `json:"route"`
	CapturedAt        time.Time        `json:"captured_at"`
}

func NewSnapshot(now time.Time) Snapshot {
	return Snapshot{Revision: uuid.NewString(), CapturedAt: now.UTC()}
}

func (s Snapshot) Clone() Snapshot {
	s.Equipment = append([]Equipment(nil), s.Equipment...)
	s.Interlocks = append([]Interlock(nil), s.Interlocks...)
	s.Incidents = append([]Incident(nil), s.Incidents...)
	s.Emissions = append([]EmissionSample(nil), s.Emissions...)
	return s
}
