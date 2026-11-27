package ownership

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrLeaseHeld       = errors.New("lease held by another owner")
	ErrLeaseExpired    = errors.New("lease expired")
	ErrFencingRejected = errors.New("fencing token rejected")
)

type Lease struct {
	ResourceID string
	OwnerID    string
	Token      uint64
	ExpiresAt  time.Time
	Version    int64
}

func (l Lease) ValidAt(now time.Time) bool {
	return l.ResourceID != "" &&
		l.OwnerID != "" &&
		l.Token > 0 &&
		now.Before(l.ExpiresAt)
}

type LeaseStore interface {
	Acquire(ctx context.Context, resourceID, ownerID string, ttl time.Duration, now time.Time) (Lease, error)
	Renew(ctx context.Context, resourceID, ownerID string, token uint64, ttl time.Duration, now time.Time) (Lease, error)
	Release(ctx context.Context, resourceID, ownerID string, token uint64) error
	Current(ctx context.Context, resourceID string) (Lease, error)
}

type Manager struct {
	store LeaseStore
	now   func() time.Time
}

func NewManager(store LeaseStore) *Manager {
	return &Manager{store: store, now: time.Now}
}

func (m *Manager) Acquire(
	ctx context.Context,
	resourceID, ownerID string,
	ttl time.Duration,
) (Lease, error) {
	if m.store == nil {
		return Lease{}, errors.New("lease store is required")
	}
	if resourceID == "" || ownerID == "" || ttl <= 0 {
		return Lease{}, errors.New("resource, owner and positive TTL are required")
	}
	lease, err := m.store.Acquire(ctx, resourceID, ownerID, ttl, m.now().UTC())
	if err != nil {
		return Lease{}, fmt.Errorf("acquire lease: %w", err)
	}
	if !lease.ValidAt(m.now().UTC()) {
		return Lease{}, errors.New("lease store returned invalid lease")
	}
	return lease, nil
}

func (m *Manager) Renew(ctx context.Context, lease Lease, ttl time.Duration) (Lease, error) {
	if !lease.ValidAt(m.now().UTC()) {
		return Lease{}, ErrLeaseExpired
	}
	renewed, err := m.store.Renew(
		ctx,
		lease.ResourceID,
		lease.OwnerID,
		lease.Token,
		ttl,
		m.now().UTC(),
	)
	if err != nil {
		return Lease{}, fmt.Errorf("renew lease: %w", err)
	}
	if renewed.Token != lease.Token {
		return Lease{}, ErrFencingRejected
	}
	return renewed, nil
}

func (m *Manager) Release(ctx context.Context, lease Lease) error {
	if m.store == nil {
		return errors.New("lease store is required")
	}
	return m.store.Release(ctx, lease.ResourceID, lease.OwnerID, lease.Token)
}

// CheckFencing rejects stale owners. The destination must compare the token
// against the persisted current token in the same transaction as the write.
func CheckFencing(currentToken, requestToken uint64) error {
	if requestToken == 0 || requestToken != currentToken {
		return ErrFencingRejected
	}
	return nil
}