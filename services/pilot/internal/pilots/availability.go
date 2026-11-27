package pilots

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrInvalidAvailability = errors.New("invalid pilot availability")

type AvailabilityStatus string

const (
	Available   AvailabilityStatus = "AVAILABLE"
	Unavailable AvailabilityStatus = "UNAVAILABLE"
	OnDuty      AvailabilityStatus = "ON_DUTY"
)

type Availability struct {
	PilotID   string
	Status    AvailabilityStatus
	RegionID  string
	ValidFrom time.Time
	ValidTo   time.Time
	UpdatedAt time.Time
}

type AvailabilityStore struct {
	mu     sync.RWMutex
	states map[string]Availability
}

func NewAvailabilityStore() *AvailabilityStore {
	return &AvailabilityStore{
		states: make(map[string]Availability),
	}
}

func (s *AvailabilityStore) Set(
	availability Availability,
) error {
	if err := ValidateAvailability(availability); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.states[availability.PilotID] = availability

	return nil
}

func (s *AvailabilityStore) Get(
	pilotID string,
) (Availability, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	availability, ok := s.states[pilotID]
	return availability, ok
}

func ValidateAvailability(a Availability) error {
	if a.PilotID == "" {
		return fmt.Errorf("%w: pilot_id is required", ErrInvalidAvailability)
	}

	if a.RegionID == "" {
		return fmt.Errorf("%w: region_id is required", ErrInvalidAvailability)
	}

	switch a.Status {
	case Available, Unavailable, OnDuty:
	default:
		return fmt.Errorf(
			"%w: invalid status",
			ErrInvalidAvailability,
		)
	}

	if a.ValidFrom.IsZero() || a.ValidTo.IsZero() {
		return fmt.Errorf(
			"%w: availability interval is required",
			ErrInvalidAvailability,
		)
	}

	if !a.ValidTo.After(a.ValidFrom) {
		return fmt.Errorf(
			"%w: valid_to must be after valid_from",
			ErrInvalidAvailability,
		)
	}

	if a.UpdatedAt.IsZero() {
		return fmt.Errorf(
			"%w: updated_at is required",
			ErrInvalidAvailability,
		)
	}

	return nil
}