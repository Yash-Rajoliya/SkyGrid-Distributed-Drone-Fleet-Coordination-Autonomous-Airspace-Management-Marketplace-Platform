package reservations

import (
	"errors"
	"fmt"
	"time"
)

var ErrReservationConflict = errors.New("airspace reservation conflict")

type ConflictReason string

const (
	ConflictTimeAltitude ConflictReason = "TIME_ALTITUDE_OVERLAP"
	ConflictSameDrone   ConflictReason = "DRONE_ALREADY_RESERVED"
	ConflictCapacity    ConflictReason = "CAPACITY_EXCEEDED"
)

type Conflict struct {
	ExistingReservationID string
	IncomingMissionID     string
	Reason                ConflictReason
}

func DetectConflict(candidate Reservation, existing []Reservation) *Conflict {
	for _, current := range existing {
		if current.ID == candidate.ID {
			continue
		}

		if current.Status != StatusPending &&
			current.Status != StatusConfirmed {
			continue
		}

		if current.RegionID != candidate.RegionID ||
			current.AirspaceID != candidate.AirspaceID {
			continue
		}

		if !overlapsTime(
			candidate.StartTime,
			candidate.EndTime,
			current.StartTime,
			current.EndTime,
		) {
			continue
		}

		if !overlapsAltitude(
			candidate.MinAltitude,
			candidate.MaxAltitude,
			current.MinAltitude,
			current.MaxAltitude,
		) {
			continue
		}

		if current.DroneID == candidate.DroneID {
			return &Conflict{
				ExistingReservationID: current.ID,
				IncomingMissionID:     candidate.MissionID,
				Reason:                ConflictSameDrone,
			}
		}

		return &Conflict{
			ExistingReservationID: current.ID,
			IncomingMissionID:     candidate.MissionID,
			Reason:                ConflictTimeAltitude,
		}
	}

	return nil
}

func overlapsTime(aStart, aEnd, bStart, bEnd time.Time) bool {
	// Half-open intervals allow one reservation to end exactly when
	// the next begins.
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

func overlapsAltitude(aMin, aMax, bMin, bMax float64) bool {
	return aMin < bMax && bMin < aMax
}

func ValidateNoConflict(candidate Reservation, existing []Reservation) error {
	if conflict := DetectConflict(candidate, existing); conflict != nil {
		return fmt.Errorf(
			"%w: reason=%s existing_reservation=%s mission=%s",
			ErrReservationConflict,
			conflict.Reason,
			conflict.ExistingReservationID,
			conflict.IncomingMissionID,
		)
	}

	return nil
}