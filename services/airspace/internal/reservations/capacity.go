package reservations

import (
	"errors"
	"fmt"
	"math"
	"strings"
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
	if strings.TrimSpace(w.RegionID) == "" || strings.TrimSpace(w.AirspaceID) == "" {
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
// Callers committing state should serialize competing writes in the
// authoritative store or via a serialized allocator.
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

		if !isBlockingStatus(r.Status) {
			continue
		}

		if r.StartTime.IsZero() || r.EndTime.IsZero() || !r.EndTime.After(r.StartTime) {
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

func isBlockingStatus(status Status) bool {
	return status == StatusPending || status == StatusConfirmed
}

func isValidAltitudeRange(minAlt, maxAlt float64) bool {
	if math.IsNaN(minAlt) || math.IsNaN(maxAlt) || math.IsInf(minAlt, 0) || math.IsInf(maxAlt, 0) {
		return false
	}
	return minAlt >= 0 && maxAlt > minAlt
}