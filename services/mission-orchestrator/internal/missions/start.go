package missions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type StartValidator interface {
	ValidateStart(ctx context.Context, mission state.Mission) error
}

func Start(
	ctx context.Context,
	repo Repository,
	validator StartValidator,
	tenantID, missionID string,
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
		return state.Mission{}, errors.New("repository and start validator are required")
	}
	if strings.TrimSpace(tenantID) == "" || strings.TrimSpace(missionID) == "" {
		return state.Mission{}, errors.New("tenant_id and mission_id are required")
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
	if m.Status == state.Starting || m.Status == state.Active {
		return state.Mission{}, fmt.Errorf("mission is already %s", m.Status)
	}
	if m.Status != state.Assigned {
		return state.Mission{}, fmt.Errorf("cannot start mission in %s state", m.Status)
	}
	if err := validator.ValidateStart(ctx, m); err != nil {
		return state.Mission{}, fmt.Errorf("start validation failed: %w", err)
	}
	if err := state.Transition(&m, expectedVersion, state.Starting, now); err != nil {
		return state.Mission{}, err
	}
	if err := repo.Save(ctx, m, expectedVersion); err != nil {
		return state.Mission{}, fmt.Errorf("persist mission start: %w", err)
	}
	return m, nil
}