package tests

import (
	"context"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/fleet/internal/fleets"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/fleet/internal/repository"
)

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