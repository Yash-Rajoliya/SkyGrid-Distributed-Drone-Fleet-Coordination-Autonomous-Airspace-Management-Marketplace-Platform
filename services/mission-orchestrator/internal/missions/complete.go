package missions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type CompletionVerifier interface {
	VerifyCompletion(ctx context.Context, mission state.Mission) error
}

func Complete(
	ctx context.Context,
	repo Repository,
	verifier CompletionVerifier,
	tenantID, missionID string,
	expectedVersion int64,
	now time.Time,
) (state.Mission, error) {
	if repo == nil || verifier == nil {
		return state.Mission{}, errors.New("repository and completion verifier are required")
	}
	m, err := repo.Get(ctx, tenantID, missionID)
	if err != nil {
		return state.Mission{}, err
	}
	if m.Version != expectedVersion {
		return state.Mission{}, state.ErrVersionConflict
	}
	if err := verifier.VerifyCompletion(ctx, m); err != nil {
		return state.Mission{}, fmt.Errorf("completion not verified: %w", err)
	}
	if err := state.Transition(&m, expectedVersion, state.Completed, now); err != nil {
		return state.Mission{}, err
	}
	if err := repo.Save(ctx, m, expectedVersion); err != nil {
		return state.Mission{}, fmt.Errorf("persist completion: %w", err)
	}
	return m, nil
}