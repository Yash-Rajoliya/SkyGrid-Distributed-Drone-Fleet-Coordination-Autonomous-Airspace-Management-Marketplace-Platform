package ownership

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return strings.TrimSpace(l.ResourceID) != "" &&
		strings.TrimSpace(l.OwnerID) != "" &&
		l.Token > 0 &&
		!l.ExpiresAt.IsZero() &&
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
	if ctx == nil {
		return Lease{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return Lease{}, err
	}
	if m == nil || m.store == nil {
		return Lease{}, errors.New("lease store is required")
	}
	if strings.TrimSpace(resourceID) == "" || strings.TrimSpace(ownerID) == "" || ttl <= 0 {
		return Lease{}, errors.New("resource, owner and positive TTL are required")
	}

	nowFn := m.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	lease, err := m.store.Acquire(ctx, strings.TrimSpace(resourceID), strings.TrimSpace(ownerID), ttl, now)
	if err != nil {
		return Lease{}, fmt.Errorf("acquire lease: %w", err)
	}
	if !lease.ValidAt(nowFn().UTC()) {
		return Lease{}, ErrLeaseExpired
	}
	return lease, nil
}

func (m *Manager) Renew(ctx context.Context, lease Lease, ttl time.Duration) (Lease, error) {
	if ctx == nil {
		return Lease{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return Lease{}, err
	}
	if m == nil || m.store == nil {
		return Lease{}, errors.New("lease store is required")
	}
	if ttl <= 0 {
		return Lease{}, errors.New("positive TTL is required")
	}

	nowFn := m.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	if !lease.ValidAt(now) {
		return Lease{}, ErrLeaseExpired
	}

	current, err := m.store.Current(ctx, lease.ResourceID)
	if err == nil && current.Token != 0 {
		if err := CheckFencing(current.Token, lease.Token); err != nil {
			return Lease{}, err
		}
		if current.OwnerID != lease.OwnerID {
			return Lease{}, ErrLeaseHeld
		}
		if !current.ValidAt(now) {
			return Lease{}, ErrLeaseExpired
		}
	}

	renewed, err := m.store.Renew(
		ctx,
		lease.ResourceID,
		lease.OwnerID,
		lease.Token,
		ttl,
		now,
	)
	if err != nil {
		return Lease{}, fmt.Errorf("renew lease: %w", err)
	}
	if renewed.Token != lease.Token {
		return Lease{}, ErrFencingRejected
	}
	if !renewed.ValidAt(now) {
		return Lease{}, ErrLeaseExpired
	}
	return renewed, nil
}

func (m *Manager) Release(ctx context.Context, lease Lease) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if m == nil || m.store == nil {
		return errors.New("lease store is required")
	}
	if strings.TrimSpace(lease.ResourceID) == "" || strings.TrimSpace(lease.OwnerID) == "" || lease.Token == 0 {
		return ErrFencingRejected
	}
	return m.store.Release(ctx, lease.ResourceID, lease.OwnerID, lease.Token)
}

// CheckFencing rejects stale owners. The destination must compare the token
// against the persisted current token in the same transaction as the write.
func CheckFencing(currentToken, requestToken uint64) error {
	if currentToken == 0 || requestToken == 0 || requestToken != currentToken {
		return ErrFencingRejected
	}
	return nil
}