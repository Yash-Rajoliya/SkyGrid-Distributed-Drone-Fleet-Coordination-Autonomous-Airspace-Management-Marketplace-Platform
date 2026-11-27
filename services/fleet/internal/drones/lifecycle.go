package drones

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s == nil || s.repository == nil {
		return errors.New("lifecycle repository is required")
	}
	if strings.TrimSpace(tenantID) == "" || strings.TrimSpace(droneID) == "" {
		return errors.New("tenant_id and drone_id are required")
	}

	drone, err := s.repository.Get(ctx, tenantID, droneID)
	if err != nil {
		return fmt.Errorf("get drone lifecycle state: %w", err)
	}

	if drone.Status == next {
		return fmt.Errorf(
			"%w: already in status %s",
			ErrInvalidTransition,
			drone.Status,
		)
	}

	if !allowedTransition(drone.Status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidTransition,
			drone.Status,
			next,
		)
	}

	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}

	if err := s.repository.UpdateStatus(
		ctx,
		tenantID,
		droneID,
		drone.Status,
		next,
		nowFn().UTC(),
	); err != nil {
		return fmt.Errorf("update drone lifecycle: %w", err)
	}

	return nil
}

func allowedTransition(from, to Status) bool {
	if from == to {
		return false
	}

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