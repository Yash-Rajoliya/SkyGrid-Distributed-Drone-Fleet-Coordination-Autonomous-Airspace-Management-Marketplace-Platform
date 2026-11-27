package state

import (
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	Draft      Status = "DRAFT"
	Created    Status = "CREATED"
	Assigned   Status = "ASSIGNED"
	Starting   Status = "STARTING"
	Active     Status = "ACTIVE"
	Paused     Status = "PAUSED"
	Completed  Status = "COMPLETED"
	Failed     Status = "FAILED"
	Cancelled  Status = "CANCELLED"
	Recovering Status = "RECOVERING"
)

var (
	ErrInvalidTransition = errors.New("invalid mission state transition")
	ErrVersionConflict   = errors.New("mission version conflict")
)

type Mission struct {
	ID             string
	TenantID       string
	RegionID       string
	FleetID        string
	DroneID        string
	Status         Status
	Version        int64
	UpdatedAt      time.Time
	HumanTakeover   bool
	SafetyHold      bool
	ActiveCommandID string
}

func Allowed(from, to Status) bool {
	switch from {
	case Draft:
		return to == Created || to == Cancelled
	case Created:
		return to == Assigned || to == Cancelled || to == Failed
	case Assigned:
		return to == Starting || to == Cancelled || to == Failed
	case Starting:
		return to == Active || to == Failed || to == Recovering || to == Paused
	case Active:
		return to == Paused || to == Completed || to == Failed ||
			to == Recovering || to == Cancelled
	case Paused:
		return to == Active || to == Cancelled || to == Failed || to == Recovering
	case Recovering:
		return to == Active || to == Paused || to == Failed || to == Cancelled
	default:
		return false
	}
}

func Transition(m *Mission, expectedVersion int64, next Status, now time.Time) error {
	if m == nil {
		return errors.New("mission is required")
	}
	if m.Version != expectedVersion {
		return fmt.Errorf(
			"%w: expected=%d actual=%d",
			ErrVersionConflict,
			expectedVersion,
			m.Version,
		)
	}
	if !Allowed(m.Status, next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, m.Status, next)
	}

	// Human takeover and safety holds prohibit an ordinary autonomous
	// resume/start. Emergency and safety transitions are handled explicitly
	// by the intervention/safety authority, not by bypassing this machine.
	if (m.HumanTakeover || m.SafetyHold) && next == Active {
		return errors.New("cannot activate mission while takeover or safety hold is active")
	}

	m.Status = next
	m.Version++
	m.UpdatedAt = now.UTC()
	return nil
}