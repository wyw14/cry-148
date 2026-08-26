package carbon

import (
	"context"
	"encoding/json"
	"errors"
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

func (c *Coordinator) DoseOne(value Dose) error {
	handle, err := c.opener.Open(value.Hopper)
	if err != nil {
		return err
	}
	encoded, encodeErr := json.Marshal(value)
	if encodeErr == nil {
		encoded = append(encoded, '\n')
		_, encodeErr = handle.Write(encoded)
	}
	closeErr := handle.Close()
	if err := errors.Join(encodeErr, closeErr); err != nil {
		return err
	}
	c.mu.Lock()
	c.last = value
	c.count++
	c.mu.Unlock()
	return nil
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
			if err := c.DoseOne(value); err != nil {
				return err
			}
		}
	}
}

func (c *Coordinator) Snapshot() (Dose, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.last, c.count
}
