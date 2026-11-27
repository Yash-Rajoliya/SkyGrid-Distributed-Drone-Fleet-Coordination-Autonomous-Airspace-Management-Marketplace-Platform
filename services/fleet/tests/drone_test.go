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

func TestLifecycleRejectsInvalidTransition(t *testing.T) {
	repository := &lifecycleRepository{
		drone: drones.Drone{
			ID:       "drone-1",
			TenantID: "tenant-1",
			Status:   drones.StatusRetired,
		},
	}

	service := drones.NewLifecycleService(repository)

	err := service.Transition(
		context.Background(),
		"tenant-1",
		"drone-1",
		drones.StatusActive,
	)
	if !errors.Is(err, drones.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestStaleHealthBecomesOffline(t *testing.T) {
	now := time.Now().UTC()
	h := drones.Health{
		DroneID:         "drone-1",
		Status:          drones.HealthHealthy,
		Connectivity:    95,
		GPSSignal:       90,
		MotorHealth:     98,
		SensorHealth:    96,
		LastTelemetryAt: now.Add(-2 * time.Minute),
		UpdatedAt:       now.Add(-2 * time.Minute),
	}

	if err := drones.ValidateHealth(h); err != nil {
		t.Fatalf("ValidateHealth() error = %v", err)
	}

	if got := drones.EffectiveHealthStatus(h, now, 30*time.Second); got != drones.HealthOffline {
		t.Fatalf("expected %s for stale health, got %s", drones.HealthOffline, got)
	}
}

func TestValidateBatteryConsistency(t *testing.T) {
	now := time.Now().UTC()
	valid := drones.BatteryState{
		DroneID:            "drone-1",
		Percentage:         80,
		Voltage:            22.2,
		Current:            1.5,
		TemperatureC:       28,
		EstimatedRemaining: 20 * time.Minute,
		CycleCount:         12,
		UpdatedAt:          now,
	}
	if err := drones.ValidateBattery(valid); err != nil {
		t.Fatalf("expected valid battery state, got %v", err)
	}

	missingTime := valid
	missingTime.UpdatedAt = time.Time{}
	if !errors.Is(drones.ValidateBattery(missingTime), drones.ErrInvalidBattery) {
		t.Fatal("expected ErrInvalidBattery when UpdatedAt is zero")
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