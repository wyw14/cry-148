package alarm

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestAlarmRingEvictionUpdatesIdentityIndex(t *testing.T) {
	ring := NewRing(2)
	now := time.Now().UTC()
	old := ring.Add(NewAlarm("run-1", "baghouse", "old", "old alarm", SeverityWarning, now))
	ring.Add(NewAlarm("run-1", "bypass", "current", "current alarm", SeverityCritical, now))
	var wait sync.WaitGroup
	for index := 0; index < 8; index++ {
		wait.Add(1)
		go func(value int) {
			defer wait.Done()
			ring.Add(NewAlarm("run-1", "baghouse", fmt.Sprintf("new-%d", value), "replacement alarm", SeverityInfo, now.Add(time.Duration(value+1)*time.Second)))
		}(index)
	}
	wait.Wait()
	if value, ok := ring.Get(old.ID); ok {
		t.Fatalf("evicted alarm resolved to replacement: %#v", value)
	}
	if value, err := ring.Acknowledge(old.ID, "operator", now.Add(time.Minute)); err == nil {
		t.Fatalf("evicted alarm acknowledged replacement: %#v", value)
	}
}
