package reservations

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrReservationConflict = errors.New("airspace reservation conflict")

type ConflictReason string

const (
	ConflictTimeAltitude ConflictReason = "TIME_ALTITUDE_OVERLAP"
	ConflictSameDrone    ConflictReason = "DRONE_ALREADY_RESERVED"
	ConflictSameMission  ConflictReason = "MISSION_ALREADY_RESERVED"
	ConflictCapacity     ConflictReason = "CAPACITY_EXCEEDED"
)

type Conflict struct {
	ExistingReservationID string
	IncomingMissionID     string
	Reason                ConflictReason
}

func DetectConflict(candidate Reservation, existing []Reservation) *Conflict {
	for _, current := range existing {
		if current.ID != "" && candidate.ID != "" && current.ID == candidate.ID {
			continue
		}

		if !isBlockingStatus(current.Status) {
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

		// Prevent double booking of the same drone across overlapping time slots
		// even if requested altitude bands are disjoint or adjusted.
		if strings.TrimSpace(candidate.DroneID) != "" &&
			current.DroneID == candidate.DroneID {
			return &Conflict{
				ExistingReservationID: current.ID,
				IncomingMissionID:     candidate.MissionID,
				Reason:                ConflictSameDrone,
			}
		}

		if strings.TrimSpace(candidate.MissionID) != "" &&
			current.MissionID == candidate.MissionID {
			return &Conflict{
				ExistingReservationID: current.ID,
				IncomingMissionID:     candidate.MissionID,
				Reason:                ConflictSameMission,
			}
		}

		if !overlapsAltitude(
			candidate.MinAltitude,
			candidate.MaxAltitude,
			current.MinAltitude,
			current.MaxAltitude,
		) {
			continue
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
	if aStart.IsZero() || aEnd.IsZero() || !aEnd.After(aStart) {
		return false
	}
	if bStart.IsZero() || bEnd.IsZero() || !bEnd.After(bStart) {
		return false
	}
	// Half-open intervals allow one reservation to end exactly when
	// the next begins.
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

func overlapsAltitude(aMin, aMax, bMin, bMax float64) bool {
	if !isValidAltitudeRange(aMin, aMax) || !isValidAltitudeRange(bMin, bMax) {
		return false
	}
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