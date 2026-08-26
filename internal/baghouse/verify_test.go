package baghouse

import (
	"testing"
	"time"
)

func TestBaghouseRerouteDoesNotSendToClosedCompartment(t *testing.T) {
	now := time.Now().UTC()
	target := &Compartment{
		id:       "BF-A",
		commands: make(chan Command, 1),
		done:     make(chan struct{}),
		state:    CompartmentState{ID: "BF-A", Active: true, UpdatedAt: now},
	}
	close(target.done)
	router := &Router{targets: map[string]*Compartment{"BF-A": target}, primary: "BF-A"}
	if err := router.Dispatch(Command{Kind: "prime", IssuedAt: now}); err != nil {
		t.Fatal(err)
	}
	dispatchDone := make(chan any, 1)
	go func() {
		defer func() { dispatchDone <- recover() }()
		_ = router.Dispatch(Command{Kind: "route-load", Load: 12, IssuedAt: now})
	}()
	time.Sleep(15 * time.Millisecond)
	isolateDone := make(chan error, 1)
	go func() { isolateDone <- router.Isolate("BF-A", now.Add(time.Second)) }()
	select {
	case err := <-isolateDone:
		if err != nil {
			t.Fatal(err)
		}
		select {
		case recovered := <-dispatchDone:
			if recovered != nil {
				t.Fatalf("parallel dispatch panicked after isolation: %v", recovered)
			}
		case <-time.After(time.Second):
			t.Fatal("parallel dispatch did not finish")
		}
	case <-time.After(25 * time.Millisecond):
		<-target.commands
		if recovered := <-dispatchDone; recovered != nil {
			t.Fatalf("parallel dispatch panicked: %v", recovered)
		}
		if err := <-isolateDone; err != nil {
			t.Fatal(err)
		}
	}
}
