package missions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type CancellationAuthorizer interface {
	AuthorizeCancellation(ctx context.Context, mission state.Mission, actorID, reason string) error
}

func Cancel(
	ctx context.Context,
	repo Repository,
	authorizer CancellationAuthorizer,
	tenantID, missionID, actorID, reason string,
	expectedVersion int64,
	now time.Time,
) (state.Mission, error) {
	if repo == nil || authorizer == nil {
		return state.Mission{}, errors.New("repository and cancellation authorizer are required")
	}
	if actorID == "" || reason == "" {
		return state.Mission{}, errors.New("actor_id and reason are required")
	}
	m, err := repo.Get(ctx, tenantID, missionID)
	if err != nil {
		return state.Mission{}, err
	}
	if m.Version != expectedVersion {
		return state.Mission{}, state.ErrVersionConflict
	}
	if err := authorizer.AuthorizeCancellation(ctx, m, actorID, reason); err != nil {
		return state.Mission{}, fmt.Errorf("cancellation denied: %w", err)
	}
	if err := state.Transition(&m, expectedVersion, state.Cancelled, now); err != nil {
		return state.Mission{}, err
	}
	if err := repo.Save(ctx, m, expectedVersion); err != nil {
		return state.Mission{}, fmt.Errorf("persist cancellation: %w", err)
	}
	return m, nil
}