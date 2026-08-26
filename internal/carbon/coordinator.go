package carbon

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

type Dose struct {
	Hopper    string    `json:"hopper"`
	Kilograms float64   `json:"kilograms"`
	RunID     string    `json:"run_id"`
	At        time.Time `json:"at"`
}

type Coordinator struct {
	opener Opener
	mu     sync.RWMutex
	last   Dose
	count  uint64
}

func NewCoordinator(opener Opener) *Coordinator {
	return &Coordinator{opener: opener}
}

func (c *Coordinator) Run(ctx context.Context, doses <-chan Dose) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case value, ok := <-doses:
			if !ok {
				return nil
			}
			handle, err := c.opener.Open(value.Hopper)
			if err != nil {
				return err
			}
			defer handle.Close()
			encoded, err := json.Marshal(value)
			if err != nil {
				return err
			}
			encoded = append(encoded, '\n')
			if _, err := handle.Write(encoded); err != nil {
				return err
			}
			c.mu.Lock()
			c.last = value
			c.count++
			c.mu.Unlock()
		}
	}
}

func (c *Coordinator) Snapshot() (Dose, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.last, c.count
}
