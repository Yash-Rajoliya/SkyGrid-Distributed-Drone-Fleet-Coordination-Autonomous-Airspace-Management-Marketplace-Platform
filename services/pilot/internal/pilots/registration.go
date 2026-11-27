package pilots

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidPilot       = errors.New("invalid pilot")
	ErrPilotAlreadyExists = errors.New("pilot already exists")
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusActive    Status = "ACTIVE"
	StatusSuspended Status = "SUSPENDED"
	StatusInactive  Status = "INACTIVE"
)

type Pilot struct {
	ID        string
	TenantID  string
	RegionID  string
	FirstName string
	LastName  string
	Email     string
	Status    Status

	CreatedAt time.Time
	UpdatedAt time.Time
}

type RegistrationRequest struct {
	TenantID  string
	RegionID  string
	FirstName string
	LastName  string
	Email     string
}

func Register(req RegistrationRequest, now time.Time) (Pilot, error) {
	if err := validateRegistration(req); err != nil {
		return Pilot{}, err
	}

	now = now.UTC()

	return Pilot{
		ID:        uuid.NewString(),
		TenantID:  req.TenantID,
		RegionID:  req.RegionID,
		FirstName: strings.TrimSpace(req.FirstName),
		LastName:  strings.TrimSpace(req.LastName),
		Email:     strings.ToLower(strings.TrimSpace(req.Email)),
		Status:    StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func validateRegistration(req RegistrationRequest) error {
	if strings.TrimSpace(req.TenantID) == "" {
		return fmt.Errorf("%w: tenant_id is required", ErrInvalidPilot)
	}

	if strings.TrimSpace(req.RegionID) == "" {
		return fmt.Errorf("%w: region_id is required", ErrInvalidPilot)
	}

	if strings.TrimSpace(req.FirstName) == "" {
		return fmt.Errorf("%w: first_name is required", ErrInvalidPilot)
	}

	if strings.TrimSpace(req.LastName) == "" {
		return fmt.Errorf("%w: last_name is required", ErrInvalidPilot)
	}

	email := strings.TrimSpace(req.Email)
	if email == "" || !strings.Contains(email, "@") {
		return fmt.Errorf("%w: valid email is required", ErrInvalidPilot)
	}

	return nil
}