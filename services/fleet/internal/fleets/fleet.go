package fleets

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidFleet = errors.New("invalid fleet")
)

type Status string

const (
	StatusActive     Status = "ACTIVE"
	StatusDegraded   Status = "DEGRADED"
	StatusSuspended  Status = "SUSPENDED"
	StatusDecommissioned Status = "DECOMMISSIONED"
)

type OperationMode string

const (
	ModeManual OperationMode = "MANUAL"
	ModeSemi   OperationMode = "SEMI_AUTONOMOUS"
	ModeFull   OperationMode = "FULLY_AUTONOMOUS"
)

type Fleet struct {
	ID              string
	TenantID        string
	RegionID        string
	Name            string
	Status          Status
	OperationMode   OperationMode
	DroneCount      int
	ActiveDroneCount int
	ActiveMissionCount int

	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateRequest struct {
	TenantID      string
	RegionID      string
	Name          string
	OperationMode OperationMode
}

func NewFleet(req CreateRequest, now time.Time) (Fleet, error) {
	if strings.TrimSpace(req.TenantID) == "" {
		return Fleet{}, fmt.Errorf("%w: tenant_id is required", ErrInvalidFleet)
	}

	if strings.TrimSpace(req.RegionID) == "" {
		return Fleet{}, fmt.Errorf("%w: region_id is required", ErrInvalidFleet)
	}

	if strings.TrimSpace(req.Name) == "" {
		return Fleet{}, fmt.Errorf("%w: name is required", ErrInvalidFleet)
	}

	switch req.OperationMode {
	case ModeManual, ModeSemi, ModeFull:
	default:
		return Fleet{}, fmt.Errorf("%w: invalid operation mode", ErrInvalidFleet)
	}

	now = now.UTC()

	return Fleet{
		ID:                uuid.NewString(),
		TenantID:          req.TenantID,
		RegionID:          req.RegionID,
		Name:              req.Name,
		Status:            StatusActive,
		OperationMode:     req.OperationMode,
		DroneCount:        0,
		ActiveDroneCount:  0,
		ActiveMissionCount: 0,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}