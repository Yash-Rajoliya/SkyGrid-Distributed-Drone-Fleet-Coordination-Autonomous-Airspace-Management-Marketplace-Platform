package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/fleet/internal/fleets"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/fleet/internal/repository"
)

type memoryMembershipRepo struct {
	members map[string]bool
}

func newMemoryMembershipRepo() *memoryMembershipRepo {
	return &memoryMembershipRepo{members: make(map[string]bool)}
}

func (m *memoryMembershipRepo) key(tenantID, fleetID, droneID string) string {
	return tenantID + ":" + fleetID + ":" + droneID
}

func (m *memoryMembershipRepo) IsMember(_ context.Context, tenantID, fleetID, droneID string) (bool, error) {
	return m.members[m.key(tenantID, fleetID, droneID)], nil
}

func (m *memoryMembershipRepo) AddMember(_ context.Context, tenantID, fleetID, droneID string) error {
	m.members[m.key(tenantID, fleetID, droneID)] = true
	return nil
}

func (m *memoryMembershipRepo) RemoveMember(_ context.Context, tenantID, fleetID, droneID string) error {
	delete(m.members, m.key(tenantID, fleetID, droneID))
	return nil
}

func TestNewFleet(t *testing.T) {
	fleet, err := fleets.NewFleet(
		fleets.CreateRequest{
			TenantID:      "tenant-1",
			RegionID:      "region-1",
			Name:          "Autonomous Fleet",
			OperationMode: fleets.ModeFull,
		},
		time.Now(),
	)

	if err != nil {
		t.Fatalf("NewFleet() error = %v", err)
	}

	if fleet.ID == "" {
		t.Fatal("expected fleet ID")
	}

	if fleet.Status != fleets.StatusActive {
		t.Fatalf("status = %s, want %s",
			fleet.Status,
			fleets.StatusActive,
		)
	}

	if fleet.OperationMode != fleets.ModeFull {
		t.Fatalf(
			"operation mode = %s, want %s",
			fleet.OperationMode,
			fleets.ModeFull,
		)
	}
}

func TestMembershipRejectsDuplicateAdd(t *testing.T) {
	repo := newMemoryMembershipRepo()
	svc := fleets.NewMembershipService(repo)
	ctx := context.Background()

	if err := svc.Add(ctx, "tenant-1", "fleet-1", "drone-1"); err != nil {
		t.Fatalf("first Add() error = %v", err)
	}

	err := svc.Add(ctx, "tenant-1", "fleet-1", "drone-1")
	if !errors.Is(err, fleets.ErrDroneAlreadyMember) {
		t.Fatalf("expected ErrDroneAlreadyMember on duplicate add, got %v", err)
	}
}

func TestFleetRepositoryTenantIsolation(t *testing.T) {
	repo := repository.NewInMemoryRepository()

	fleet := repository.Fleet{
		ID:            "fleet-1",
		TenantID:      "tenant-a",
		RegionID:      "region-1",
		Name:          "Fleet A",
		Status:        "ACTIVE",
		OperationMode: "FULLY_AUTONOMOUS",
	}

	if err := repo.Create(context.Background(), fleet); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	_, err := repo.Get(
		context.Background(),
		"tenant-b",
		"fleet-1",
	)

	if err != repository.ErrFleetNotFound {
		t.Fatalf(
			"Get() error = %v, want ErrFleetNotFound",
			err,
		)
	}
}

func TestCanAcceptMission(t *testing.T) {
	policy := fleets.Policy{
		FleetID:                   "fleet-1",
		MaxConcurrentMissions:     10,
		AllowAutonomousAssignment: true,
		MinimumBatteryPercent:     30,
		MinimumHealthScore:        80,
	}

	if !fleets.CanAcceptMission(
		policy,
		2,
		true,
		false,
	) {
		t.Fatal("expected autonomous mission to be accepted")
	}

	if fleets.CanAcceptMission(
		policy,
		10,
		true,
		false,
	) {
		t.Fatal("expected fleet at capacity to reject mission")
	}
}