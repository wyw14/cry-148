package emission

import (
	"testing"
	"time"
)

func TestEmissionWatermarkAcceptsBoundedOutOfOrderSamples(t *testing.T) {
	now := time.Now().UTC()
	aggregator := NewAggregator(0, 8)
	second := &Reading{Sequence: 2, Batch: "B-1", CapturedAt: now.Add(time.Second), ReceivedAt: now, SO2: 40}
	first := &Reading{Sequence: 1, Batch: "B-1", CapturedAt: now, ReceivedAt: now.Add(10 * time.Millisecond), SO2: 38}
	if err := aggregator.Accept(second); err != nil {
		t.Fatal(err)
	}
	if err := aggregator.Accept(first); err != nil {
		t.Fatalf("bounded late sample was rejected: %v", err)
	}
	accepted := aggregator.Accepted()
	if aggregator.Watermark() != 2 || len(accepted) != 2 {
		t.Fatalf("unexpected watermark or sample count: %d %d", aggregator.Watermark(), len(accepted))
	}
	if accepted[0].Sequence != 1 || accepted[1].Sequence != 2 {
		t.Fatalf("samples were not committed in sequence: %d %d", accepted[0].Sequence, accepted[1].Sequence)
	}
}
