package alarm

import (
	"testing"
	"time"
)

// makeAlarm builds a distinct alarm so overwritten slots are detectable by ID.
func makeAlarm(t *testing.T, ring *Ring, id, component string) Alarm {
	t.Helper()
	before := time.Date(2026, 8, 27, 0, 0, 0, 0, time.UTC)
	// NewAlarm mints its own uuid; capture it via Add's return value.
	value := NewAlarm("op-1", component, "code-"+id, "msg-"+id, SeverityCritical, before)
	value.ID = id // pin a stable, human-named ID for the test
	return ring.Add(value)
}

// TestRing_AddEvictsOverwrittenID reproduces the reported defect: once the
// ring wraps, the oldest alarm's slot is reused. Before the fix the index
// still pointed the evicted alarm's ID at that slot, so Get("old") returned
// the brand-new alarm now living there — and Acknowledge("old", ...) tagged
// the wrong (current bypass) alarm as acknowledged.
func TestRing_AddEvictsOverwrittenID(t *testing.T) {
	const capacity = 3
	ring := NewRing(capacity)

	// Fill exactly one cycle.
	oldest := makeAlarm(t, ring, "alarm-1", "furnace")
	mid := makeAlarm(t, ring, "alarm-2", "boiler")
	newest := makeAlarm(t, ring, "alarm-3", "grate")

	// All three are live and resolvable right now.
	for _, live := range []Alarm{oldest, mid, newest} {
		got, ok := ring.Get(live.ID)
		if !ok {
			t.Fatalf("live alarm %s not found before wrap", live.ID)
		}
		if got.ID != live.ID {
			t.Fatalf("identity mismatch for %s: got %s", live.ID, got.ID)
		}
	}

	// Wrap the ring: this overwrites alarm-1's slot with a brand-new alarm.
	overwrite := makeAlarm(t, ring, "alarm-4", "bypass")

	// alarm-4 must resolve to itself.
	if got, ok := ring.Get(overwrite.ID); !ok || got.ID != overwrite.ID {
		t.Fatalf("new alarm %s not correctly indexed after wrap: ok=%v got=%+v", overwrite.ID, ok, got)
	}

	// The evicted alarm-1 must NOT resolve. The old bug returned alarm-4 here
	// (the slot's new occupant) — a completely different alarm.
	if got, ok := ring.Get(oldest.ID); ok {
		t.Fatalf("evicted alarm %s still resolvable, returned %+v — identity index corrupt", oldest.ID, got)
	}

	// The still-live alarms must remain correct.
	for _, live := range []Alarm{mid, newest} {
		if got, ok := ring.Get(live.ID); !ok || got.ID != live.ID {
			t.Fatalf("live alarm %s lost after wrap: ok=%v got=%+v", live.ID, ok, got)
		}
	}

	// Confirming the evicted alarm must fail and must NOT touch any current alarm.
	if _, err := ring.Acknowledge(oldest.ID, "operator-1", time.Now().UTC()); err != ErrAlarmNotFound {
		t.Fatalf("Acknowledge of evicted alarm %s should return ErrAlarmNotFound, got err=%v", oldest.ID, err)
	}
	// Specifically, the bypass alarm that now occupies the recycled slot must
	// NOT have been acknowledged as a side effect.
	if got, ok := ring.Get(overwrite.ID); !ok {
		t.Fatalf("bypass alarm %s disappeared after failed ack", overwrite.ID)
	} else if got.Acknowledged {
		t.Fatalf("bypass alarm %s was wrongly acknowledged by stale ack of %s", overwrite.ID, oldest.ID)
	}
}

// TestRing_AcknowledgeRespectsIdentity ensures Acknowledge only mutates the
// alarm whose ID matches, even if multiple alarms have shared the same slot
// over time.
func TestRing_AcknowledgeRespectsIdentity(t *testing.T) {
	ring := NewRing(2)

	first := makeAlarm(t, ring, "ack-1", "furnace")
	second := makeAlarm(t, ring, "ack-2", "boiler")
	// Overwrites first's slot.
	third := makeAlarm(t, ring, "ack-3", "bypass")

	// Acknowledging the overwritten first must fail, not ack third.
	if _, err := ring.Acknowledge(first.ID, "op", time.Now().UTC()); err != ErrAlarmNotFound {
		t.Fatalf("expected ErrAlarmNotFound for evicted %s, got %v", first.ID, err)
	}
	got, ok := ring.Get(third.ID)
	if !ok {
		t.Fatalf("third alarm %s missing", third.ID)
	}
	if got.Acknowledged {
		t.Fatalf("third alarm %s was acknowledged via stale id %s", third.ID, first.ID)
	}

	// Acknowledging a genuinely live alarm still works and only affects it.
	if _, err := ring.Acknowledge(second.ID, "op", time.Now().UTC()); err != nil {
		t.Fatalf("Acknowledge of live %s failed: %v", second.ID, err)
	}
	gotSecond, ok := ring.Get(second.ID)
	if !ok || !gotSecond.Acknowledged {
		t.Fatalf("second alarm %s not acknowledged", second.ID)
	}
	gotThird, _ := ring.Get(third.ID)
	if gotThird.Acknowledged {
		t.Fatalf("third alarm %s wrongly acknowledged while acking %s", third.ID, second.ID)
	}
}
