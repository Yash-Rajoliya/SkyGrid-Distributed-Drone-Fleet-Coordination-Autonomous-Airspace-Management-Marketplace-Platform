package forecasting

import (
	"errors"
	"math"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/normalization"
)

type ForecastSummary struct {
	RegionID            string
	WindowStart         time.Time
	WindowEnd           time.Time
	SampleCount         int
	PeakWindMPS         float64
	AvgWindMPS          float64
	PeakPrecipitationMMH float64
	MinVisibilityMeters float64
	FlightSafe          bool
}

type ForecastLimits struct {
	MaxWindMPS         float64
	MaxPrecipitationMMH float64
	MinVisibilityMeters float64
}

func DefaultForecastLimits() ForecastLimits {
	return ForecastLimits{
		MaxWindMPS:          15.0,
		MaxPrecipitationMMH: 5.0,
		MinVisibilityMeters: 1500.0,
	}
}

type Forecaster struct {
	limits ForecastLimits
}

func NewForecaster() *Forecaster {
	return &Forecaster{limits: DefaultForecastLimits()}
}

func NewForecasterWithLimits(limits ForecastLimits) *Forecaster {
	return &Forecaster{limits: limits}
}

func (f *Forecaster) Summarize(items []normalization.NormalizedWeather, limits ForecastLimits) (ForecastSummary, error) {
	if len(items) == 0 {
		return ForecastSummary{}, errors.New("at least one normalized weather point is required")
	}

	var windSum float64
	var summary ForecastSummary
	summary.RegionID = items[0].RegionID
	summary.WindowStart = items[0].ObservedAt
	summary.WindowEnd = items[0].ObservedAt
	summary.MinVisibilityMeters = math.MaxFloat64

	for _, it := range items {
		if it.ObservedAt.Before(summary.WindowStart) {
			summary.WindowStart = it.ObservedAt
		}
		if it.ObservedAt.After(summary.WindowEnd) {
			summary.WindowEnd = it.ObservedAt
		}
		summary.SampleCount++
		windSum += it.WindSpeedMPS
		if it.WindSpeedMPS > summary.PeakWindMPS {
			summary.PeakWindMPS = it.WindSpeedMPS
		}
		if it.PrecipitationMMH > summary.PeakPrecipitationMMH {
			summary.PeakPrecipitationMMH = it.PrecipitationMMH
		}
		if it.VisibilityMeters < summary.MinVisibilityMeters {
			summary.MinVisibilityMeters = it.VisibilityMeters
		}
	}

	summary.AvgWindMPS = windSum / float64(summary.SampleCount)
	summary.FlightSafe = summary.PeakWindMPS <= limits.MaxWindMPS &&
		summary.PeakPrecipitationMMH <= limits.MaxPrecipitationMMH &&
		summary.MinVisibilityMeters >= limits.MinVisibilityMeters

	return summary, nil
}