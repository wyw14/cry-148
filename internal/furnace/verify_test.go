package furnace

import (
	"sync"
	"testing"
	"time"
)

func TestPurgeBarrierRequiresDistinctCurrentParticipants(t *testing.T) {
	barrier := NewPurgeBarrier("round-1", []string{"ID-fan", "FD-fan", "SA-fan"})
	results := make(chan bool, 2)
	var wait sync.WaitGroup
	for index := 0; index < 2; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			complete, err := barrier.Arrive("round-1", "ID-fan", time.Now().UTC())
			if err != nil {
				t.Error(err)
			}
			results <- complete
		}()
	}
	wait.Wait()
	close(results)
	for complete := range results {
		if complete {
			t.Fatal("duplicate participant completed purge")
		}
	}
	complete, err := barrier.Arrive("round-1", "FD-fan", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if complete {
		t.Fatal("purge completed before SA-fan arrived")
	}
	complete, err = barrier.Arrive("round-1", "SA-fan", time.Now().UTC())
	if err != nil || !complete {
		t.Fatalf("all distinct participants did not complete purge: %v", err)
	}
}
