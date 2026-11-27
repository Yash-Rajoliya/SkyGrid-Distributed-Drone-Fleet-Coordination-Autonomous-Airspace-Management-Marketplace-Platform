package tests

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/geography"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/reservations"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/slots"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/zones"
)

func TestRestrictedZoneValidation(t *testing.T) {
	now := time.Now().UTC()

	zone := zones.RestrictedZone{
		ID:       "zone-1",
		RegionID: "region-1",
		Name:     "Restricted Area",
		Polygon: zones.Polygon{Vertices: []zones.Point{
			{Latitude: 10, Longitude: 10},
			{Latitude: 10, Longitude: 11},
			{Latitude: 11, Longitude: 11},
			{Latitude: 11, Longitude: 10},
		}},
		Altitude:       zones.AltitudeBand{MinimumMeters: 0, MaximumMeters: 150},
		EffectiveFrom:  now,
		EffectiveUntil: now.Add(time.Hour),
		Active:         true,
		Version:        1,
	}

	if err := zones.ValidateRestrictedZone(zone); err != nil {
		t.Fatalf("ValidateRestrictedZone() error = %v", err)
	}

	if !zone.EffectiveAt(now.Add(time.Minute)) {
		t.Fatal("expected zone to be effective")
	}

	if !zone.BlocksAltitude(100) {
		t.Fatal("expected altitude to be blocked")
	}
}

func TestPointInPolygonAndBoundary(t *testing.T) {
	polygon := geography.Polygon{Vertices: []geography.Point{
		{Latitude: 0, Longitude: 0},
		{Latitude: 0, Longitude: 2},
		{Latitude: 2, Longitude: 2},
		{Latitude: 2, Longitude: 0},
	}}

	inside, err := geography.PointInPolygon(
		geography.Point{Latitude: 1, Longitude: 1},
		polygon,
	)
	if err != nil {
		t.Fatalf("PointInPolygon() error = %v", err)
	}
	if !inside {
		t.Fatal("expected point to be inside polygon")
	}

	onEdge, err := geography.PointInPolygon(
		geography.Point{Latitude: 0, Longitude: 1},
		polygon,
	)
	if err != nil {
		t.Fatalf("PointInPolygon() edge error = %v", err)
	}
	if !onEdge {
		t.Fatal("expected point on polygon edge to be contained")
	}

	outside, err := geography.PointInPolygon(
		geography.Point{Latitude: 5, Longitude: 5},
		polygon,
	)
	if err != nil {
		t.Fatalf("PointInPolygon() error = %v", err)
	}
	if outside {
		t.Fatal("expected point to be outside polygon")
	}
}

func TestReservationConflictDetection(t *testing.T) {
	start := time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC)

	existing := reservations.Reservation{
		ID:          "reservation-1",
		RegionID:    "region-1",
		AirspaceID:  "corridor-1",
		DroneID:     "drone-1",
		MissionID:   "mission-1",
		StartTime:   start,
		EndTime:     start.Add(30 * time.Minute),
		MinAltitude: 50,
		MaxAltitude: 100,
		Status:      reservations.StatusConfirmed,
	}

	candidate := reservations.Reservation{
		ID:          "reservation-2",
		RegionID:    "region-1",
		AirspaceID:  "corridor-1",
		DroneID:     "drone-2",
		MissionID:   "mission-2",
		StartTime:   start.Add(10 * time.Minute),
		EndTime:     start.Add(40 * time.Minute),
		MinAltitude: 75,
		MaxAltitude: 125,
		Status:      reservations.StatusPending,
	}

	err := reservations.ValidateNoConflict(candidate, []reservations.Reservation{existing})
	if !errors.Is(err, reservations.ErrReservationConflict) {
		t.Fatalf("expected reservation conflict, got %v", err)
	}
}

func TestAdjacentReservationIntervalsDoNotConflict(t *testing.T) {
	start := time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC)

	existing := reservations.Reservation{
		ID:          "reservation-1",
		RegionID:    "region-1",
		AirspaceID:  "corridor-1",
		DroneID:     "drone-1",
		StartTime:   start,
		EndTime:     start.Add(30 * time.Minute),
		MinAltitude: 50,
		MaxAltitude: 100,
		Status:      reservations.StatusConfirmed,
	}

	candidate := reservations.Reservation{
		ID:          "reservation-2",
		RegionID:    "region-1",
		AirspaceID:  "corridor-1",
		DroneID:     "drone-2",
		StartTime:   existing.EndTime,
		EndTime:     existing.EndTime.Add(30 * time.Minute),
		MinAltitude: 50,
		MaxAltitude: 100,
		Status:      reservations.StatusPending,
	}

	if err := reservations.ValidateNoConflict(candidate, []reservations.Reservation{existing}); err != nil {
		t.Fatalf("adjacent intervals should not conflict: %v", err)
	}
}

func TestSlotAllocatorFindsAvailableSlot(t *testing.T) {
	start := time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC)

	existing := reservations.Reservation{
		ID:          "reservation-1",
		RegionID:    "region-1",
		AirspaceID:  "corridor-1",
		DroneID:     "drone-1",
		StartTime:   start,
		EndTime:     start.Add(30 * time.Minute),
		MinAltitude: 20,
		MaxAltitude: 60,
		Status:      reservations.StatusConfirmed,
	}

	slot, err := slots.Allocate(slots.Request{
		RegionID:      "region-1",
		AirspaceID:    "corridor-1",
		EarliestStart: start,
		LatestStart:   start.Add(time.Hour),
		Duration:      20 * time.Minute,
		SlotInterval:  10 * time.Minute,
		MinAltitude:   20,
		MaxAltitude:   60,
		MaxConcurrent: 1,
		Existing:      []reservations.Reservation{existing},
	})

	if err != nil {
		t.Fatalf("Allocate() error = %v", err)
	}

	if slot.StartTime.Before(existing.EndTime) {
		t.Fatalf("allocated slot overlaps existing reservation: %+v", slot)
	}
}

func TestConcurrentAllocatorPreventsDoubleAllocation(t *testing.T) {
	start := time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC)
	alloc := slots.NewAllocator()

	const workers = 4
	var wg sync.WaitGroup
	results := make(chan slots.AllocationResult, workers)
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			res, err := alloc.AllocateAndReserve(slots.Request{
				TenantID:      "tenant-1",
				FleetID:       "fleet-1",
				DroneID:       "drone-" + string(rune('a'+idx)),
				MissionID:     "mission-" + string(rune('1'+idx)),
				RegionID:      "region-1",
				AirspaceID:    "corridor-1",
				EarliestStart: start,
				LatestStart:   start.Add(10 * time.Minute),
				Duration:      15 * time.Minute,
				SlotInterval:  15 * time.Minute,
				MinAltitude:   20,
				MaxAltitude:   60,
				MaxConcurrent: 1,
			}, start)
			if err != nil {
				errs <- err
				return
			}
			results <- res
		}(i)
	}

	wg.Wait()
	close(results)
	close(errs)

	var allocated []slots.Slot
	for r := range results {
		allocated = append(allocated, r.Slot)
	}

	if len(allocated) < 2 {
		t.Fatalf("expected at least 2 non-overlapping slots across 4 workers, got %d", len(allocated))
	}

	for i := 0; i < len(allocated); i++ {
		for j := i + 1; j < len(allocated); j++ {
			a, b := allocated[i], allocated[j]
			if a.StartTime.Before(b.EndTime) && b.StartTime.Before(a.EndTime) {
				t.Fatalf("concurrent allocation produced overlapping slots: %+v vs %+v", a, b)
			}
		}
	}
}