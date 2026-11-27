package drones

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrInvalidTransition = errors.New("invalid drone lifecycle transition")

type LifecycleRepository interface {
	Get(ctx context.Context, tenantID, droneID string) (Drone, error)
	UpdateStatus(
		ctx context.Context,
		tenantID,
		droneID string,
		expected Status,
		next Status,
		updatedAt time.Time,
	) error
}

type LifecycleService struct {
	repository LifecycleRepository
	now        func() time.Time
}

func NewLifecycleService(repository LifecycleRepository) *LifecycleService {
	return &LifecycleService{
		repository: repository,
		now:        time.Now,
	}
}

func (s *LifecycleService) Transition(
	ctx context.Context,
	tenantID string,
	droneID string,
	next Status,
) error {
	drone, err := s.repository.Get(ctx, tenantID, droneID)
	if err != nil {
		return fmt.Errorf("get drone lifecycle state: %w", err)
	}

	if !allowedTransition(drone.Status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidTransition,
			drone.Status,
			next,
		)
	}

	if err := s.repository.UpdateStatus(
		ctx,
		tenantID,
		droneID,
		drone.Status,
		next,
		s.now().UTC(),
	); err != nil {
		return fmt.Errorf("update drone lifecycle: %w", err)
	}

	return nil
}

func allowedTransition(from, to Status) bool {
	switch from {
	case StatusPending:
		return to == StatusActive || to == StatusRetired
	case StatusActive:
		return to == StatusSuspended || to == StatusRetired
	case StatusSuspended:
		return to == StatusActive || to == StatusRetired
	case StatusRetired:
		return false
	default:
		return false
	}
}