package slots

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/reservations"
)

var ErrNoAvailableSlot = errors.New("no available airspace slot")

type Request struct {
	TenantID      string
	FleetID       string
	DroneID       string
	MissionID     string
	RegionID      string
	AirspaceID    string
	EarliestStart time.Time
	LatestStart   time.Time
	Duration      time.Duration
	SlotInterval  time.Duration
	MinAltitude   float64
	MaxAltitude   float64
	MaxConcurrent int
	Existing      []reservations.Reservation
}

type Slot struct {
	StartTime time.Time
	EndTime   time.Time
}

type AllocationResult struct {
	Slot        Slot
	Reservation reservations.Reservation
}

// Allocator serializes slot allocation and in-memory reservation commitment
// per region + airspace scope to prevent concurrent allocation races.
type Allocator struct {
	mu       sync.Mutex
	locks    map[string]*sync.Mutex
	reserved map[string][]reservations.Reservation
}

func NewAllocator() *Allocator {
	return &Allocator{
		locks:    make(map[string]*sync.Mutex),
		reserved: make(map[string][]reservations.Reservation),
	}
}

func (a *Allocator) scopeLock(regionID, airspaceID string) *sync.Mutex {
	scope := strings.TrimSpace(regionID) + "::" + strings.TrimSpace(airspaceID)
	a.mu.Lock()
	defer a.mu.Unlock()

	lk, ok := a.locks[scope]
	if !ok {
		lk = &sync.Mutex{}
		a.locks[scope] = lk
	}
	return lk
}

func (a *Allocator) AllocateAndReserve(req Request, now time.Time) (AllocationResult, error) {
	if err := validateRequest(req); err != nil {
		return AllocationResult{}, err
	}

	lk := a.scopeLock(req.RegionID, req.AirspaceID)
	lk.Lock()
	defer lk.Unlock()

	scopeKey := strings.TrimSpace(req.RegionID) + "::" + strings.TrimSpace(req.AirspaceID)

	a.mu.Lock()
	combined := make([]reservations.Reservation, 0, len(req.Existing)+len(a.reserved[scopeKey]))
	combined = append(combined, req.Existing...)
	combined = append(combined, a.reserved[scopeKey]...)
	a.mu.Unlock()

	slot, err := findAvailableSlot(req, combined)
	if err != nil {
		return AllocationResult{}, err
	}

	tenantID := firstNonEmpty(req.TenantID, "default-tenant")
	fleetID := firstNonEmpty(req.FleetID, "default-fleet")
	droneID := firstNonEmpty(req.DroneID, "unassigned-drone")
	missionID := firstNonEmpty(req.MissionID, "unassigned-mission")

	res, err := reservations.New(reservations.CreateRequest{
		TenantID:    tenantID,
		RegionID:    req.RegionID,
		FleetID:     fleetID,
		DroneID:     droneID,
		MissionID:   missionID,
		AirspaceID:  req.AirspaceID,
		StartTime:   slot.StartTime,
		EndTime:     slot.EndTime,
		MinAltitude: req.MinAltitude,
		MaxAltitude: req.MaxAltitude,
	}, now)
	if err != nil {
		return AllocationResult{}, err
	}

	a.mu.Lock()
	a.reserved[scopeKey] = append(a.reserved[scopeKey], res)
	a.mu.Unlock()

	return AllocationResult{
		Slot:        slot,
		Reservation: res,
	}, nil
}

func Allocate(req Request) (Slot, error) {
	if err := validateRequest(req); err != nil {
		return Slot{}, err
	}

	existing := append([]reservations.Reservation(nil), req.Existing...)
	return findAvailableSlot(req, existing)
}

func validateRequest(req Request) error {
	if strings.TrimSpace(req.RegionID) == "" || strings.TrimSpace(req.AirspaceID) == "" {
		return errors.New("region_id and airspace_id are required")
	}

	if req.EarliestStart.IsZero() ||
		req.LatestStart.IsZero() ||
		req.LatestStart.Before(req.EarliestStart) {
		return errors.New("invalid allocation time range")
	}

	if req.Duration <= 0 || req.SlotInterval <= 0 {
		return errors.New("duration and slot interval must be positive")
	}

	if req.MinAltitude < 0 || req.MaxAltitude <= req.MinAltitude {
		return errors.New("invalid altitude interval")
	}

	if req.MaxConcurrent <= 0 {
		return errors.New("max_concurrent must be positive")
	}

	return nil
}

func findAvailableSlot(req Request, existing []reservations.Reservation) (Slot, error) {
	sort.Slice(existing, func(i, j int) bool {
		return existing[i].StartTime.Before(existing[j].StartTime)
	})

	earliest := req.EarliestStart.UTC()
	latest := req.LatestStart.UTC()

	for start := earliest; !start.After(latest); start = start.Add(req.SlotInterval) {
		end := start.Add(req.Duration)

		candidate := reservations.Reservation{
			RegionID:    req.RegionID,
			AirspaceID:  req.AirspaceID,
			DroneID:     req.DroneID,
			MissionID:   req.MissionID,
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

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}