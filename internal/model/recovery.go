package model

import (
	"sort"
	"time"
)

type RecoveryAction struct {
	Component string    `json:"component"`
	Priority  int       `json:"priority"`
	Command   string    `json:"command"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type RecoveryPlan struct {
	OperationID string           `json:"operation_id"`
	Actions     []RecoveryAction `json:"actions"`
	SafeLoadMW  float64          `json:"safe_load_mw"`
	Permit      bool             `json:"permit"`
}

func BuildRecovery(snapshot Snapshot, now time.Time) RecoveryPlan {
	plan := RecoveryPlan{
		OperationID: snapshot.Operation.ID,
		SafeLoadMW:  snapshot.Operation.LoadMW,
		Permit:      snapshot.Operation.Permit,
	}
	for _, interlock := range snapshot.Interlocks {
		if !interlock.Active {
			continue
		}
		plan.Actions = append(plan.Actions, RecoveryAction{
			Component: interlock.Source,
			Priority:  100,
			Command:   "hold-safe-state",
			Reason:    interlock.Reason,
			CreatedAt: now.UTC(),
		})
		plan.Permit = false
		if plan.SafeLoadMW > 12 {
			plan.SafeLoadMW = 12
		}
	}
	if snapshot.Route.Bypass {
		plan.Actions = append(plan.Actions, RecoveryAction{
			Component: "bypass",
			Priority:  80,
			Command:   "verify-bypass-authority",
			Reason:    "route is using controlled bypass",
			CreatedAt: now.UTC(),
		})
	}
	for _, equipment := range snapshot.Equipment {
		if equipment.Available {
			continue
		}
		plan.Actions = append(plan.Actions, RecoveryAction{
			Component: equipment.Kind,
			Priority:  60,
			Command:   "isolate-" + equipment.ID,
			Reason:    equipment.Name + " is unavailable",
			CreatedAt: now.UTC(),
		})
	}
	sort.Slice(plan.Actions, func(i, j int) bool {
		if plan.Actions[i].Priority == plan.Actions[j].Priority {
			return plan.Actions[i].Component < plan.Actions[j].Component
		}
		return plan.Actions[i].Priority > plan.Actions[j].Priority
	})
	return plan
}

func NormalizeEquipment(items []Equipment, now time.Time) []Equipment {
	result := append([]Equipment(nil), items...)
	for index := range result {
		if result[index].Mode == "" {
			result[index].Mode = "standby"
		}
		if result[index].UpdatedAt.IsZero() {
			result[index].UpdatedAt = now.UTC()
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Kind == result[j].Kind {
			return result[i].Name < result[j].Name
		}
		return result[i].Kind < result[j].Kind
	})
	return result
}
