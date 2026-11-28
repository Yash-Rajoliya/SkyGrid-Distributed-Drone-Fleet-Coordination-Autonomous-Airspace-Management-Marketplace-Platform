package reconciliation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type Candidate struct {
	Mission        state.Mission
	ObservedAt     time.Time
	SourceVersion  int64
	LeaseToken     uint64
	NeedsReconcile bool
	Reason         string
}

type Repository interface {
	ListCandidates(ctx context.Context, regionID string, limit int) ([]Candidate, error)
	ApplyReconciliation(
		ctx context.Context,
		candidate Candidate,
		expectedVersion int64,
		leaseToken uint64,
	) error
}

type LeaseValidator interface {
	Validate(ctx context.Context, regionID string, leaseToken uint64) error
}

type Observer interface {
	Observe(ctx context.Context, mission state.Mission) (state.Status, int64, error)
}

type Result struct {
	Scanned  int
	Repaired int
	Skipped  int
	Failed   int
}

type Reconciler struct {
	repo     Repository
	leases   LeaseValidator
	observer Observer
	now      func() time.Time
}

func New(repo Repository, leases LeaseValidator, observer Observer) *Reconciler {
	return &Reconciler{
		repo: repo, leases: leases, observer: observer, now: time.Now,
	}
}

func (r *Reconciler) Run(ctx context.Context, regionID string, limit int) (Result, error) {
	if ctx == nil {
		return Result{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if r == nil || r.repo == nil || r.leases == nil || r.observer == nil {
		return Result{}, errors.New("repository, lease validator and observer are required")
	}
	if strings.TrimSpace(regionID) == "" || limit < 1 || limit > 1000 {
		return Result{}, errors.New("valid region and limit (1..1000) are required")
	}

	candidates, err := r.repo.ListCandidates(ctx, regionID, limit)
	if err != nil {
		return Result{}, fmt.Errorf("list reconciliation candidates: %w", err)
	}

	nowFn := r.now
	if nowFn == nil {
		nowFn = time.Now
	}

	result := Result{Scanned: len(candidates)}
	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if !candidate.NeedsReconcile {
			result.Skipped++
			continue
		}
		if candidate.LeaseToken == 0 || candidate.SourceVersion <= 0 {
			result.Failed++
			continue
		}
		if err := r.leases.Validate(ctx, regionID, candidate.LeaseToken); err != nil {
			result.Failed++
			continue
		}

		observedStatus, observedVersion, err := r.observer.Observe(ctx, candidate.Mission)
		if err != nil {
			result.Failed++
			continue
		}

		// Never blindly overwrite newer durable state. The repository must
		// apply this repair with compare-and-swap and the fencing token.
		if observedVersion < candidate.SourceVersion {
			result.Skipped++
			continue
		}

		candidate.Mission.Status = observedStatus
		candidate.Mission.Version = candidate.SourceVersion + 1
		candidate.Mission.UpdatedAt = nowFn().UTC()
		if err := r.repo.ApplyReconciliation(
			ctx,
			candidate,
			candidate.SourceVersion,
			candidate.LeaseToken,
		); err != nil {
			result.Failed++
			continue
		}
		result.Repaired++
	}

	return result, nil
}