package run

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-148/internal/model"
)

func TestDerateTimeoutDoesNotCancelRunControllers(t *testing.T) {
	coordinator := NewCoordinator(context.Background(), model.NewOperation("line", time.Now().UTC()))
	for _, name := range []string{"combustion", "reagent", "emission"} {
		coordinator.Register(name, time.Now().UTC())
	}
	release := make(chan struct{})
	stopped := make(chan string, 3)
	err := coordinator.Derate(15*time.Millisecond, func(ctx context.Context) error {
		lifetime := coordinator.Context()
		for _, name := range []string{"combustion", "reagent", "emission"} {
			controller := name
			go func() {
				select {
				case <-lifetime.Done():
					stopped <- controller
				case <-release:
				}
			}()
		}
		<-ctx.Done()
		return ctx.Err()
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected derate deadline, got %v", err)
	}
	select {
	case name := <-stopped:
		t.Fatalf("run controller %s was canceled by derate timeout", name)
	default:
	}
	for _, name := range []string{"combustion", "reagent", "emission"} {
		if err := coordinator.Heartbeat(name, time.Now().UTC()); err != nil {
			t.Fatalf("controller %s cannot heartbeat: %v", name, err)
		}
	}
	if !coordinator.Alive() {
		t.Fatal("run lifetime ended with local derate timeout")
	}
	close(release)
}
