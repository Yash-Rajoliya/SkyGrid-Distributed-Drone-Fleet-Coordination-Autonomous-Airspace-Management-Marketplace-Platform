package validation

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const routeBoundaryEpsilon = 1e-9

type Waypoint struct {
	X, Y, AltitudeM float64
	ETA             time.Time
}

type Route struct {
	RegionID  string
	Waypoints []Waypoint
}

type RouteLimits struct {
	MinX, MinY, MaxX, MaxY float64
	MinAltitudeM           float64
	MaxAltitudeM           float64
	MaxHorizontalSpeedMPS  float64
	MaxVerticalSpeedMPS    float64
}

func (l RouteLimits) Validate() error {
	values := []float64{
		l.MinX, l.MinY, l.MaxX, l.MaxY, l.MinAltitudeM, l.MaxAltitudeM,
		l.MaxHorizontalSpeedMPS, l.MaxVerticalSpeedMPS,
	}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return errors.New("route limits must be finite")
		}
	}
	if l.MaxX <= l.MinX || l.MaxY <= l.MinY ||
		l.MaxAltitudeM <= l.MinAltitudeM ||
		l.MaxHorizontalSpeedMPS <= 0 || l.MaxVerticalSpeedMPS <= 0 {
		return errors.New("invalid route limits")
	}
	return nil
}

func ValidateRoute(route Route, limits RouteLimits) error {
	if err := limits.Validate(); err != nil {
		return fmt.Errorf("invalid limits: %w", err)
	}
	if strings.TrimSpace(route.RegionID) == "" {
		return errors.New("region ID is required")
	}
	if len(route.Waypoints) < 2 {
		return errors.New("route requires at least two waypoints")
	}

	for i, p := range route.Waypoints {
		for _, v := range []float64{p.X, p.Y, p.AltitudeM} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("waypoint %d contains non-finite coordinates", i)
			}
		}
		if p.ETA.IsZero() {
			return fmt.Errorf("waypoint %d is missing ETA", i)
		}
		if p.X < limits.MinX-routeBoundaryEpsilon || p.X > limits.MaxX+routeBoundaryEpsilon ||
			p.Y < limits.MinY-routeBoundaryEpsilon || p.Y > limits.MaxY+routeBoundaryEpsilon {
			return fmt.Errorf("waypoint %d is outside horizontal geofence", i)
		}
		if p.AltitudeM < limits.MinAltitudeM-routeBoundaryEpsilon ||
			p.AltitudeM > limits.MaxAltitudeM+routeBoundaryEpsilon {
			return fmt.Errorf("waypoint %d is outside altitude limits", i)
		}
		if i == 0 {
			continue
		}

		prev := route.Waypoints[i-1]
		dt := p.ETA.Sub(prev.ETA).Seconds()
		if dt <= 0 {
			return fmt.Errorf("segment %d has non-increasing ETA", i-1)
		}
		horizontal := math.Hypot(p.X-prev.X, p.Y-prev.Y)
		vertical := math.Abs(p.AltitudeM - prev.AltitudeM)
		if horizontal/dt > limits.MaxHorizontalSpeedMPS+routeBoundaryEpsilon {
			return fmt.Errorf("segment %d exceeds horizontal speed limit", i-1)
		}
		if vertical/dt > limits.MaxVerticalSpeedMPS+routeBoundaryEpsilon {
			return fmt.Errorf("segment %d exceeds vertical speed limit", i-1)
		}
	}
	return nil
}