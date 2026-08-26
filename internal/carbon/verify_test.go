package carbon

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type countedOpener struct {
	mu     sync.Mutex
	active int
	peak   int
}

func (o *countedOpener) Open(hopper string) (Handle, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.active >= 2 {
		return nil, errors.New("too many open handles")
	}
	o.active++
	if o.active > o.peak {
		o.peak = o.active
	}
	return &countedHandle{owner: o}, nil
}

type countedHandle struct {
	owner *countedOpener
	once  sync.Once
}

func (h *countedHandle) Write(value []byte) (int, error) {
	return len(value), nil
}

func (h *countedHandle) Close() error {
	h.once.Do(func() {
		h.owner.mu.Lock()
		h.owner.active--
		h.owner.mu.Unlock()
	})
	return nil
}

func TestCarbonDoseLoopReleasesHandleEachCycle(t *testing.T) {
	opener := &countedOpener{}
	coordinator := NewCoordinator(opener)
	doses := make(chan Dose, 8)
	for index := 0; index < 8; index++ {
		doses <- Dose{Hopper: "CH-A", Kilograms: float64(index + 1), RunID: "run-1", At: time.Now().UTC()}
	}
	close(doses)
	if err := coordinator.Run(context.Background(), doses); err != nil {
		t.Fatalf("dose loop retained handles across cycles: %v", err)
	}
	opener.mu.Lock()
	active, peak := opener.active, opener.peak
	opener.mu.Unlock()
	if active != 0 || peak != 1 {
		t.Fatalf("unexpected handle lifecycle: active=%d peak=%d", active, peak)
	}
}
