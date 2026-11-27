package reservations

import (
	"errors"
	"fmt"
	"time"
)

var ErrCapacityExceeded = errors.New("airspace capacity exceeded")

type CapacityWindow struct {
	RegionID      string
	AirspaceID    string
	StartTime     time.Time
	EndTime       time.Time
	MaxConcurrent int
}

func ValidateCapacityWindow(w CapacityWindow) error {
	if w.RegionID == "" || w.AirspaceID == "" {
		return errors.New("region_id and airspace_id are required")
	}

	if w.StartTime.IsZero() ||
		w.EndTime.IsZero() ||
		!w.EndTime.After(w.StartTime) {
		return errors.New("invalid capacity window")
	}

	if w.MaxConcurrent <= 0 {
		return errors.New("max_concurrent must be positive")
	}

	return nil
}

// CheckCapacity checks reservations overlapping the requested window.
// The caller must serialize competing writes in the authoritative
// regional store; a read-only check cannot prevent concurrent overbooking.
func CheckCapacity(
	window CapacityWindow,
	reservations []Reservation,
) error {
	if err := ValidateCapacityWindow(window); err != nil {
		return err
	}

	var overlapping int

	for _, r := range reservations {
		if r.RegionID != window.RegionID ||
			r.AirspaceID != window.AirspaceID {
			continue
		}

		if r.Status != StatusPending && r.Status != StatusConfirmed {
			continue
		}

		if overlapsTime(
			window.StartTime,
			window.EndTime,
			r.StartTime,
			r.EndTime,
		) {
			overlapping++
		}
	}

	if overlapping >= window.MaxConcurrent {
		return fmt.Errorf(
			"%w: active=%d limit=%d",
			ErrCapacityExceeded,
			overlapping,
			window.MaxConcurrent,
		)
	}

	return nil
}