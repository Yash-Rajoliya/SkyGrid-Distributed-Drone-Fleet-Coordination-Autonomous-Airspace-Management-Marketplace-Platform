package listings

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidListing = errors.New("invalid marketplace listing")
	ErrListingClosed  = errors.New("marketplace listing is not active")
)

type Status string

const (
	StatusDraft     Status = "DRAFT"
	StatusActive    Status = "ACTIVE"
	StatusPaused    Status = "PAUSED"
	StatusClosed    Status = "CLOSED"
	StatusSuspended Status = "SUSPENDED"
)

type ServiceType string

const (
	ServiceDelivery       ServiceType = "DELIVERY"
	ServiceInspection     ServiceType = "INSPECTION"
	ServiceMapping        ServiceType = "MAPPING"
	ServiceSurvey         ServiceType = "SURVEY"
	ServiceAirspaceAccess ServiceType = "AIRSPACE_ACCESS"
)

type Listing struct {
	ID          string
	TenantID    string
	ProviderID  string
	RegionID    string
	Title       string
	Description string
	ServiceType ServiceType
	Status      Status
	Currency    string
	BasePriceMinor int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int64
}

type CreateRequest struct {
	ID             string
	TenantID       string
	ProviderID     string
	RegionID       string
	Title          string
	Description    string
	ServiceType    ServiceType
	Currency       string
	BasePriceMinor int64
}

func New(req CreateRequest, now time.Time) (Listing, error) {
	if strings.TrimSpace(req.ID) == "" ||
		strings.TrimSpace(req.TenantID) == "" ||
		strings.TrimSpace(req.ProviderID) == "" ||
		strings.TrimSpace(req.RegionID) == "" ||
		strings.TrimSpace(req.Title) == "" {
		return Listing{}, fmt.Errorf(
			"%w: listing, tenant, provider, region and title are required",
			ErrInvalidListing,
		)
	}

	switch req.ServiceType {
	case ServiceDelivery, ServiceInspection, ServiceMapping,
		ServiceSurvey, ServiceAirspaceAccess:
	default:
		return Listing{}, fmt.Errorf("%w: unsupported service type", ErrInvalidListing)
	}

	if len(req.Currency) != 3 {
		return Listing{}, fmt.Errorf("%w: currency must be an ISO 4217 code", ErrInvalidListing)
	}

	if req.BasePriceMinor < 0 {
		return Listing{}, fmt.Errorf("%w: base price cannot be negative", ErrInvalidListing)
	}

	now = now.UTC()

	return Listing{
		ID:             req.ID,
		TenantID:       req.TenantID,
		ProviderID:     req.ProviderID,
		RegionID:       req.RegionID,
		Title:          strings.TrimSpace(req.Title),
		Description:    strings.TrimSpace(req.Description),
		ServiceType:    req.ServiceType,
		Status:         StatusDraft,
		Currency:       strings.ToUpper(req.Currency),
		BasePriceMinor: req.BasePriceMinor,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}, nil
}

func (l *Listing) Activate(now time.Time) error {
	if l.Status != StatusDraft && l.Status != StatusPaused {
		return fmt.Errorf("%w: cannot activate from %s", ErrListingClosed, l.Status)
	}

	l.Status = StatusActive
	l.UpdatedAt = now.UTC()
	l.Version++
	return nil
}

func (l *Listing) Pause(now time.Time) error {
	if l.Status != StatusActive {
		return fmt.Errorf("%w: cannot pause from %s", ErrListingClosed, l.Status)
	}

	l.Status = StatusPaused
	l.UpdatedAt = now.UTC()
	l.Version++
	return nil
}

func (l Listing) IsBookable() bool {
	return l.Status == StatusActive
}