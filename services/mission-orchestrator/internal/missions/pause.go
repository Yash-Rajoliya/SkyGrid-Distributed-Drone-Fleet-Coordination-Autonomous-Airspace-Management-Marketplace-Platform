package missions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

func Pause(
	ctx context.Context,
	repo Repository,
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
	if repo == nil {
		return state.Mission{}, errors.New("repository is required")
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
	if m.Status == state.Paused {
		return state.Mission{}, fmt.Errorf("mission is already paused")
	}
	if err := state.Transition(&m, expectedVersion, state.Paused, now); err != nil {
		return state.Mission{}, err
	}
	if err := repo.Save(ctx, m, expectedVersion); err != nil {
		return state.Mission{}, fmt.Errorf("persist pause: %w", err)
	}
	return m, nil
}