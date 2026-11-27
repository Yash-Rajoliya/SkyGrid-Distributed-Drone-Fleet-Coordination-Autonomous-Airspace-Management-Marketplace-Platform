package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/reconciliation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type reconcileRepo struct {
	candidates []reconciliation.Candidate
	repaired   int
}

func (r *reconcileRepo) ListCandidates(
	_ context.Context,
	_ string,
	_ int,
) ([]reconciliation.Candidate, error) {
	return r.candidates, nil
}

func (r *reconcileRepo) ApplyReconciliation(
	_ context.Context,
	_ reconciliation.Candidate,
	_ int64,
	_ uint64,
) error {
	r.repaired++
	return nil
}

type leaseValidator struct{ err error }

func (v leaseValidator) Validate(context.Context, string, uint64) error {
	return v.err
}

type observer struct {
	status  state.Status
	version int64
	err     error
}

func (o observer) Observe(context.Context, state.Mission) (state.Status, int64, error) {
	return o.status, o.version, o.err
}

func TestReconcilerRepairsStaleMission(t *testing.T) {
	repo := &reconcileRepo{
		candidates: []reconciliation.Candidate{{
			Mission: state.Mission{
				ID: "mission-1", TenantID: "tenant-1", RegionID: "region-1",
				Status: state.Starting, Version: 4,
			},
			SourceVersion: 4, LeaseToken: 9, NeedsReconcile: true,
		}},
	}
	r := reconciliation.New(repo, leaseValidator{}, observer{
		status: state.Active, version: 4,
	})

	result, err := r.Run(context.Background(), "region-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Repaired != 1 || repo.repaired != 1 {
		t.Fatalf("expected one repair, result=%+v repaired=%d", result, repo.repaired)
	}
}

func TestReconcilerRejectsInvalidLease(t *testing.T) {
	repo := &reconcileRepo{
		candidates: []reconciliation.Candidate{{
			Mission: state.Mission{ID: "mission-1"},
			SourceVersion: 1, LeaseToken: 1, NeedsReconcile: true,
		}},
	}
	r := reconciliation.New(repo, leaseValidator{err: errors.New("stale lease")}, observer{
		status: state.Active, version: 1,
	})

	result, err := r.Run(context.Background(), "region-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Repaired != 0 || result.Failed != 1 {
		t.Fatalf("expected failed repair, got %+v", result)
	}
}

func TestReconcilerRequiresBoundedLimit(t *testing.T) {
	r := reconciliation.New(&reconcileRepo{}, leaseValidator{}, observer{})
	_, err := r.Run(context.Background(), "region-1", 0)
	if err == nil {
		t.Fatal("expected invalid limit error")
	}
	_ = time.Now()
}