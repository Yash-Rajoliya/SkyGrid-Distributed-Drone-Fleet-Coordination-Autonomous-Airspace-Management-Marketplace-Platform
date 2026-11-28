package rules

import (
	"errors"
	"math"
	"time"
)

const weatherBoundaryEpsilon = 1e-9

type Weather struct {
	ObservedAt       time.Time
	WindSpeedMPS     float64
	PrecipitationMMH float64
	VisibilityMeters float64
}

type WeatherLimits struct {
	MaxWindSpeedMPS     float64
	MaxPrecipitationMMH float64
	MinVisibilityMeters float64
	MaxAge              time.Duration
}

func ValidateWeather(w Weather, l WeatherLimits, now time.Time) error {
	for _, v := range []float64{
		w.WindSpeedMPS, w.PrecipitationMMH, w.VisibilityMeters,
		l.MaxWindSpeedMPS, l.MaxPrecipitationMMH, l.MinVisibilityMeters,
	} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("weather measurements and limits must be finite")
		}
	}
	if w.ObservedAt.IsZero() || now.IsZero() || w.ObservedAt.After(now.Add(time.Second)) {
		return errors.New("weather observation timestamp is invalid")
	}
	if l.MaxAge <= 0 || now.Sub(w.ObservedAt) > l.MaxAge {
		return errors.New("weather data is stale")
	}
	if w.WindSpeedMPS < 0 || w.PrecipitationMMH < 0 || w.VisibilityMeters < 0 {
		return errors.New("weather measurements cannot be negative")
	}
	if l.MaxWindSpeedMPS < 0 || l.MaxPrecipitationMMH < 0 || l.MinVisibilityMeters < 0 {
		return errors.New("weather limits cannot be negative")
	}
	if w.WindSpeedMPS > l.MaxWindSpeedMPS+weatherBoundaryEpsilon {
		return errors.New("wind exceeds limit")
	}
	if w.PrecipitationMMH > l.MaxPrecipitationMMH+weatherBoundaryEpsilon {
		return errors.New("precipitation exceeds limit")
	}
	if w.VisibilityMeters+weatherBoundaryEpsilon < l.MinVisibilityMeters {
		return errors.New("visibility below limit")
	}
	return nil
}