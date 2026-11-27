package drones

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidHealth = errors.New("invalid drone health")

type HealthStatus string

const (
	HealthUnknown  HealthStatus = "UNKNOWN"
	HealthHealthy  HealthStatus = "HEALTHY"
	HealthDegraded HealthStatus = "DEGRADED"
	HealthCritical HealthStatus = "CRITICAL"
	HealthOffline  HealthStatus = "OFFLINE"
)

type Health struct {
	DroneID          string
	Status           HealthStatus
	Connectivity     float64
	GPSSignal        float64
	MotorHealth      float64
	SensorHealth     float64
	TemperatureC     float64
	LastTelemetryAt  time.Time
	UpdatedAt        time.Time
}

func ValidateHealth(h Health) error {
	if h.DroneID == "" {
		return fmt.Errorf("%w: drone_id is required", ErrInvalidHealth)
	}

	switch h.Status {
	case HealthUnknown,
		HealthHealthy,
		HealthDegraded,
		HealthCritical,
		HealthOffline:
	default:
		return fmt.Errorf("%w: invalid status", ErrInvalidHealth)
	}

	for name, value := range map[string]float64{
		"connectivity": valueOrZero(h.Connectivity),
		"gps_signal":   valueOrZero(h.GPSSignal),
		"motor_health": valueOrZero(h.MotorHealth),
		"sensor_health": valueOrZero(h.SensorHealth),
	} {
		if value < 0 || value > 100 {
			return fmt.Errorf(
				"%w: %s must be between 0 and 100",
				ErrInvalidHealth,
				name,
			)
		}
	}

	if h.LastTelemetryAt.IsZero() {
		return fmt.Errorf("%w: last telemetry timestamp is required", ErrInvalidHealth)
	}

	return nil
}

func valueOrZero(value float64) float64 {
	return value
}