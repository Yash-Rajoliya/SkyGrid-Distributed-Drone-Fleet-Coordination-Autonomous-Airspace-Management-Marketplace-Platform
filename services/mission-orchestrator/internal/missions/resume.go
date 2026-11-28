package missions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type ResumeValidator interface {
	ValidateResume(ctx context.Context, mission state.Mission) error
}

func Resume(
	ctx context.Context,
	repo Repository,
	validator ResumeValidator,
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
		return state.Mission{}, errors.New("repository and resume validator are required")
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
	if m.Status != state.Paused {
		return state.Mission{}, fmt.Errorf("cannot resume mission in %s state", m.Status)
	}
	if m.HumanTakeover {
		return state.Mission{}, errors.New("human takeover is active")
	}
	if m.SafetyHold {
		return state.Mission{}, errors.New("safety hold is active")
	}
	if err := validator.ValidateResume(ctx, m); err != nil {
		return state.Mission{}, fmt.Errorf("resume validation failed: %w", err)
	}
	if err := state.Transition(&m, expectedVersion, state.Active, now); err != nil {
		return state.Mission{}, err
	}
	if err := repo.Save(ctx, m, expectedVersion); err != nil {
		return state.Mission{}, fmt.Errorf("persist resume: %w", err)
	}
	return m, nil
}