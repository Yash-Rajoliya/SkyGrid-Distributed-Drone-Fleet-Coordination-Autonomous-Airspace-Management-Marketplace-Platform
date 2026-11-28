package normalization

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/providers"
)

var ErrInvalidWeather = errors.New("invalid weather data")

type NormalizedWeather struct {
	ProviderID          string
	RegionID            string
	ObservedAt          time.Time
	WindSpeedMPS        float64
	PrecipitationMMH    float64
	VisibilityMeters    float64
	TemperatureC        float64
	NormalizedAt        time.Time
}

type Normalizer struct {
	now func() time.Time
}

func NewNormalizer() *Normalizer {
	return &Normalizer{now: time.Now}
}

func (n *Normalizer) Normalize(raw providers.RawObservation) (NormalizedWeather, error) {
	regionID := strings.TrimSpace(raw.RegionID)
	if regionID == "" {
		return NormalizedWeather{}, fmt.Errorf("%w: region_id is required", ErrInvalidWeather)
	}
	if raw.ObservedAt.IsZero() {
		return NormalizedWeather{}, fmt.Errorf("%w: observed_at is required", ErrInvalidWeather)
	}
	for _, v := range []float64{raw.WindSpeed, raw.Precipitation, raw.Visibility, raw.Temperature} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return NormalizedWeather{}, fmt.Errorf("%w: non-finite measurement", ErrInvalidWeather)
		}
	}
	if raw.WindSpeed < 0 || raw.Precipitation < 0 || raw.Visibility < 0 {
		return NormalizedWeather{}, fmt.Errorf("%w: wind, precipitation, and visibility must be non-negative", ErrInvalidWeather)
	}

	windMPS := raw.WindSpeed
	switch strings.ToLower(strings.TrimSpace(raw.WindUnit)) {
	case "", "mps", "m/s":
	case "kmh", "km/h", "kph":
		windMPS = raw.WindSpeed / 3.6
	case "knots", "kt", "kn":
		windMPS = raw.WindSpeed * 0.514444
	default:
		return NormalizedWeather{}, fmt.Errorf("%w: unsupported wind unit %q", ErrInvalidWeather, raw.WindUnit)
	}

	precipMMH := raw.Precipitation
	switch strings.ToLower(strings.TrimSpace(raw.PrecipitationUnit)) {
	case "", "mmh", "mm/h", "mm":
	default:
		return NormalizedWeather{}, fmt.Errorf("%w: unsupported precipitation unit %q", ErrInvalidWeather, raw.PrecipitationUnit)
	}

	visMeters := raw.Visibility
	switch strings.ToLower(strings.TrimSpace(raw.VisibilityUnit)) {
	case "", "m", "meters":
	case "km", "kilometers":
		visMeters = raw.Visibility * 1000.0
	default:
		return NormalizedWeather{}, fmt.Errorf("%w: unsupported visibility unit %q", ErrInvalidWeather, raw.VisibilityUnit)
	}

	tempC := raw.Temperature
	switch strings.ToLower(strings.TrimSpace(raw.TempUnit)) {
	case "", "c", "celsius":
	case "f", "fahrenheit":
		tempC = (raw.Temperature - 32.0) * (5.0 / 9.0)
	default:
		return NormalizedWeather{}, fmt.Errorf("%w: unsupported temperature unit %q", ErrInvalidWeather, raw.TempUnit)
	}

	nowFn := n.now
	if nowFn == nil {
		nowFn = time.Now
	}

	providerID := strings.TrimSpace(raw.ProviderID)
	if providerID == "" {
		providerID = "default-provider"
	}

	return NormalizedWeather{
		ProviderID:       providerID,
		RegionID:         regionID,
		ObservedAt:       raw.ObservedAt.UTC(),
		WindSpeedMPS:     windMPS,
		PrecipitationMMH: precipMMH,
		VisibilityMeters: visMeters,
		TemperatureC:     tempC,
		NormalizedAt:     nowFn().UTC(),
	}, nil
}