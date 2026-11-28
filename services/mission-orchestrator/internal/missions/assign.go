package missions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type AssignmentValidator interface {
	ValidateAssignment(ctx context.Context, mission state.Mission, droneID string) error
}

func Assign(
	ctx context.Context,
	repo Repository,
	validator AssignmentValidator,
	tenantID, missionID, droneID string,
	expectedVersion int64,
	now time.Time,
) (state.Mission, error) {
	if ctx == nil {
		return state.Mission{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return state.Mission{}, err
	}
	if repo == nil || validator == nil {
		return state.Mission{}, errors.New("repository and assignment validator are required")
	}
	if strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(missionID) == "" ||
		strings.TrimSpace(droneID) == "" {
		return state.Mission{}, fmt.Errorf("%w: tenant_id, mission_id, and drone_id are required", ErrInvalidMission)
	}
	if expectedVersion <= 0 {
		return state.Mission{}, state.ErrVersionConflict
	}

	m, err := repo.Get(ctx, tenantID, missionID)
	if err != nil {
		return state.Mission{}, err
	}
	if m.Version != expectedVersion {
		return state.Mission{}, state.ErrVersionConflict
	}
	if m.Status == state.Assigned ||
		m.Status == state.Starting ||
		m.Status == state.Active ||
		m.Status == state.Completed ||
		m.Status == state.Cancelled {
		return state.Mission{}, fmt.Errorf("cannot assign mission in %s state", m.Status)
	}

	if err := validator.ValidateAssignment(ctx, m, strings.TrimSpace(droneID)); err != nil {
		return state.Mission{}, fmt.Errorf("assignment validation failed: %w", err)
	}

	if err := state.Transition(&m, expectedVersion, state.Assigned, now); err != nil {
		return state.Mission{}, err
	}
	m.DroneID = strings.TrimSpace(droneID)

	if err := repo.Save(ctx, m, expectedVersion); err != nil {
		return state.Mission{}, fmt.Errorf("persist assignment: %w", err)
	}

	return m, nil
}