package missions

import (
	"context"
	"errors"
	"fmt"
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
	if repo == nil {
		return state.Mission{}, errors.New("repository is required")
	}
	m, err := repo.Get(ctx, tenantID, missionID)
	if err != nil {
		return state.Mission{}, err
	}
	if m.Version != expectedVersion {
		return state.Mission{}, state.ErrVersionConflict
	}
	if err := state.Transition(&m, expectedVersion, state.Paused, now); err != nil {
		return state.Mission{}, err
	}
	if err := repo.Save(ctx, m, expectedVersion); err != nil {
		return state.Mission{}, fmt.Errorf("persist pause: %w", err)
	}
	return m, nil
}