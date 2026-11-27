package tests

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/missions"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

type missionRepo struct {
	mu       sync.Mutex
	items    map[string]state.Mission
	keys     map[string]string
}

func newMissionRepo() *missionRepo {
	return &missionRepo{
		items: make(map[string]state.Mission),
		keys:  make(map[string]string),
	}
}

func (r *missionRepo) Create(
	_ context.Context,
	m state.Mission,
	key string,
) (state.Mission, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if id, ok := r.keys[m.TenantID+":"+key]; ok {
		return r.items[id], true, nil
	}
	r.items[m.ID] = m
	r.keys[m.TenantID+":"+key] = m.ID
	return m, false, nil
}

func (r *missionRepo) Get(_ context.Context, tenantID, id string) (state.Mission, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	m, ok := r.items[id]
	if !ok || m.TenantID != tenantID {
		return state.Mission{}, errors.New("mission not found")
	}
	return m, nil
}

func (r *missionRepo) Save(_ context.Context, m state.Mission, expected int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, ok := r.items[m.ID]
	if !ok || current.TenantID != m.TenantID {
		return errors.New("mission not found")
	}
	if current.Version != expected {
		return state.ErrVersionConflict
	}
	r.items[m.ID] = m
	return nil
}

func TestCreateIsIdempotent(t *testing.T) {
	repo := newMissionRepo()
	service := missions.NewService(repo)
	req := missions.CreateRequest{
		TenantID: "tenant-1", RegionID: "region-1", FleetID: "fleet-1",
		CreatedBy: "operator-1", MissionType: "DELIVERY",
		Mode: "SEMI_AUTONOMOUS", Priority: 5, IdempotencyKey: "create-1",
	}

	first, duplicate, err := service.Create(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate {
		t.Fatal("first request should not be a duplicate")
	}

	second, duplicate, err := service.Create(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !duplicate {
		t.Fatal("second request should be a duplicate")
	}
	if first.ID != second.ID {
		t.Fatalf("idempotency returned different missions: %s != %s", first.ID, second.ID)
	}
}

func TestCreateRequiresTenantAndIdempotencyKey(t *testing.T) {
	service := missions.NewService(newMissionRepo())
	_, _, err := service.Create(context.Background(), missions.CreateRequest{
		RegionID: "region-1", FleetID: "fleet-1",
		CreatedBy: "operator-1", MissionType: "DELIVERY",
		Mode: "HUMAN_CONTROLLED",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestMissionRepositoryUsesOptimisticVersion(t *testing.T) {
	repo := newMissionRepo()
	service := missions.NewService(repo)

	m, _, err := service.Create(context.Background(), missions.CreateRequest{
		TenantID: "tenant-1", RegionID: "region-1", FleetID: "fleet-1",
		CreatedBy: "operator-1", MissionType: "INSPECTION",
		Mode: "HUMAN_CONTROLLED", IdempotencyKey: "mission-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Two concurrent writers using the same expected version must not both
	// be able to commit different states in a production CAS repository.
	m.Status = state.Cancelled
	if err := repo.Save(context.Background(), m, 0); !errors.Is(err, state.ErrVersionConflict) {
		t.Fatalf("expected version conflict, got %v", err)
	}

	_ = time.Now() // Keeps this test independent of wall-clock assumptions.
}