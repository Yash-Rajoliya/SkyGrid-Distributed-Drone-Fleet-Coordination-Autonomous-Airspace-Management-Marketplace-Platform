package commands

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrIdempotencyConflict = errors.New("idempotency key reused with different command")
	ErrDuplicateCommand    = errors.New("duplicate command")
)

type Record struct {
	TenantID       string
	IdempotencyKey string
	CommandID      string
	Fingerprint    string
	CreatedAt      time.Time
}

type IdempotencyStore interface {
	Lookup(ctx context.Context, tenantID, key string) (Record, bool, error)
	Insert(ctx context.Context, record Record) error
}

type IdempotencyService struct {
	store IdempotencyStore
	now   func() time.Time
}

func NewIdempotencyService(store IdempotencyStore) *IdempotencyService {
	return &IdempotencyService{store: store, now: time.Now}
}

func (s *IdempotencyService) Register(
	ctx context.Context,
	tenantID, key, commandID, fingerprint string,
) (Record, bool, error) {
	if s.store == nil || tenantID == "" || key == "" ||
		commandID == "" || fingerprint == "" {
		return Record{}, false, errors.New("idempotency fields and store are required")
	}

	existing, found, err := s.store.Lookup(ctx, tenantID, key)
	if err != nil {
		return Record{}, false, fmt.Errorf("lookup idempotency record: %w", err)
	}
	if found {
		if existing.Fingerprint != fingerprint {
			return Record{}, false, ErrIdempotencyConflict
		}
		return existing, true, nil
	}

	record := Record{
		TenantID:       tenantID,
		IdempotencyKey: key,
		CommandID:      commandID,
		Fingerprint:    fingerprint,
		CreatedAt:      s.now().UTC(),
	}
	if err := s.store.Insert(ctx, record); err != nil {
		// Back the store with a unique (tenant_id, idempotency_key)
		// constraint. On a concurrent insert race, reload the winner and
		// compare its fingerprint before returning a duplicate response.
		return Record{}, false, fmt.Errorf("insert idempotency record: %w", err)
	}
	return record, false, nil
}