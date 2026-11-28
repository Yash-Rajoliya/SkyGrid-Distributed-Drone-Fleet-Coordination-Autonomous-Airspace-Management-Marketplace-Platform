package decision

import (
	"errors"
	"math"
	"strings"
	"time"
)

type OperationMode string

const (
	ModeHumanControlled OperationMode = "HUMAN_CONTROLLED"
	ModeSemiAutonomous  OperationMode = "SEMI_AUTONOMOUS"
	ModeFullyAutonomous OperationMode = "FULLY_AUTONOMOUS"
)

type MissionContext struct {
	TenantID                  string
	RegionID                  string
	MissionID                 string
	DroneID                   string
	FleetID                   string
	Mode                      OperationMode
	MissionStatus             string
	CurrentLatitude           float64
	CurrentLongitude          float64
	AltitudeMeters            float64
	BatteryPercent            float64
	TelemetryObserved         time.Time
	WeatherObserved           time.Time
	PositionUncertaintyMeters float64
	HumanTakeover             bool
	SafetyHold                bool
	GeofenceClear             bool
	AirspaceReserved          bool
	CommunicationHealthy      bool
	EscalationCount           int
	MaxEscalations            int
}

func (c MissionContext) Validate(now time.Time, maxTelemetryAge, maxWeatherAge time.Duration) error {
	if strings.TrimSpace(c.TenantID) == "" ||
		strings.TrimSpace(c.RegionID) == "" ||
		strings.TrimSpace(c.MissionID) == "" ||
		strings.TrimSpace(c.DroneID) == "" ||
		strings.TrimSpace(c.FleetID) == "" {
		return errors.New("tenant, region, mission, drone and fleet are required")
	}

	switch c.Mode {
	case ModeHumanControlled, ModeSemiAutonomous, ModeFullyAutonomous:
	default:
		return errors.New("unsupported operation mode")
	}

	if !finite(c.CurrentLatitude) || c.CurrentLatitude < -90 || c.CurrentLatitude > 90 ||
		!finite(c.CurrentLongitude) || c.CurrentLongitude < -180 || c.CurrentLongitude > 180 {
		return errors.New("invalid drone position")
	}

	if !finite(c.AltitudeMeters) || c.AltitudeMeters < 0 {
		return errors.New("invalid altitude")
	}
	if !finite(c.BatteryPercent) || c.BatteryPercent < 0 || c.BatteryPercent > 100 {
		return errors.New("invalid battery percentage")
	}
	if !finite(c.PositionUncertaintyMeters) || c.PositionUncertaintyMeters < 0 {
		return errors.New("invalid position uncertainty")
	}
	if c.EscalationCount < 0 || c.MaxEscalations < 0 {
		return errors.New("invalid escalation counters")
	}

	if now.IsZero() {
		return errors.New("current time is required")
	}
	if c.TelemetryObserved.IsZero() || c.TelemetryObserved.After(now.Add(time.Second)) ||
		now.Sub(c.TelemetryObserved) > maxTelemetryAge {
		return errors.New("telemetry is stale")
	}
	if c.WeatherObserved.IsZero() || c.WeatherObserved.After(now.Add(time.Second)) ||
		now.Sub(c.WeatherObserved) > maxWeatherAge {
		return errors.New("weather data is stale")
	}
	return nil
}

func (c MissionContext) EscalationLimitReached() bool {
	limit := c.MaxEscalations
	if limit <= 0 {
		limit = 3
	}
	return c.EscalationCount >= limit
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}