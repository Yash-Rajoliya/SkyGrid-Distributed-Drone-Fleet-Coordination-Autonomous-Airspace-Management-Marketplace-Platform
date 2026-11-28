package approval

import (
	"errors"
	"strings"
	"sync"
	"time"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
	StatusExpired  Status = "expired"
)

var (
	ErrRequestNotFound = errors.New("approval request not found")
	ErrRequestExpired  = errors.New("approval request has expired")
	ErrAlreadyDecided  = errors.New("approval request already decided")
)

type Request struct {
	RequestID     string
	TenantID      string
	RegionID      string
	DroneID       string
	Action        string
	RequestedBy   string
	Emergency     bool
	CreatedAt     time.Time
	ExpiresAt     time.Time
	Status        Status
	DecidedBy     string
	DecisionNote  string
	DecidedAt     time.Time
}

type Workflow struct {
	mu         sync.RWMutex
	defaultTTL time.Duration
	requests   map[string]Request
}

func NewWorkflow(defaultTTL time.Duration) *Workflow {
	if defaultTTL <= 0 {
		defaultTTL = 5 * time.Minute
	}
	return &Workflow{
		defaultTTL: defaultTTL,
		requests:   make(map[string]Request),
	}
}

func (w *Workflow) CreateRequest(
	requestID string,
	tenantID string,
	regionID string,
	droneID string,
	action string,
	requestedBy string,
	emergency bool,
	now time.Time,
	ttl time.Duration,
) (Request, error) {
	if strings.TrimSpace(requestID) == "" ||
		strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(droneID) == "" ||
		strings.TrimSpace(action) == "" ||
		strings.TrimSpace(requestedBy) == "" {
		return Request{}, errors.New("request, tenant, region, drone, action, and requester are required")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if ttl <= 0 {
		ttl = w.defaultTTL
	}
	if emergency && ttl > 30*time.Second {
		ttl = 30 * time.Second
	}

	req := Request{
		RequestID:   strings.TrimSpace(requestID),
		TenantID:    strings.TrimSpace(tenantID),
		RegionID:    strings.TrimSpace(regionID),
		DroneID:     strings.TrimSpace(droneID),
		Action:      strings.TrimSpace(action),
		RequestedBy: strings.TrimSpace(requestedBy),
		Emergency:   emergency,
		CreatedAt:   now.UTC(),
		ExpiresAt:   now.UTC().Add(ttl),
		Status:      StatusPending,
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	w.requests[req.RequestID] = req
	return req, nil
}

func (w *Workflow) Decide(
	requestID string,
	approve bool,
	decidedBy string,
	note string,
	now time.Time,
) (Request, error) {
	id := strings.TrimSpace(requestID)
	approver := strings.TrimSpace(decidedBy)
	if id == "" || approver == "" {
		return Request{}, errors.New("request ID and approver ID are required")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	req, ok := w.requests[id]
	if !ok {
		return Request{}, ErrRequestNotFound
	}
	if req.Status != StatusPending {
		return req, ErrAlreadyDecided
	}
	if !now.Before(req.ExpiresAt) {
		req.Status = StatusExpired
		w.requests[id] = req
		return req, ErrRequestExpired
	}

	if approve {
		req.Status = StatusApproved
	} else {
		req.Status = StatusRejected
	}
	req.DecidedBy = approver
	req.DecisionNote = strings.TrimSpace(note)
	req.DecidedAt = now.UTC()
	w.requests[id] = req
	return req, nil
}

func (w *Workflow) Get(requestID string) (Request, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	req, ok := w.requests[strings.TrimSpace(requestID)]
	return req, ok
}