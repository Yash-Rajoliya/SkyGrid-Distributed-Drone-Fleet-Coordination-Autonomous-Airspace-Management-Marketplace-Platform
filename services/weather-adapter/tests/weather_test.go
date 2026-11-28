package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/alerts"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/forecasting"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/normalization"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/providers"
)

func TestWeatherPipelineEndToEnd(t *testing.T) {
	now := time.Date(2026, 11, 28, 13, 0, 0, 0, time.UTC)

	prov := providers.NewStaticProvider()
	prov.SetObservation("region-west", providers.RawObservation{
		ProviderID:    "met-1",
		RegionID:      "region-west",
		ObservedAt:    now.Add(-30 * time.Second),
		WindSpeed:     36,
		WindUnit:      "kmh", // 10 m/s
		Precipitation: 1.5,
		Visibility:    4.0,
		VisibilityUnit: "km", // 4000 m
		Temperature:   68,
		TempUnit:      "f", // 20 C
	})
	prov.SetForecast("region-west", []providers.RawObservation{
		{
			ProviderID:    "met-1",
			RegionID:      "region-west",
			ObservedAt:    now.Add(10 * time.Minute),
			WindSpeed:     12,
			Precipitation: 0,
			Visibility:    5000,
			Temperature:   20,
		},
		{
			ProviderID:    "met-1",
			RegionID:      "region-west",
			ObservedAt:    now.Add(20 * time.Minute),
			WindSpeed:     22,
			Precipitation: 6,
			Visibility:    900,
			Temperature:   18,
		},
	})

	rawObs, err := prov.FetchObservation(context.Background(), "region-west", now)
	if err != nil {
		t.Fatalf("FetchObservation error: %v", err)
	}

	norm := normalization.NewNormalizer()
	normObs, err := norm.Normalize(rawObs)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if normObs.WindSpeedMPS < 9.99 || normObs.WindSpeedMPS > 10.01 {
		t.Fatalf("expected ~10 m/s wind, got %f", normObs.WindSpeedMPS)
	}

	rawForecast, err := prov.FetchForecast(context.Background(), "region-west", time.Hour, now)
	if err != nil {
		t.Fatalf("FetchForecast error: %v", err)
	}

	var normForecast []normalization.NormalizedWeather
	for _, rf := range rawForecast {
		nf, err := norm.Normalize(rf)
		if err != nil {
			t.Fatalf("Normalize forecast error: %v", err)
		}
		normForecast = append(normForecast, nf)
	}

	fc := forecasting.NewForecaster()
	summary, err := fc.Summarize(normForecast, forecasting.DefaultForecastLimits())
	if err != nil {
		t.Fatalf("Summarize error: %v", err)
	}
	if summary.FlightSafe {
		t.Fatalf("expected unsafe flight summary due to severe forecast window, got %+v", summary)
	}

	proc := alerts.NewProcessor(alerts.DefaultThresholds(), time.Minute)
	triggered, err := proc.Evaluate(normForecast[1], now)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if len(triggered) < 2 {
		t.Fatalf("expected multiple weather alerts for severe point, got %+v", triggered)
	}

	// Second evaluation inside cooldown window should suppress duplicate alerts
	suppressed, err := proc.Evaluate(normForecast[1], now.Add(15*time.Second))
	if err != nil {
		t.Fatalf("Evaluate cooldown error: %v", err)
	}
	if len(suppressed) != 0 {
		t.Fatalf("expected duplicate alerts to be suppressed during cooldown, got %+v", suppressed)
	}
}

func TestProviderFailureSurfaced(t *testing.T) {
	prov := providers.NewStaticProvider()
	prov.SetFailure("region-east", true)

	_, err := prov.FetchObservation(context.Background(), "region-east", time.Now().UTC())
	if !errors.Is(err, providers.ErrProviderUnavailable) {
		t.Fatalf("expected ErrProviderUnavailable, got %v", err)
	}
}