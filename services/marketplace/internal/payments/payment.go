package payments

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidPayment    = errors.New("invalid payment")
	ErrPaymentConflict   = errors.New("payment idempotency conflict")
	ErrInvalidTransition = errors.New("invalid payment transition")
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusAuthorized Status = "AUTHORIZED"
	StatusCaptured  Status = "CAPTURED"
	StatusFailed    Status = "FAILED"
	StatusRefunded  Status = "REFUNDED"
	StatusCancelled Status = "CANCELLED"
)

type Payment struct {
	ID                 string
	TenantID           string
	ReservationID      string
	ProviderID         string
	ProviderPaymentID  string
	IdempotencyKey     string
	AmountMinor        int64
	Currency           string
	Status             Status
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Version            int64
}

type CreateRequest struct {
	TenantID      string
	ReservationID string
	ProviderID    string
	IdempotencyKey string
	AmountMinor   int64
	Currency      string
}

type Repository interface {
	FindByIdempotencyKey(
		ctx context.Context,
		tenantID string,
		key string,
	) (Payment, bool, error)

	Create(ctx context.Context, payment Payment) error

	UpdateStatus(
		ctx context.Context,
		tenantID string,
		paymentID string,
		expected Status,
		next Status,
		providerPaymentID string,
		updatedAt time.Time,
	) error
}

// Gateway implementations must use provider-side idempotency keys and
// verify provider signatures on asynchronous callbacks.
type Gateway interface {
	Authorize(
		ctx context.Context,
		payment Payment,
	) (providerPaymentID string, err error)

	Capture(
		ctx context.Context,
		providerPaymentID string,
		idempotencyKey string,
	) error

	Refund(
		ctx context.Context,
		providerPaymentID string,
		amountMinor int64,
		idempotencyKey string,
	) error
}

type Service struct {
	repository Repository
	gateway    Gateway
	now        func() time.Time
}

func NewService(repository Repository, gateway Gateway) *Service {
	return &Service{
		repository: repository,
		gateway:    gateway,
		now:        time.Now,
	}
}

func (s *Service) Create(
	ctx context.Context,
	req CreateRequest,
) (Payment, error) {
	if strings.TrimSpace(req.TenantID) == "" ||
		strings.TrimSpace(req.ReservationID) == "" ||
		strings.TrimSpace(req.ProviderID) == "" ||
		strings.TrimSpace(req.IdempotencyKey) == "" {
		return Payment{}, fmt.Errorf("%w: required field missing", ErrInvalidPayment)
	}

	if req.AmountMinor <= 0 {
		return Payment{}, fmt.Errorf("%w: amount must be positive", ErrInvalidPayment)
	}

	currency, err := normalizeCurrency(req.Currency)
	if err != nil {
		return Payment{}, err
	}

	existing, found, err := s.repository.FindByIdempotencyKey(
		ctx,
		req.TenantID,
		req.IdempotencyKey,
	)
	if err != nil {
		return Payment{}, fmt.Errorf("lookup payment idempotency key: %w", err)
	}

	if found {
		if existing.ReservationID != req.ReservationID ||
			existing.AmountMinor != req.AmountMinor ||
			existing.Currency != currency ||
			existing.ProviderID != req.ProviderID {
			return Payment{}, ErrPaymentConflict
		}
		return existing, nil
	}

	now := s.now().UTC()

	payment := Payment{
		ID:             uuid.NewString(),
		TenantID:       req.TenantID,
		ReservationID:  req.ReservationID,
		ProviderID:     req.ProviderID,
		IdempotencyKey: req.IdempotencyKey,
		AmountMinor:    req.AmountMinor,
		Currency:       currency,
		Status:         StatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}

	// The database must enforce a UNIQUE constraint on
	// (tenant_id, idempotency_key). This closes the concurrent-create race.
	if err := s.repository.Create(ctx, payment); err != nil {
		return Payment{}, fmt.Errorf("persist payment: %w", err)
	}

	return payment, nil
}

func (s *Service) Authorize(
	ctx context.Context,
	payment Payment,
) error {
	if payment.Status != StatusPending {
		return fmt.Errorf("%w: payment is not pending", ErrInvalidTransition)
	}

	providerID, err := s.gateway.Authorize(ctx, payment)
	if err != nil {
		return fmt.Errorf("authorize payment with provider: %w", err)
	}

	if strings.TrimSpace(providerID) == "" {
		return errors.New("payment provider returned empty payment ID")
	}

	if err := s.repository.UpdateStatus(
		ctx,
		payment.TenantID,
		payment.ID,
		StatusPending,
		StatusAuthorized,
		providerID,
		s.now().UTC(),
	); err != nil {
		// Provider authorization may have succeeded. Reconciliation must
		// query the provider before retrying or cancelling this payment.
		return fmt.Errorf("persist payment authorization; reconciliation required: %w", err)
	}

	return nil
}

func (s *Service) Capture(
	ctx context.Context,
	payment Payment,
) error {
	if payment.Status != StatusAuthorized {
		return fmt.Errorf("%w: payment is not authorized", ErrInvalidTransition)
	}

	if payment.ProviderPaymentID == "" {
		return errors.New("provider payment ID is required")
	}

	if err := s.gateway.Capture(
		ctx,
		payment.ProviderPaymentID,
		payment.IdempotencyKey+":capture",
	); err != nil {
		return fmt.Errorf("capture payment: %w", err)
	}

	if err := s.repository.UpdateStatus(
		ctx,
		payment.TenantID,
		payment.ID,
		StatusAuthorized,
		StatusCaptured,
		payment.ProviderPaymentID,
		s.now().UTC(),
	); err != nil {
		return fmt.Errorf("persist capture result; reconciliation required: %w", err)
	}

	return nil
}

func (s *Service) Refund(
	ctx context.Context,
	payment Payment,
	amountMinor int64,
) error {
	if payment.Status != StatusCaptured {
		return fmt.Errorf("%w: only captured payments can be refunded", ErrInvalidTransition)
	}

	if amountMinor <= 0 || amountMinor > payment.AmountMinor {
		return fmt.Errorf("%w: invalid refund amount", ErrInvalidPayment)
	}

	if err := s.gateway.Refund(
		ctx,
		payment.ProviderPaymentID,
		amountMinor,
		payment.IdempotencyKey+":refund",
	); err != nil {
		return fmt.Errorf("refund payment: %w", err)
	}

	if amountMinor == payment.AmountMinor {
		if err := s.repository.UpdateStatus(
			ctx,
			payment.TenantID,
			payment.ID,
			StatusCaptured,
			StatusRefunded,
			payment.ProviderPaymentID,
			s.now().UTC(),
		); err != nil {
			return fmt.Errorf("persist refund result; reconciliation required: %w", err)
		}
	}

	// Partial refunds need a durable refund ledger and cumulative refund
	// accounting. They must not be represented as a fully refunded payment.
	return nil
}

func normalizeCurrency(currency string) (string, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 {
		return "", fmt.Errorf("%w: invalid currency", ErrInvalidPayment)
	}
	for _, r := range currency {
		if r < 'A' || r > 'Z' {
			return "", fmt.Errorf("%w: invalid currency", ErrInvalidPayment)
		}
	}
	return currency, nil
}