package validation

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

var ErrInvalidPayload = errors.New("malformed telemetry payload")

type TelemetryEvent struct {
	EventID        string
	IdempotencyKey string
	TenantID       string
	DroneID        string
	MissionID      string
	Latitude       float64
	Longitude      float64
	AltitudeMeters float64
	BatteryPercent float64
	Timestamp      time.Time
}

type Config struct {
	MaxClockSkew time.Duration
	MaxEventAge  time.Duration
}

func DefaultConfig() Config {
	return Config{
		MaxClockSkew: 30 * time.Second,
		MaxEventAge:  5 * time.Minute,
	}
}

func ValidateEvent(ev TelemetryEvent, now time.Time, cfg Config) error {
	if strings.TrimSpace(ev.TenantID) == "" {
		return fmt.Errorf("%w: tenant_id is required", ErrInvalidPayload)
	}
	if strings.TrimSpace(ev.DroneID) == "" {
		return fmt.Errorf("%w: drone_id is required", ErrInvalidPayload)
	}
	if strings.TrimSpace(ev.EventID) == "" && strings.TrimSpace(ev.IdempotencyKey) == "" {
		return fmt.Errorf("%w: event_id or idempotency_key is required", ErrInvalidPayload)
	}

	if !isFinite(ev.Latitude) || ev.Latitude < -90 || ev.Latitude > 90 {
		return fmt.Errorf("%w: latitude out of range", ErrInvalidPayload)
	}
	if !isFinite(ev.Longitude) || ev.Longitude < -180 || ev.Longitude > 180 {
		return fmt.Errorf("%w: longitude out of range", ErrInvalidPayload)
	}
	if !isFinite(ev.AltitudeMeters) || ev.AltitudeMeters < -500 || ev.AltitudeMeters > 50000 {
		return fmt.Errorf("%w: altitude_meters invalid", ErrInvalidPayload)
	}
	if !isFinite(ev.BatteryPercent) || ev.BatteryPercent < 0 || ev.BatteryPercent > 100 {
		return fmt.Errorf("%w: battery_percent out of range", ErrInvalidPayload)
	}

	if ev.Timestamp.IsZero() {
		return fmt.Errorf("%w: timestamp is required", ErrInvalidPayload)
	}
	if !now.IsZero() {
		skew := cfg.MaxClockSkew
		if skew <= 0 {
			skew = 30 * time.Second
		}
		maxAge := cfg.MaxEventAge
		if maxAge <= 0 {
			maxAge = 5 * time.Minute
		}
		if ev.Timestamp.After(now.Add(skew)) {
			return fmt.Errorf("%w: timestamp exceeds clock skew", ErrInvalidPayload)
		}
		if now.Sub(ev.Timestamp) > maxAge {
			return fmt.Errorf("%w: telemetry event is too old", ErrInvalidPayload)
		}
	}

	return nil
}

func EffectiveIdempotencyKey(ev TelemetryEvent) string {
	if k := strings.TrimSpace(ev.IdempotencyKey); k != "" {
		return k
	}
	return strings.TrimSpace(ev.TenantID) + ":" +
		strings.TrimSpace(ev.DroneID) + ":" +
		strings.TrimSpace(ev.EventID)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}