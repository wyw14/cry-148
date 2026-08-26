package baghouse

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestBaghouseAggregatePreservesEveryFailureIdentity(t *testing.T) {
	result, err := Inspect([]Inspection{
		{Compartment: "BF-A", BrokenBags: 2, PulseBar: 6, CheckedAt: time.Now().UTC()},
		{Compartment: "BF-B", HopperDelay: 45 * time.Second, PulseBar: 6, CheckedAt: time.Now().UTC()},
	})
	if err == nil {
		t.Fatal("multiple inspection failures were not returned")
	}
	if !errors.Is(err, ErrBrokenBag) || !errors.Is(err, ErrHopperDelay) {
		t.Fatalf("failure identities were lost: %v", err)
	}
	if !result.Derate {
		t.Fatal("broken bag did not activate derate policy")
	}
	if !strings.Contains(result.Message, "BF-A") || !strings.Contains(result.Message, "BF-B") {
		t.Fatalf("inspection context is incomplete: %s", result.Message)
	}
}
