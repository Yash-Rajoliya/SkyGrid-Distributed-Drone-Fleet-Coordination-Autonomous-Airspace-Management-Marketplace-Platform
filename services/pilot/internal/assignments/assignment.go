package assignments

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidAssignment = errors.New("invalid pilot assignment")
)

type Status string

const (
	Assigned  Status = "ASSIGNED"
	Accepted  Status = "ACCEPTED"
	Rejected  Status = "REJECTED"
	Completed Status = "COMPLETED"
	Cancelled Status = "CANCELLED"
)

type Assignment struct {
	ID        string
	TenantID  string
	PilotID   string
	MissionID string
	DroneID   string
	Status    Status

	AssignedAt time.Time
	AcceptedAt *time.Time
	CompletedAt *time.Time
}

type CreateRequest struct {
	TenantID  string
	PilotID   string
	MissionID string
	DroneID   string
}

func NewAssignment(
	req CreateRequest,
	now time.Time,
) (Assignment, error) {
	if req.TenantID == "" ||
		req.PilotID == "" ||
		req.MissionID == "" ||
		req.DroneID == "" {
		return Assignment{}, fmt.Errorf(
			"%w: tenant, pilot, mission and drone are required",
			ErrInvalidAssignment,
		)
	}

	return Assignment{
		ID:         uuid.NewString(),
		TenantID:   req.TenantID,
		PilotID:    req.PilotID,
		MissionID:  req.MissionID,
		DroneID:    req.DroneID,
		Status:     Assigned,
		AssignedAt: now.UTC(),
	}, nil
}

func (a *Assignment) Accept(now time.Time) error {
	if a.Status != Assigned {
		return fmt.Errorf(
			"%w: cannot accept assignment in state %s",
			ErrInvalidAssignment,
			a.Status,
		)
	}

	t := now.UTC()
	a.AcceptedAt = &t
	a.Status = Accepted

	return nil
}

func (a *Assignment) Complete(now time.Time) error {
	if a.Status != Accepted {
		return fmt.Errorf(
			"%w: cannot complete assignment in state %s",
			ErrInvalidAssignment,
			a.Status,
		)
	}

	t := now.UTC()
	a.CompletedAt = &t
	a.Status = Completed

	return nil
}

func (a *Assignment) Cancel() error {
	switch a.Status {
	case Assigned, Accepted:
		a.Status = Cancelled
		return nil
	default:
		return fmt.Errorf(
			"%w: cannot cancel assignment in state %s",
			ErrInvalidAssignment,
			a.Status,
		)
	}
}