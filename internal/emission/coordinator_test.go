package emission

import (
	"errors"
	"testing"
	"time"
)

func frame(sequence uint64, batch string, captured time.Time) AnalyzerFrame {
	return AnalyzerFrame{Sequence: sequence, Batch: batch, Captured: captured, Received: captured.Add(75 * time.Millisecond)}
}

// TestAggregatorAcceptsOutOfOrderWithinWindow reproduces the link-jitter scenario:
// samples arrive a few hundred milliseconds late but still inside the reorder
// window. They must be accepted and committed in sequence order, and the
// watermark must only advance across contiguous sequence numbers.
func TestAggregatorAcceptsOutOfOrderWithinWindow(t *testing.T) {
	now := time.Date(2026, 8, 27, 9, 0, 0, 0, time.UTC)
	aggregator := NewAggregator(0, 64)

	// 1, 2 arrive in order.
	for _, seq := range []uint64{1, 2} {
		if err := aggregator.Accept(Decode(frame(seq, "B-1", now.Add(time.Duration(seq)*time.Second)))); err != nil {
			t.Fatalf("sequence %d: accept: %v", seq, err)
		}
	}
	if got := aggregator.Watermark(); got != 2 {
		t.Fatalf("watermark after in-order stream = %d, want 2", got)
	}

	// 4 and 5 arrive before 3 (link jitter). They must be buffered, not committed.
	for _, seq := range []uint64{4, 5} {
		if err := aggregator.Accept(Decode(frame(seq, "B-1", now.Add(time.Duration(seq)*time.Second)))); err != nil {
			t.Fatalf("sequence %d: accept: %v", seq, err)
		}
	}
	if got := aggregator.Watermark(); got != 2 {
		t.Fatalf("watermark before gap closed = %d, want 2", got)
	}
	if accepted := aggregator.Accepted(); len(accepted) != 2 {
		t.Fatalf("accepted before gap closed = %d readings, want 2", len(accepted))
	}

	// 3 finally arrives late. Now 3, 4, 5 commit together.
	if err := aggregator.Accept(Decode(frame(3, "B-1", now.Add(3*time.Second)))); err != nil {
		t.Fatalf("sequence 3: accept: %v", err)
	}
	if got := aggregator.Watermark(); got != 5 {
		t.Fatalf("watermark after gap closed = %d, want 5", got)
	}
	accepted := aggregator.Accepted()
	if len(accepted) != 5 {
		t.Fatalf("accepted = %d readings, want 5", len(accepted))
	}
	for i, reading := range accepted {
		if reading.Sequence != uint64(i+1) {
			t.Fatalf("accepted[%d].Sequence = %d, want %d", i, reading.Sequence, i+1)
		}
	}
}

// TestAggregatorRejectsBelowWatermark ensures that a sample whose sequence has
// already been committed is rejected, so duplicates/replays cannot re-enter the
// aggregate.
func TestAggregatorRejectsBelowWatermark(t *testing.T) {
	now := time.Date(2026, 8, 27, 9, 0, 0, 0, time.UTC)
	aggregator := NewAggregator(0, 64)

	if err := aggregator.Accept(Decode(frame(1, "B-1", now))); err != nil {
		t.Fatalf("sequence 1: accept: %v", err)
	}
	if err := aggregator.Accept(Decode(frame(2, "B-1", now))); err != nil {
		t.Fatalf("sequence 2: accept: %v", err)
	}
	if err := aggregator.Accept(Decode(frame(1, "B-1", now))); !errors.Is(err, ErrBelowWatermark) {
		t.Fatalf("sequence 1 replay: got %v, want ErrBelowWatermark", err)
	}
}

// TestAggregatorAgesOutBeyondWindow confirms that once the reorder window is
// exceeded the missing sequence is declared lost: the watermark advances over
// the gap and the readings buffered behind it commit, rather than stalling
// forever. The late straggler, if it ever arrives, is then rejected.
func TestAggregatorAgesOutBeyondWindow(t *testing.T) {
	now := time.Date(2026, 8, 27, 9, 0, 0, 0, time.UTC)
	aggregator := NewAggregator(0, 2)

	// 1 commits; 3 and 4 buffer behind the gap at 2.
	if err := aggregator.Accept(Decode(frame(1, "B-1", now))); err != nil {
		t.Fatalf("sequence 1: accept: %v", err)
	}
	for _, seq := range []uint64{3, 4} {
		if err := aggregator.Accept(Decode(frame(seq, "B-1", now.Add(time.Duration(seq)*time.Second)))); err != nil {
			t.Fatalf("sequence %d: accept: %v", seq, err)
		}
	}
	if got := aggregator.Watermark(); got != 1 {
		t.Fatalf("watermark before aging = %d, want 1", got)
	}

	// 5 arrives: pending {3,4,5} exceeds window=2, so the gap at 2 is declared
	// lost. 3, 4, 5 commit and the watermark advances past the gap.
	if err := aggregator.Accept(Decode(frame(5, "B-1", now.Add(5*time.Second)))); err != nil {
		t.Fatalf("sequence 5: accept: %v", err)
	}
	if got := aggregator.Watermark(); got != 5 {
		t.Fatalf("watermark after aging = %d, want 5", got)
	}
	accepted := aggregator.Accepted()
	if len(accepted) != 4 {
		t.Fatalf("accepted after aging = %d readings, want 4 (1,3,4,5)", len(accepted))
	}
	for i, r := range []uint64{1, 3, 4, 5} {
		if accepted[i].Sequence != r {
			t.Fatalf("accepted[%d].Sequence = %d, want %d", i, accepted[i].Sequence, r)
		}
	}

	// The lost straggler finally arrives; it is now below the watermark.
	if err := aggregator.Accept(Decode(frame(2, "B-1", now.Add(2*time.Second)))); !errors.Is(err, ErrBelowWatermark) {
		t.Fatalf("sequence 2 after aging: got %v, want ErrBelowWatermark", err)
	}
}
