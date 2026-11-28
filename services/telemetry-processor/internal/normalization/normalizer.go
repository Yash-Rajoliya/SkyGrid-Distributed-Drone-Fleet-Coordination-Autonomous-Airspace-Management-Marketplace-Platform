package normalization

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

var ErrInvalidTelemetry = errors.New("invalid telemetry payload")

type RawTelemetry struct {
	EventID        string
	IdempotencyKey string
	TenantID       string
	RegionID       string
	FleetID        string
	MissionID      string
	DroneID        string
	Latitude       float64
	Longitude      float64
	Altitude       float64
	AltitudeUnit   string // "m" (default) or "ft"
	Speed          float64
	SpeedUnit      string // "mps" (default) or "knots"
	BatteryPercent float64
	Temperature    float64
	TempUnit       string // "c" (default) or "f"
	Timestamp      time.Time
}

type NormalizedTelemetry struct {
	EventID         string
	IdempotencyKey  string
	TenantID        string
	RegionID        string
	FleetID         string
	MissionID       string
	DroneID         string
	Latitude        float64
	Longitude       float64
	AltitudeMeters  float64
	SpeedMPS        float64
	BatteryPercent  float64
	TemperatureC    float64
	Timestamp       time.Time
	NormalizedAt    time.Time
	LowBatteryAlert bool
}

type Normalizer struct {
	now func() time.Time
}

func NewNormalizer() *Normalizer {
	return &Normalizer{now: time.Now}
}

func (n *Normalizer) Normalize(raw RawTelemetry) (NormalizedTelemetry, error) {
	tenantID := strings.TrimSpace(raw.TenantID)
	droneID := strings.TrimSpace(raw.DroneID)
	eventID := strings.TrimSpace(raw.EventID)
	idemKey := strings.TrimSpace(raw.IdempotencyKey)

	if tenantID == "" {
		return NormalizedTelemetry{}, fmt.Errorf("%w: tenant_id is required", ErrInvalidTelemetry)
	}
	if droneID == "" {
		return NormalizedTelemetry{}, fmt.Errorf("%w: drone_id is required", ErrInvalidTelemetry)
	}
	if eventID == "" && idemKey == "" {
		return NormalizedTelemetry{}, fmt.Errorf("%w: event_id or idempotency_key is required", ErrInvalidTelemetry)
	}
	if eventID == "" {
		eventID = idemKey
	}
	if idemKey == "" {
		idemKey = tenantID + ":" + droneID + ":" + eventID
	}

	if !isFinite(raw.Latitude) || raw.Latitude < -90 || raw.Latitude > 90 {
		return NormalizedTelemetry{}, fmt.Errorf("%w: latitude out of range", ErrInvalidTelemetry)
	}
	if !isFinite(raw.Longitude) || raw.Longitude < -180 || raw.Longitude > 180 {
		return NormalizedTelemetry{}, fmt.Errorf("%w: longitude out of range", ErrInvalidTelemetry)
	}
	if !isFinite(raw.Altitude) {
		return NormalizedTelemetry{}, fmt.Errorf("%w: altitude is non-finite", ErrInvalidTelemetry)
	}
	if !isFinite(raw.Speed) || raw.Speed < 0 {
		return NormalizedTelemetry{}, fmt.Errorf("%w: speed is invalid", ErrInvalidTelemetry)
	}
	if !isFinite(raw.BatteryPercent) || raw.BatteryPercent < 0 || raw.BatteryPercent > 100 {
		return NormalizedTelemetry{}, fmt.Errorf("%w: battery_percent out of range", ErrInvalidTelemetry)
	}
	if !isFinite(raw.Temperature) {
		return NormalizedTelemetry{}, fmt.Errorf("%w: temperature is non-finite", ErrInvalidTelemetry)
	}
	if raw.Timestamp.IsZero() {
		return NormalizedTelemetry{}, fmt.Errorf("%w: timestamp is required", ErrInvalidTelemetry)
	}

	altMeters := raw.Altitude
	switch strings.ToLower(strings.TrimSpace(raw.AltitudeUnit)) {
	case "", "m", "meters", "meter":
	case "ft", "feet", "foot":
		altMeters = raw.Altitude * 0.3048
	default:
		return NormalizedTelemetry{}, fmt.Errorf("%w: unsupported altitude unit %q", ErrInvalidTelemetry, raw.AltitudeUnit)
	}

	speedMPS := raw.Speed
	switch strings.ToLower(strings.TrimSpace(raw.SpeedUnit)) {
	case "", "mps", "m/s":
	case "knots", "kt", "kn":
		speedMPS = raw.Speed * 0.514444
	default:
		return NormalizedTelemetry{}, fmt.Errorf("%w: unsupported speed unit %q", ErrInvalidTelemetry, raw.SpeedUnit)
	}

	tempC := raw.Temperature
	switch strings.ToLower(strings.TrimSpace(raw.TempUnit)) {
	case "", "c", "celsius":
	case "f", "fahrenheit":
		tempC = (raw.Temperature - 32.0) * (5.0 / 9.0)
	default:
		return NormalizedTelemetry{}, fmt.Errorf("%w: unsupported temperature unit %q", ErrInvalidTelemetry, raw.TempUnit)
	}

	nowFn := n.now
	if nowFn == nil {
		nowFn = time.Now
	}

	return NormalizedTelemetry{
		EventID:         eventID,
		IdempotencyKey:  idemKey,
		TenantID:        tenantID,
		RegionID:        strings.TrimSpace(raw.RegionID),
		FleetID:         strings.TrimSpace(raw.FleetID),
		MissionID:       strings.TrimSpace(raw.MissionID),
		DroneID:         droneID,
		Latitude:        raw.Latitude,
		Longitude:       raw.Longitude,
		AltitudeMeters:  altMeters,
		SpeedMPS:        speedMPS,
		BatteryPercent:  raw.BatteryPercent,
		TemperatureC:    tempC,
		Timestamp:       raw.Timestamp.UTC(),
		NormalizedAt:    nowFn().UTC(),
		LowBatteryAlert: raw.BatteryPercent <= 20.0,
	}, nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}