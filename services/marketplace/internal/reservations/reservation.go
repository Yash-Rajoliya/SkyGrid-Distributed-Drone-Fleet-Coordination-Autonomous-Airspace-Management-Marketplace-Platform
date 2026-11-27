package reservations

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidReservation = errors.New("invalid marketplace reservation")
	ErrInvalidTransition  = errors.New("invalid marketplace reservation transition")
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusConfirmed Status = "CONFIRMED"
	StatusCancelled Status = "CANCELLED"
	StatusCompleted Status = "COMPLETED"
	StatusFailed    Status = "FAILED"
)

type Reservation struct {
	ID             string
	TenantID       string
	CustomerID     string
	ProviderID     string
	ListingID      string
	RegionID       string
	AirspaceReservationID string
	StartTime      time.Time
	EndTime        time.Time
	PriceMinor     int64
	Currency       string
	Status         Status
	IdempotencyKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Version        int64
}

type CreateRequest struct {
	TenantID       string
	CustomerID     string
	ProviderID     string
	ListingID      string
	RegionID       string
	AirspaceReservationID string
	StartTime      time.Time
	EndTime        time.Time
	PriceMinor     int64
	Currency       string
	IdempotencyKey string
}

func New(req CreateRequest, now time.Time) (Reservation, error) {
	if req.TenantID == "" ||
		req.CustomerID == "" ||
		req.ProviderID == "" ||
		req.ListingID == "" ||
		req.RegionID == "" ||
		req.IdempotencyKey == "" {
		return Reservation{}, fmt.Errorf(
			"%w: required identity or idempotency field is missing",
			ErrInvalidReservation,
		)
	}

	if req.StartTime.IsZero() ||
		req.EndTime.IsZero() ||
		!req.EndTime.After(req.StartTime) {
		return Reservation{}, fmt.Errorf("%w: invalid time interval", ErrInvalidReservation)
	}

	if req.PriceMinor < 0 {
		return Reservation{}, fmt.Errorf("%w: price cannot be negative", ErrInvalidReservation)
	}

	if len(req.Currency) != 3 {
		return Reservation{}, fmt.Errorf("%w: invalid currency", ErrInvalidReservation)
	}

	now = now.UTC()

	return Reservation{
		ID:                    uuid.NewString(),
		TenantID:              req.TenantID,
		CustomerID:            req.CustomerID,
		ProviderID:            req.ProviderID,
		ListingID:             req.ListingID,
		RegionID:              req.RegionID,
		AirspaceReservationID: req.AirspaceReservationID,
		StartTime:             req.StartTime.UTC(),
		EndTime:               req.EndTime.UTC(),
		PriceMinor:            req.PriceMinor,
		Currency:              req.Currency,
		Status:                StatusPending,
		IdempotencyKey:        req.IdempotencyKey,
		CreatedAt:             now,
		UpdatedAt:             now,
		Version:               1,
	}, nil
}

func (r *Reservation) Transition(next Status, now time.Time) error {
	allowed := false

	switch r.Status {
	case StatusPending:
		allowed = next == StatusConfirmed ||
			next == StatusCancelled ||
			next == StatusFailed
	case StatusConfirmed:
		allowed = next == StatusCancelled ||
			next == StatusCompleted
	}

	if !allowed {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidTransition,
			r.Status,
			next,
		)
	}

	r.Status = next
	r.UpdatedAt = now.UTC()
	r.Version++
	return nil
}