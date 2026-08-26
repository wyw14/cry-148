package bypass

import (
	"sort"
	"sync"
	"time"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
	StatusCanceled Status = "canceled"
)

type Request struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Reason      string    `json:"reason"`
	RequestedBy string    `json:"requested_by"`
	Status      Status    `json:"status"`
	Emergency   bool      `json:"emergency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Registry struct {
	mu       sync.RWMutex
	requests map[string]Request
}

func NewRegistry() *Registry {
	return &Registry{requests: make(map[string]Request)}
}

func (r *Registry) Put(request Request) Request {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests[request.ID] = request
	return request
}

func (r *Registry) Get(id string) (Request, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	request, ok := r.requests[id]
	return request, ok
}

func (r *Registry) List() []Request {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Request, 0, len(r.requests))
	for _, request := range r.requests {
		result = append(result, request)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}
