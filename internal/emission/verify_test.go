package emission

import (
	"testing"
	"time"
)

func TestEmptyAnalyzerHeartbeatDoesNotBecomeSampleInterface(t *testing.T) {
	aggregator := NewAggregator(0, 8)
	sample := Decode(AnalyzerFrame{Heartbeat: true})
	result := make(chan any, 1)
	go func() {
		defer func() { result <- recover() }()
		_ = aggregator.Accept(sample)
	}()
	if recovered := <-result; recovered != nil {
		t.Fatalf("empty heartbeat panicked in aggregator: %v", recovered)
	}
	now := time.Now().UTC()
	valid := Decode(AnalyzerFrame{Sequence: 1, Batch: "B-1", Captured: now, Received: now, SO2: 41})
	if err := aggregator.Accept(valid); err != nil {
		t.Fatal(err)
	}
	if len(aggregator.Accepted()) != 1 {
		t.Fatal("valid sample was not processed after heartbeat")
	}
}
