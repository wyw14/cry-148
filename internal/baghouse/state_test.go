package baghouse

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// TestCompartmentSendConcurrentWithShutdown reproduces the "send on closed
// channel" panic that occurred when an in-flight Dispatch overlapped with
// Isolate->Shutdown. Under -race and a tight loop this used to crash; the
// fix must keep Send and the channel close mutually exclusive so that Send
// either completes its send before the close or observes the compartment as
// closed and returns ErrCompartmentClosed.
func TestCompartmentSendConcurrentWithShutdown(t *testing.T) {
	for attempt := 0; attempt < 200; attempt++ {
		now := time.Now().UTC()
		compartment := NewCompartment("BF-A", 8, now)
		compartment.Start()

		var sendErr error
		var sendWg sync.WaitGroup
		sendWg.Add(1)
		go func() {
			defer sendWg.Done()
			sendErr = compartment.Send(Command{Kind: "route-load", Load: 1, IssuedAt: now})
		}()

		// Race the send against shutdown. Shutdown may run before, during or
		// after the send depending on scheduling — all three must be safe.
		compartment.Shutdown(now)
		sendWg.Wait()

		// Whatever happened, we must not have panicked. The send either
		// succeeded (enqueued before close) or was rejected as closed; both
		// outcomes are acceptable and must be reported cleanly.
		if sendErr != nil && !errors.Is(sendErr, ErrCompartmentClosed) {
			t.Fatalf("unexpected send error: %v", sendErr)
		}
	}
}

// TestRouterDispatchConcurrentWithIsolate exercises the full lifecycle
// conflict reported in the field: one goroutine fans load out via
// router.Dispatch while another isolates a compartment (which calls
// Shutdown). With the bug, the Dispatch goroutine panicked with
// "send on closed channel" because it held a *Compartment pointer whose
// channel Shutdown had just closed.
func TestRouterDispatchConcurrentWithIsolate(t *testing.T) {
	for attempt := 0; attempt < 200; attempt++ {
		now := time.Now().UTC()
		compartments := []*Compartment{
			NewCompartment("BF-A", 4, now),
			NewCompartment("BF-B", 4, now),
			NewCompartment("BF-C", 4, now),
		}
		router := NewRouter(compartments)

		var dispatchErr, isolateErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			dispatchErr = router.Dispatch(Command{Kind: "route-load", Load: 1, IssuedAt: now})
		}()
		go func() {
			defer wg.Done()
			isolateErr = router.Isolate("BF-B", now)
		}()
		wg.Wait()

		// Neither call may return a non-closed error or panic.
		if isolateErr != nil && !errors.Is(isolateErr, ErrCompartmentClosed) {
			t.Fatalf("unexpected isolate error: %v", isolateErr)
		}
		if dispatchErr != nil {
			// Dispatch joins per-compartment errors; a closed target is an
			// acceptable member of that join, but nothing else should appear.
			if !errors.Is(dispatchErr, ErrCompartmentClosed) {
				t.Fatalf("unexpected dispatch error: %v", dispatchErr)
			}
		}
		// The surviving compartments must still be active and routable.
		if ids := router.ActiveIDs(); len(ids) != 2 {
			t.Fatalf("expected 2 active compartments, got %v", ids)
		}
		if err := router.Dispatch(Command{Kind: "route-load", Load: 1, IssuedAt: now}); err != nil {
			t.Fatalf("surviving dispatch failed: %v", err)
		}
	}
}

// TestCompartmentSendBlocksThenIsolated ensures a send blocked on a full
// buffer is not stranded: once Shutdown runs, the in-flight send must
// complete (the command was already queued) and the compartment must drain
// to completion. This guards against the deadlock variant of the fix.
func TestCompartmentSendBlocksThenIsolated(t *testing.T) {
	now := time.Now().UTC()
	compartment := NewCompartment("BF-A", 1, now)
	compartment.Start()

	// Fill the single-slot buffer so the next send blocks.
	if err := compartment.Send(Command{Kind: "fill", Load: 1, IssuedAt: now}); err != nil {
		t.Fatalf("fill send failed: %v", err)
	}

	var sendErr error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sendErr = compartment.Send(Command{Kind: "blocked", Load: 1, IssuedAt: now})
	}()

	// Give the blocking send time to park on the channel.
	time.Sleep(10 * time.Millisecond)
	compartment.Shutdown(now)
	wg.Wait()

	// The blocked send should have drained as the processing loop consumed
	// the buffer before the close; either it queued successfully or, if it
	// lost the race to the close, it returns ErrCompartmentClosed. Both are
	// safe; a panic or a hang would fail the test.
	if sendErr != nil && !errors.Is(sendErr, ErrCompartmentClosed) {
		t.Fatalf("unexpected blocked send error: %v", sendErr)
	}
}
