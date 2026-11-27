package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/fleet/internal/drones"
)

type droneRegistry struct {
	exists bool
	drone  drones.Drone
}

func (r *droneRegistry) ExistsByRegistrationNumber(
	context.Context,
	string,
	string,
) (bool, error) {
	return r.exists, nil
}

func (r *droneRegistry) Create(
	_ context.Context,
	drone drones.Drone,
) error {
	r.drone = drone
	return nil
}

func TestRegisterDrone(t *testing.T) {
	registry := &droneRegistry{}

	service := drones.NewService(registry)

	drone, err := service.Register(
		context.Background(),
		drones.RegistrationRequest{
			TenantID:           "tenant-1",
			FleetID:            "fleet-1",
			RegionID:           "region-1",
			RegistrationNumber: "DRONE-001",
			Manufacturer:       "Example",
			Model:              "X1",
		},
	)

	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if drone.ID == "" {
		t.Fatal("expected generated drone ID")
	}

	if drone.Status != drones.StatusPending {
		t.Fatalf("status = %s, want %s",
			drone.Status,
			drones.StatusPending,
		)
	}
}

func TestRegisterDroneRejectsDuplicate(t *testing.T) {
	registry := &droneRegistry{exists: true}

	service := drones.NewService(registry)

	_, err := service.Register(
		context.Background(),
		drones.RegistrationRequest{
			TenantID:           "tenant-1",
			FleetID:            "fleet-1",
			RegionID:           "region-1",
			RegistrationNumber: "DRONE-001",
			Manufacturer:       "Example",
			Model:              "X1",
		},
	)

	if !errors.Is(err, drones.ErrDroneAlreadyExists) {
		t.Fatalf("error = %v, want ErrDroneAlreadyExists", err)
	}
}

func TestLifecycleTransition(t *testing.T) {
	repository := &lifecycleRepository{
		drone: drones.Drone{
			ID:       "drone-1",
			TenantID: "tenant-1",
			Status:   drones.StatusPending,
		},
	}

	service := drones.NewLifecycleService(repository)

	err := service.Transition(
		context.Background(),
		"tenant-1",
		"drone-1",
		drones.StatusActive,
	)
	if err != nil {
		t.Fatalf("Transition() error = %v", err)
	}

	if repository.updatedTo != drones.StatusActive {
		t.Fatalf("updated status = %s", repository.updatedTo)
	}
}

type lifecycleRepository struct {
	drone     drones.Drone
	updatedTo drones.Status
}

func (r *lifecycleRepository) Get(
	context.Context,
	string,
	string,
) (drones.Drone, error) {
	return r.drone, nil
}

func (r *lifecycleRepository) UpdateStatus(
	_ context.Context,
	_ string,
	_ string,
	_ drones.Status,
	next drones.Status,
	_ time.Time,
) error {
	r.updatedTo = next
	return nil
}