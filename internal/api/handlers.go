package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-148/internal/baghouse"
	"github.com/wyw14/cry-148/internal/service"
)

type Handlers struct {
	runtime *service.Runtime
}

func NewHandlers(runtime *service.Runtime) *Handlers {
	return &Handlers{runtime: runtime}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	health := h.runtime.Health(time.Now().UTC())
	status := http.StatusOK
	if !health.Alive {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, health)
}

func (h *Handlers) Dashboard(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, buildDashboard(h.runtime, time.Now().UTC()))
}

func (h *Handlers) Operations(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, buildOperationView(h.runtime, time.Now().UTC(), parseLimit(r, 100)))
}

type startRequest struct {
	LoadMW float64 `json:"load_mw"`
}

func (h *Handlers) Start(w http.ResponseWriter, r *http.Request) {
	var request startRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err)
		return
	}
	operation, err := h.runtime.Operations().Start(request.LoadMW, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusConflict, "start_failed", err)
		return
	}
	writeJSON(w, http.StatusAccepted, operation)
}

type derateRequest struct {
	Fraction  float64 `json:"fraction"`
	TimeoutMS int64   `json:"timeout_ms"`
}

func (h *Handlers) Derate(w http.ResponseWriter, r *http.Request) {
	var request derateRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err)
		return
	}
	if request.TimeoutMS <= 0 {
		request.TimeoutMS = 1000
	}
	operation, err := h.runtime.Operations().Derate(request.Fraction, time.Duration(request.TimeoutMS)*time.Millisecond, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusConflict, "derate_failed", err)
		return
	}
	writeJSON(w, http.StatusOK, operation)
}

func (h *Handlers) Stop(w http.ResponseWriter, r *http.Request) {
	operation, err := h.runtime.Operations().Stop(time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusConflict, "stop_failed", err)
		return
	}
	writeJSON(w, http.StatusOK, operation)
}

func (h *Handlers) Equipment(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, buildEquipmentView(h.runtime, time.Now().UTC()))
}

func (h *Handlers) EquipmentItem(w http.ResponseWriter, r *http.Request) {
	value, ok := h.runtime.Equipment().Get(chi.URLParam(r, "id"), time.Now().UTC())
	if !ok {
		writeError(w, http.StatusNotFound, "equipment_not_found", errors.New("equipment not found"))
		return
	}
	writeJSON(w, http.StatusOK, value)
}

func (h *Handlers) IsolateBaghouse(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.runtime.Equipment().IsolateBaghouse(id, time.Now().UTC()); err != nil {
		writeError(w, http.StatusConflict, "isolate_failed", err)
		return
	}
	writeJSON(w, http.StatusOK, buildEquipmentView(h.runtime, time.Now().UTC()))
}

type baghouseInspectionRequest struct {
	Items []baghouse.Inspection `json:"items"`
}

func (h *Handlers) InspectBaghouse(w http.ResponseWriter, r *http.Request) {
	var request baghouseInspectionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err)
		return
	}
	result, err := h.runtime.Equipment().InspectBaghouse(request.Items)
	if err != nil {
		writeError(w, http.StatusConflict, "inspection_failed", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type reagentFailureRequest struct {
	Transient bool `json:"transient"`
}

func (h *Handlers) ReagentFailure(w http.ResponseWriter, r *http.Request) {
	var request reagentFailureRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err)
		return
	}
	state, err := h.runtime.Equipment().RecordReagentFailure(chi.URLParam(r, "id"), request.Transient, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusConflict, "reagent_failure", err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h *Handlers) ReagentRecover(w http.ResponseWriter, r *http.Request) {
	state, err := h.runtime.Equipment().RecoverReagent(chi.URLParam(r, "id"), time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusConflict, "reagent_recovery", err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h *Handlers) Interlocks(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	writeJSON(w, http.StatusOK, map[string]any{
		"items":   h.runtime.Interlocks().List(now),
		"active":  h.runtime.Interlocks().Active(now),
		"summary": h.runtime.Interlocks().Summary(now),
	})
}

func (h *Handlers) InterlockItem(w http.ResponseWriter, r *http.Request) {
	value, ok := h.runtime.Interlocks().Get(chi.URLParam(r, "id"), time.Now().UTC())
	if !ok {
		writeError(w, http.StatusNotFound, "interlock_not_found", errors.New("interlock not found"))
		return
	}
	writeJSON(w, http.StatusOK, value)
}

func (h *Handlers) Incidents(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	items := h.runtime.Incidents().List(now)
	limit := parseLimit(r, 100)
	if len(items) > limit {
		items = items[:limit]
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"open":  h.runtime.Incidents().OpenCount(now),
	})
}

func (h *Handlers) IncidentItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	incident, ok := h.runtime.Incidents().Get(id, time.Now().UTC())
	if !ok {
		writeError(w, http.StatusNotFound, "incident_not_found", service.ErrIncidentNotFound)
		return
	}
	alarmValue, _ := h.runtime.Incidents().Alarm(id)
	writeJSON(w, http.StatusOK, map[string]any{"incident": incident, "alarm": alarmValue})
}

type acknowledgeRequest struct {
	Operator string `json:"operator"`
}

func (h *Handlers) Acknowledge(w http.ResponseWriter, r *http.Request) {
	var request acknowledgeRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err)
		return
	}
	incident, err := h.runtime.Incidents().Acknowledge(chi.URLParam(r, "id"), request.Operator, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusNotFound, "incident_not_found", err)
		return
	}
	writeJSON(w, http.StatusOK, incident)
}

type bypassRequest struct {
	Reason    string `json:"reason"`
	Operator  string `json:"operator"`
	Emergency bool   `json:"emergency"`
}

func (h *Handlers) Bypass(w http.ResponseWriter, r *http.Request) {
	var request bypassRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err)
		return
	}
	value, err := h.runtime.Operations().RequestBypass(context.Background(), request.Reason, request.Operator, request.Emergency, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusConflict, "bypass_failed", err)
		return
	}
	writeJSON(w, http.StatusAccepted, value)
}

func (h *Handlers) BypassRequests(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.runtime.Operations().BypassRequests())
}

func (h *Handlers) RecoveryPlan(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.runtime.Recovery().Plan(time.Now().UTC()))
}

func (h *Handlers) RecoveryExecute(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	result := h.runtime.Recovery().Execute(ctx, time.Now().UTC())
	if err := result.Error(); err != nil {
		writeError(w, http.StatusConflict, "recovery_incomplete", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func parseLimit(r *http.Request, fallback int) int {
	value, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || value < 1 {
		return fallback
	}
	if value > 500 {
		return 500
	}
	return value
}
