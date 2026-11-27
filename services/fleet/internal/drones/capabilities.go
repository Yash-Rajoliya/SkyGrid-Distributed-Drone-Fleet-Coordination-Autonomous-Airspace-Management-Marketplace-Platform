package drones

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidCapabilities = errors.New("invalid drone capabilities")

type AutonomyLevel string

const (
	AutonomyManual      AutonomyLevel = "MANUAL"
	AutonomySemi        AutonomyLevel = "SEMI_AUTONOMOUS"
	AutonomyFull        AutonomyLevel = "FULLY_AUTONOMOUS"
)

type Capabilities struct {
	DroneID             string
	MaxPayloadKg        float64
	MaxFlightSeconds    int
	MaxAltitudeMeters   float64
	MaxSpeedMetersSec   float64
	SupportsGPS         bool
	SupportsRTK         bool
	SupportsObstacleNav bool
	SupportsReturnHome  bool
	MaxAutonomyLevel    AutonomyLevel
}

func ValidateCapabilities(c Capabilities) error {
	if strings.TrimSpace(c.DroneID) == "" {
		return fmt.Errorf("%w: drone_id is required", ErrInvalidCapabilities)
	}

	if c.MaxPayloadKg <= 0 {
		return fmt.Errorf("%w: max_payload_kg must be positive", ErrInvalidCapabilities)
	}

	if c.MaxFlightSeconds <= 0 {
		return fmt.Errorf("%w: max_flight_seconds must be positive", ErrInvalidCapabilities)
	}

	if c.MaxAltitudeMeters <= 0 {
		return fmt.Errorf("%w: max_altitude_meters must be positive", ErrInvalidCapabilities)
	}

	if c.MaxSpeedMetersSec <= 0 {
		return fmt.Errorf("%w: max_speed_meters_sec must be positive", ErrInvalidCapabilities)
	}

	switch c.MaxAutonomyLevel {
	case AutonomyManual, AutonomySemi, AutonomyFull:
	default:
		return fmt.Errorf(
			"%w: unsupported autonomy level %q",
			ErrInvalidCapabilities,
			c.MaxAutonomyLevel,
		)
	}

	if c.MaxAutonomyLevel != AutonomyManual &&
		!c.SupportsReturnHome {
		return fmt.Errorf(
			"%w: autonomous drones must support return-to-home",
			ErrInvalidCapabilities,
		)
	}

	if c.MaxAutonomyLevel == AutonomyFull &&
		(!c.SupportsGPS || !c.SupportsObstacleNav) {
		return fmt.Errorf(
			"%w: full autonomy requires GPS and obstacle navigation",
			ErrInvalidCapabilities,
		)
	}

	return nil
}