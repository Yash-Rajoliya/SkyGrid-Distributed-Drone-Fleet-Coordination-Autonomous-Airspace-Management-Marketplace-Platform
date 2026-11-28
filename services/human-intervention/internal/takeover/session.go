package takeover

import (
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrTakeoverAlreadyActive = errors.New("drone already has an active human takeover")
	ErrTakeoverNotFound      = errors.New("no active takeover session found for drone")
	ErrInvalidFencingToken   = errors.New("fencing token must be greater than prior token")
	ErrOperatorMismatch        = errors.New("operator does not own active takeover session")
)

type Session struct {
	SessionID    string
	TenantID     string
	RegionID     string
	DroneID      string
	OperatorID   string
	Reason       string
	FencingToken uint64
	StartedAt    time.Time
	ExpiresAt    time.Time
	ReleasedAt   time.Time
	Active       bool
}

type Manager struct {
	mu          sync.RWMutex
	defaultTTL  time.Duration
	sessions    map[string]Session
	lastToken   map[string]uint64
}

func NewManager(defaultTTL time.Duration) *Manager {
	if defaultTTL <= 0 {
		defaultTTL = 15 * time.Minute
	}
	return &Manager{
		defaultTTL: defaultTTL,
		sessions:   make(map[string]Session),
		lastToken:  make(map[string]uint64),
	}
}

func (m *Manager) Acquire(
	sessionID string,
	tenantID string,
	regionID string,
	droneID string,
	operatorID string,
	reason string,
	fencingToken uint64,
	now time.Time,
	ttl time.Duration,
) (Session, error) {
	if strings.TrimSpace(sessionID) == "" ||
		strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(droneID) == "" ||
		strings.TrimSpace(operatorID) == "" {
		return Session{}, errors.New("session, tenant, region, drone, and operator IDs are required")
	}
	if strings.TrimSpace(reason) == "" {
		return Session{}, errors.New("takeover reason is required")
	}
	if fencingToken == 0 {
		return Session{}, errors.New("fencing token must be positive")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if ttl <= 0 {
		ttl = m.defaultTTL
	}

	key := strings.TrimSpace(tenantID) + ":" + strings.TrimSpace(droneID)

	m.mu.Lock()
	defer m.mu.Unlock()

	if prevToken := m.lastToken[key]; fencingToken <= prevToken {
		return Session{}, ErrInvalidFencingToken
	}

	if cur, exists := m.sessions[key]; exists && cur.Active {
		if now.Before(cur.ExpiresAt) {
			return Session{}, ErrTakeoverAlreadyActive
		}
		cur.Active = false
		cur.ReleasedAt = now.UTC()
		m.sessions[key] = cur
	}

	sess := Session{
		SessionID:    strings.TrimSpace(sessionID),
		TenantID:     strings.TrimSpace(tenantID),
		RegionID:     strings.TrimSpace(regionID),
		DroneID:      strings.TrimSpace(droneID),
		OperatorID:   strings.TrimSpace(operatorID),
		Reason:       strings.TrimSpace(reason),
		FencingToken: fencingToken,
		StartedAt:    now.UTC(),
		ExpiresAt:    now.UTC().Add(ttl),
		Active:       true,
	}
	m.sessions[key] = sess
	m.lastToken[key] = fencingToken
	return sess, nil
}

func (m *Manager) Release(tenantID, droneID, operatorID string, now time.Time) (Session, error) {
	key := strings.TrimSpace(tenantID) + ":" + strings.TrimSpace(droneID)
	if now.IsZero() {
		now = time.Now().UTC()
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	cur, exists := m.sessions[key]
	if !exists || !cur.Active {
		return Session{}, ErrTakeoverNotFound
	}
	if strings.TrimSpace(operatorID) != "" && cur.OperatorID != strings.TrimSpace(operatorID) {
		return Session{}, ErrOperatorMismatch
	}

	cur.Active = false
	cur.ReleasedAt = now.UTC()
	m.sessions[key] = cur
	return cur, nil
}

func (m *Manager) ActiveSession(tenantID, droneID string, now time.Time) (Session, bool) {
	key := strings.TrimSpace(tenantID) + ":" + strings.TrimSpace(droneID)
	if now.IsZero() {
		now = time.Now().UTC()
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	cur, exists := m.sessions[key]
	if !exists || !cur.Active || !now.Before(cur.ExpiresAt) {
		return Session{}, false
	}
	return cur, true
}