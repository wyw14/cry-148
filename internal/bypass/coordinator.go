package bypass

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrBypassRequestNotFound = errors.New("bypass request not found")

type Coordinator struct {
	mu          sync.Mutex
	registry    *Registry
	policy      Policy
	commitDelay time.Duration
	active      bool
}

func NewCoordinator(commitDelay time.Duration) *Coordinator {
	return &Coordinator{registry: NewRegistry(), policy: NewPolicy(5 * time.Minute), commitDelay: commitDelay}
}

func (c *Coordinator) Request(operationID, reason, operator string, emergency bool, now time.Time) Request {
	value := Request{
		ID: uuid.NewString(), OperationID: operationID, Reason: reason, RequestedBy: operator,
		Status: StatusPending, Emergency: emergency, CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	return c.registry.Put(value)
}

func (c *Coordinator) Approve(ctx context.Context, id string, conditions Conditions, now time.Time) (Request, error) {
	request, ok := c.registry.Get(id)
	if !ok {
		return Request{}, ErrBypassRequestNotFound
	}
	decision, err := c.policy.Evaluate(request.Reason, conditions, now)
	if err != nil {
		request.Status = StatusRejected
		request.UpdatedAt = now.UTC()
		c.registry.Put(request)
		return request, err
	}
	timer := time.NewTimer(c.commitDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		request.Status = StatusCanceled
		request.UpdatedAt = time.Now().UTC()
		c.registry.Put(request)
		return request, ctx.Err()
	case <-timer.C:
	}
	c.mu.Lock()
	c.active = decision.Approved
	c.mu.Unlock()
	request.Status = StatusApproved
	request.UpdatedAt = time.Now().UTC()
	c.registry.Put(request)
	return request, nil
}

func (c *Coordinator) Active() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.active
}

func (c *Coordinator) Requests() []Request {
	return c.registry.List()
}
