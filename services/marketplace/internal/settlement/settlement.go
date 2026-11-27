package settlement

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidSettlement = errors.New("invalid settlement")
	ErrSettlementConflict = errors.New("settlement already exists or conflicts")
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusPaid      Status = "PAID"
	StatusFailed    Status = "FAILED"
	StatusCancelled Status = "CANCELLED"
)

type Settlement struct {
	ID            string
	TenantID      string
	ProviderID    string
	ReservationID string
	PaymentID     string
	Currency      string
	GrossMinor    int64
	PlatformFeeMinor int64
	RefundMinor   int64
	NetMinor      int64
	Status        Status
	IdempotencyKey string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Version       int64
}

type CreateRequest struct {
	ID              string
	TenantID        string
	ProviderID      string
	ReservationID   string
	PaymentID       string
	Currency        string
	GrossMinor      int64
	PlatformFeeMinor int64
	RefundMinor     int64
	IdempotencyKey  string
}

func New(req CreateRequest, now time.Time) (Settlement, error) {
	if req.ID == "" ||
		req.TenantID == "" ||
		req.ProviderID == "" ||
		req.ReservationID == "" ||
		req.PaymentID == "" ||
		req.IdempotencyKey == "" {
		return Settlement{}, fmt.Errorf(
			"%w: required identifier is missing",
			ErrInvalidSettlement,
		)
	}

	if len(req.Currency) != 3 {
		return Settlement{}, fmt.Errorf("%w: invalid currency", ErrInvalidSettlement)
	}

	if req.GrossMinor <= 0 ||
		req.PlatformFeeMinor < 0 ||
		req.RefundMinor < 0 ||
		req.PlatformFeeMinor > req.GrossMinor ||
		req.RefundMinor > req.GrossMinor {
		return Settlement{}, fmt.Errorf("%w: invalid monetary values", ErrInvalidSettlement)
	}

	// Calculate with bounded non-negative operands to avoid overflow.
	if req.PlatformFeeMinor > req.GrossMinor-req.RefundMinor {
		return Settlement{}, fmt.Errorf(
			"%w: fees and refunds exceed gross amount",
			ErrInvalidSettlement,
		)
	}

	net := req.GrossMinor - req.PlatformFeeMinor - req.RefundMinor
	now = now.UTC()

	return Settlement{
		ID:               req.ID,
		TenantID:         req.TenantID,
		ProviderID:       req.ProviderID,
		ReservationID:    req.ReservationID,
		PaymentID:        req.PaymentID,
		Currency:         req.Currency,
		GrossMinor:       req.GrossMinor,
		PlatformFeeMinor: req.PlatformFeeMinor,
		RefundMinor:      req.RefundMinor,
		NetMinor:         net,
		Status:           StatusPending,
		IdempotencyKey:   req.IdempotencyKey,
		CreatedAt:        now,
		UpdatedAt:        now,
		Version:          1,
	}, nil
}

func (s *Settlement) Transition(next Status, now time.Time) error {
	allowed := false

	switch s.Status {
	case StatusPending:
		allowed = next == StatusProcessing || next == StatusCancelled
	case StatusProcessing:
		allowed = next == StatusPaid || next == StatusFailed
	case StatusFailed:
		// Retry must be explicitly coordinated with the payout provider
		// using a stable idempotency key.
		allowed = next == StatusProcessing || next == StatusCancelled
	}

	if !allowed {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidSettlement,
			s.Status,
			next,
		)
	}

	s.Status = next
	s.UpdatedAt = now.UTC()
	s.Version++
	return nil
}

type PayoutRequest struct {
	SettlementID string
	ProviderID   string
	Currency     string
	AmountMinor  int64
	IdempotencyKey string
}

type PayoutGateway interface {
	Pay(ctx Context, request PayoutRequest) (providerPayoutID string, err error)
}

// Context is an alias-compatible interface to keep settlement's gateway
// contract cancellation-aware without coupling it to a particular SDK.
type Context interface {
	Done() <-chan struct{}
	Err() error
}

type PayoutRepository interface {
	MarkProcessing(
		ctx Context,
		settlementID string,
		expectedVersion int64,
	) (Settlement, error)

	MarkPaid(
		ctx Context,
		settlementID string,
		expectedVersion int64,
		providerPayoutID string,
		paidAt time.Time,
	) error
}

type Service struct {
	repository PayoutRepository
	gateway    PayoutGateway
	now        func() time.Time
}

func NewService(repository PayoutRepository, gateway PayoutGateway) *Service {
	return &Service{
		repository: repository,
		gateway:    gateway,
		now:        time.Now,
	}
}

func (s *Service) Execute(ctx Context, settlement Settlement) error {
	if settlement.Status != StatusPending &&
		settlement.Status != StatusFailed {
		return fmt.Errorf(
			"%w: settlement must be pending or failed",
			ErrInvalidSettlement,
		)
	}

	if settlement.NetMinor <= 0 {
		return fmt.Errorf("%w: net payout must be positive", ErrInvalidSettlement)
	}

	processing, err := s.repository.MarkProcessing(
		ctx,
		settlement.ID,
		settlement.Version,
	)
	if err != nil {
		return fmt.Errorf("claim settlement for processing: %w", err)
	}

	payout, err := s.gateway.Pay(ctx, PayoutRequest{
		SettlementID:  processing.ID,
		ProviderID:    processing.ProviderID,
		Currency:      processing.Currency,
		AmountMinor:   processing.NetMinor,
		IdempotencyKey: processing.IdempotencyKey,
	})
	if err != nil {
		// Keep this settlement in a reconcilable state. A timeout does not
		// prove the external provider failed to send the payout.
		return fmt.Errorf("execute payout; provider reconciliation required: %w", err)
	}

	if payout == "" {
		return errors.New("payout provider returned empty payout ID")
	}

	if err := s.repository.MarkPaid(
		ctx,
		processing.ID,
		processing.Version,
		payout,
		s.now().UTC(),
	); err != nil {
		return fmt.Errorf("persist payout result; reconciliation required: %w", err)
	}

	return nil
}