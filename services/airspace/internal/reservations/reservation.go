package reservations

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidReservation = errors.New("invalid airspace reservation")
	ErrInvalidTransition  = errors.New("invalid reservation transition")
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusConfirmed Status = "CONFIRMED"
	StatusCancelled Status = "CANCELLED"
	StatusExpired   Status = "EXPIRED"
	StatusCompleted Status = "COMPLETED"
)

type Reservation struct {
	ID          string
	TenantID    string
	RegionID    string
	FleetID     string
	DroneID     string
	MissionID   string
	AirspaceID  string
	StartTime   time.Time
	EndTime     time.Time
	MinAltitude float64
	MaxAltitude float64
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int64
}

type CreateRequest struct {
	TenantID    string
	RegionID    string
	FleetID     string
	DroneID     string
	MissionID   string
	AirspaceID  string
	StartTime   time.Time
	EndTime     time.Time
	MinAltitude float64
	MaxAltitude float64
}

func New(req CreateRequest, now time.Time) (Reservation, error) {
	required := map[string]string{
		"tenant_id":   req.TenantID,
		"region_id":   req.RegionID,
		"fleet_id":    req.FleetID,
		"drone_id":    req.DroneID,
		"mission_id":  req.MissionID,
		"airspace_id": req.AirspaceID,
	}

	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return Reservation{}, fmt.Errorf(
				"%w: %s is required",
				ErrInvalidReservation,
				field,
			)
		}
	}

	if req.StartTime.IsZero() ||
		req.EndTime.IsZero() ||
		!req.EndTime.After(req.StartTime) {
		return Reservation{}, fmt.Errorf(
			"%w: invalid time interval",
			ErrInvalidReservation,
		)
	}

	if !isValidAltitudeRange(req.MinAltitude, req.MaxAltitude) {
		return Reservation{}, fmt.Errorf(
			"%w: invalid altitude interval",
			ErrInvalidReservation,
		)
	}

	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	return Reservation{
		ID:          uuid.NewString(),
		TenantID:    strings.TrimSpace(req.TenantID),
		RegionID:    strings.TrimSpace(req.RegionID),
		FleetID:     strings.TrimSpace(req.FleetID),
		DroneID:     strings.TrimSpace(req.DroneID),
		MissionID:   strings.TrimSpace(req.MissionID),
		AirspaceID:  strings.TrimSpace(req.AirspaceID),
		StartTime:   req.StartTime.UTC(),
		EndTime:     req.EndTime.UTC(),
		MinAltitude: req.MinAltitude,
		MaxAltitude: req.MaxAltitude,
		Status:      StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}, nil
}

func (r *Reservation) Transition(next Status, now time.Time) error {
	if r == nil {
		return fmt.Errorf("%w: nil reservation", ErrInvalidTransition)
	}

	allowed := false

	switch r.Status {
	case StatusPending:
		allowed = next == StatusConfirmed ||
			next == StatusCancelled ||
			next == StatusExpired
	case StatusConfirmed:
		allowed = next == StatusCancelled ||
			next == StatusExpired ||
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

	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	r.Status = next
	r.UpdatedAt = now
	r.Version++

	return nil
}

func (r Reservation) ActiveAt(t time.Time) bool {
	if r.Status != StatusConfirmed {
		return false
	}

	return !t.Before(r.StartTime) && t.Before(r.EndTime)
}