package drones

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidHealth = errors.New("invalid drone health")

const defaultHealthStaleAfter = 30 * time.Second

type HealthStatus string

const (
	HealthUnknown  HealthStatus = "UNKNOWN"
	HealthHealthy  HealthStatus = "HEALTHY"
	HealthDegraded HealthStatus = "DEGRADED"
	HealthCritical HealthStatus = "CRITICAL"
	HealthOffline  HealthStatus = "OFFLINE"
)

type Health struct {
	DroneID         string
	Status          HealthStatus
	Connectivity    float64
	GPSSignal       float64
	MotorHealth     float64
	SensorHealth    float64
	TemperatureC    float64
	LastTelemetryAt time.Time
	UpdatedAt       time.Time
}

func ValidateHealth(h Health) error {
	if strings.TrimSpace(h.DroneID) == "" {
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
		"connectivity":  h.Connectivity,
		"gps_signal":    h.GPSSignal,
		"motor_health":  h.MotorHealth,
		"sensor_health": h.SensorHealth,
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

	if !h.UpdatedAt.IsZero() && h.UpdatedAt.Before(h.LastTelemetryAt) {
		return fmt.Errorf(
			"%w: updated_at cannot precede last_telemetry_at",
			ErrInvalidHealth,
		)
	}

	return nil
}

func IsHealthStale(h Health, now time.Time, maxAge time.Duration) bool {
	if maxAge <= 0 {
		maxAge = defaultHealthStaleAfter
	}

	ref := h.LastTelemetryAt
	if ref.IsZero() {
		ref = h.UpdatedAt
	}
	if ref.IsZero() {
		return true
	}

	return now.Sub(ref) > maxAge
}

func EffectiveHealthStatus(h Health, now time.Time, maxAge time.Duration) HealthStatus {
	if h.Status == HealthOffline {
		return HealthOffline
	}
	if IsHealthStale(h, now, maxAge) {
		return HealthOffline
	}
	if h.Status == "" {
		return HealthUnknown
	}
	return h.Status
}