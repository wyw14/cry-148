package furnace

import (
	"testing"
	"time"
)

func TestPurgeBarrierDuplicateArrivalDoesNotComplete(t *testing.T) {
	now := time.Date(2026, 8, 27, 10, 0, 0, 0, time.UTC)
	barrier := NewPurgeBarrier("op-purge", []string{"ID-fan", "FD-fan", "SA-fan"})

	// ID-fan arrives, then retries, leaving two arrival events for the same fan.
	if _, err := barrier.Arrive("op-purge", "ID-fan", now); err != nil {
		t.Fatalf("first ID-fan arrival: %v", err)
	}
	complete, err := barrier.Arrive("op-purge", "ID-fan", now.Add(time.Second))
	if err != nil {
		t.Fatalf("retry ID-fan arrival: %v", err)
	}
	if complete {
		t.Fatalf("duplicate arrival from one fan must not complete the barrier")
	}

	// FD-fan arrives. With the buggy event counter this would push the count to
	// 3 == len(required) and report completion even though SA-fan never started.
	complete, err = barrier.Arrive("op-purge", "FD-fan", now.Add(2*time.Second))
	if err != nil {
		t.Fatalf("FD-fan arrival: %v", err)
	}
	if complete {
		t.Fatalf("barrier completed with SA-fan still missing; duplicate arrival was counted as a distinct participant")
	}

	if missing := barrier.Missing(); len(missing) != 1 || missing[0] != "SA-fan" {
		t.Fatalf("expected only SA-fan missing, got %v", missing)
	}
	if arrived := barrier.Arrived(); len(arrived) != 2 {
		t.Fatalf("expected two distinct arrivals, got %v", arrived)
	}

	// SA-fan finally starts and arrives; now the barrier completes.
	complete, err = barrier.Arrive("op-purge", "SA-fan", now.Add(3*time.Second))
	if err != nil {
		t.Fatalf("SA-fan arrival: %v", err)
	}
	if !complete {
		t.Fatalf("barrier should complete once every required fan has arrived")
	}
}

func TestPurgeBarrierUnknownParticipantRejected(t *testing.T) {
	now := time.Now().UTC()
	barrier := NewPurgeBarrier("op-purge", []string{"ID-fan", "FD-fan", "SA-fan"})

	if _, err := barrier.Arrive("op-purge", "ID-fan", now); err != nil {
		t.Fatalf("ID-fan arrival: %v", err)
	}
	if _, err := barrier.Arrive("op-purge", "ghost-fan", now); err != ErrUnknownParticipant {
		t.Fatalf("expected ErrUnknownParticipant for unknown participant, got %v", err)
	}
}

func TestPurgeBarrierRoundMismatch(t *testing.T) {
	now := time.Now().UTC()
	barrier := NewPurgeBarrier("op-purge", []string{"ID-fan", "FD-fan", "SA-fan"})

	if _, err := barrier.Arrive("stale-round", "ID-fan", now); err == nil {
		t.Fatalf("expected error for stale purge round")
	}
}

func TestPurgeBarrierResetClearsArrivals(t *testing.T) {
	now := time.Now().UTC()
	barrier := NewPurgeBarrier("round-1", []string{"ID-fan", "FD-fan", "SA-fan"})
	if _, err := barrier.Arrive("round-1", "ID-fan", now); err != nil {
		t.Fatalf("ID-fan arrival: %v", err)
	}

	barrier.Reset("round-2", []string{"ID-fan", "FD-fan", "SA-fan"})
	if missing := barrier.Missing(); len(missing) != 3 {
		t.Fatalf("reset must clear prior arrivals, missing=%v", missing)
	}
	if arrived := barrier.Arrived(); len(arrived) != 0 {
		t.Fatalf("reset must clear prior arrivals, arrived=%v", arrived)
	}
}
