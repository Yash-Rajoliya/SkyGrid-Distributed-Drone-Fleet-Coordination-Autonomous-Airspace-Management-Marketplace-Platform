package drones

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidDrone       = errors.New("invalid drone")
	ErrDroneAlreadyExists = errors.New("drone already exists")
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusActive    Status = "ACTIVE"
	StatusSuspended Status = "SUSPENDED"
	StatusRetired   Status = "RETIRED"
)

type Drone struct {
	ID                 string
	TenantID           string
	FleetID            string
	RegionID           string
	RegistrationNumber string
	Manufacturer       string
	Model              string
	Status             Status

	CreatedAt time.Time
	UpdatedAt time.Time
}

type RegistrationRequest struct {
	TenantID           string
	FleetID            string
	RegionID           string
	RegistrationNumber string
	Manufacturer       string
	Model              string
}

type Registry interface {
	ExistsByRegistrationNumber(
		ctx context.Context,
		tenantID string,
		registrationNumber string,
	) (bool, error)

	Create(ctx context.Context, drone Drone) error
}

type Service struct {
	registry Registry
	now      func() time.Time
}

func NewService(registry Registry) *Service {
	return &Service{
		registry: registry,
		now:      time.Now,
	}
}

func (s *Service) Register(
	ctx context.Context,
	req RegistrationRequest,
) (Drone, error) {
	if err := validateRegistration(req); err != nil {
		return Drone{}, err
	}

	exists, err := s.registry.ExistsByRegistrationNumber(
		ctx,
		req.TenantID,
		req.RegistrationNumber,
	)
	if err != nil {
		return Drone{}, fmt.Errorf("check drone registration: %w", err)
	}

	if exists {
		return Drone{}, ErrDroneAlreadyExists
	}

	now := s.now().UTC()

	drone := Drone{
		ID:                 uuid.NewString(),
		TenantID:           req.TenantID,
		FleetID:            req.FleetID,
		RegionID:           req.RegionID,
		RegistrationNumber: req.RegistrationNumber,
		Manufacturer:       req.Manufacturer,
		Model:              req.Model,
		Status:             StatusPending,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.registry.Create(ctx, drone); err != nil {
		return Drone{}, fmt.Errorf("create drone: %w", err)
	}

	return drone, nil
}

func validateRegistration(req RegistrationRequest) error {
	fields := map[string]string{
		"tenant_id":            req.TenantID,
		"fleet_id":             req.FleetID,
		"region_id":            req.RegionID,
		"registration_number":  req.RegistrationNumber,
		"manufacturer":         req.Manufacturer,
		"model":                req.Model,
	}

	for name, value := range fields {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%w: %s is required", ErrInvalidDrone, name)
		}
	}

	return nil
}