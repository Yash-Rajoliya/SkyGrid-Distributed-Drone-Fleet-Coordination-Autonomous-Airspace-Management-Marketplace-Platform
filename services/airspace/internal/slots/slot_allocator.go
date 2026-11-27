package slots

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/reservations"
)

var ErrNoAvailableSlot = errors.New("no available airspace slot")

type Request struct {
	RegionID        string
	AirspaceID      string
	EarliestStart   time.Time
	LatestStart     time.Time
	Duration        time.Duration
	SlotInterval    time.Duration
	MinAltitude     float64
	MaxAltitude     float64
	MaxConcurrent   int
	Existing        []reservations.Reservation
}

type Slot struct {
	StartTime time.Time
	EndTime   time.Time
}

func Allocate(req Request) (Slot, error) {
	if req.RegionID == "" || req.AirspaceID == "" {
		return Slot{}, errors.New("region_id and airspace_id are required")
	}

	if req.EarliestStart.IsZero() ||
		req.LatestStart.IsZero() ||
		req.LatestStart.Before(req.EarliestStart) {
		return Slot{}, errors.New("invalid allocation time range")
	}

	if req.Duration <= 0 || req.SlotInterval <= 0 {
		return Slot{}, errors.New("duration and slot interval must be positive")
	}

	if req.MinAltitude < 0 || req.MaxAltitude <= req.MinAltitude {
		return Slot{}, errors.New("invalid altitude interval")
	}

	if req.MaxConcurrent <= 0 {
		return Slot{}, errors.New("max_concurrent must be positive")
	}

	existing := append([]reservations.Reservation(nil), req.Existing...)
	sort.Slice(existing, func(i, j int) bool {
		return existing[i].StartTime.Before(existing[j].StartTime)
	})

	for start := req.EarliestStart.UTC(); !start.After(req.LatestStart.UTC()); start = start.Add(req.SlotInterval) {
		end := start.Add(req.Duration)

		candidate := reservations.Reservation{
			RegionID:    req.RegionID,
			AirspaceID:  req.AirspaceID,
			StartTime:   start,
			EndTime:     end,
			MinAltitude: req.MinAltitude,
			MaxAltitude: req.MaxAltitude,
			Status:      reservations.StatusPending,
		}

		if err := reservations.ValidateNoConflict(candidate, existing); err != nil {
			continue
		}

		window := reservations.CapacityWindow{
			RegionID:      req.RegionID,
			AirspaceID:    req.AirspaceID,
			StartTime:     start,
			EndTime:       end,
			MaxConcurrent: req.MaxConcurrent,
		}

		if err := reservations.CheckCapacity(window, existing); err != nil {
			continue
		}

		return Slot{StartTime: start, EndTime: end}, nil
	}

	return Slot{}, fmt.Errorf(
		"%w between %s and %s",
		ErrNoAvailableSlot,
		req.EarliestStart,
		req.LatestStart,
	)
}