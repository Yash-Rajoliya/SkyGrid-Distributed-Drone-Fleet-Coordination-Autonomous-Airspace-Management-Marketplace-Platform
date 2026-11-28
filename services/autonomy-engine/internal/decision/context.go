package decision

import (
	"errors"
	"math"
	"time"
)

type OperationMode string

const (
	ModeHumanControlled OperationMode = "HUMAN_CONTROLLED"
	ModeSemiAutonomous  OperationMode = "SEMI_AUTONOMOUS"
	ModeFullyAutonomous OperationMode = "FULLY_AUTONOMOUS"
)

type MissionContext struct {
	TenantID          string
	RegionID          string
	MissionID         string
	DroneID           string
	FleetID           string
	Mode              OperationMode
	MissionStatus     string
	CurrentLatitude   float64
	CurrentLongitude  float64
	AltitudeMeters    float64
	BatteryPercent    float64
	TelemetryObserved time.Time
	WeatherObserved   time.Time
	PositionUncertaintyMeters float64
	HumanTakeover     bool
	SafetyHold        bool
	GeofenceClear     bool
	AirspaceReserved  bool
	CommunicationHealthy bool
}

func (c MissionContext) Validate(now time.Time, maxTelemetryAge, maxWeatherAge time.Duration) error {
	if c.TenantID == "" || c.RegionID == "" || c.MissionID == "" ||
		c.DroneID == "" || c.FleetID == "" {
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

	if c.TelemetryObserved.IsZero() || c.TelemetryObserved.After(now) ||
		now.Sub(c.TelemetryObserved) > maxTelemetryAge {
		return errors.New("telemetry is stale")
	}
	if c.WeatherObserved.IsZero() || c.WeatherObserved.After(now) ||
		now.Sub(c.WeatherObserved) > maxWeatherAge {
		return errors.New("weather data is stale")
	}
	return nil
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}