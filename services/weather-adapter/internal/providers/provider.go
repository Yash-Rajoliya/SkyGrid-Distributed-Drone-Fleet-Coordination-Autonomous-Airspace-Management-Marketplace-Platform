package providers

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

var ErrProviderUnavailable = errors.New("weather provider unavailable")

type RawObservation struct {
	ProviderID       string
	RegionID         string
	ObservedAt       time.Time
	WindSpeed        float64
	WindUnit         string // "mps" (default), "kmh", "knots"
	Precipitation    float64
	PrecipitationUnit string // "mmh" (default)
	Visibility       float64
	VisibilityUnit   string // "m" (default), "km"
	Temperature      float64
	TempUnit         string // "c" (default), "f"
}

type WeatherProvider interface {
	FetchObservation(ctx context.Context, regionID string, now time.Time) (RawObservation, error)
	FetchForecast(ctx context.Context, regionID string, horizon time.Duration, now time.Time) ([]RawObservation, error)
}

type StaticProvider struct {
	mu           sync.RWMutex
	observations map[string]RawObservation
	forecasts    map[string][]RawObservation
	failRegions  map[string]bool
}

func NewStaticProvider() *StaticProvider {
	return &StaticProvider{
		observations: make(map[string]RawObservation),
		forecasts:    make(map[string][]RawObservation),
		failRegions:  make(map[string]bool),
	}
}

func (p *StaticProvider) SetObservation(regionID string, obs RawObservation) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.observations[strings.TrimSpace(regionID)] = obs
}

func (p *StaticProvider) SetForecast(regionID string, items []RawObservation) {
	p.mu.Lock()
	defer p.mu.Unlock()
	cp := make([]RawObservation, len(items))
	copy(cp, items)
	p.forecasts[strings.TrimSpace(regionID)] = cp
}

func (p *StaticProvider) SetFailure(regionID string, failed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failRegions[strings.TrimSpace(regionID)] = failed
}

func (p *StaticProvider) FetchObservation(ctx context.Context, regionID string, _ time.Time) (RawObservation, error) {
	if ctx != nil && ctx.Err() != nil {
		return RawObservation{}, ctx.Err()
	}
	reg := strings.TrimSpace(regionID)
	if reg == "" {
		return RawObservation{}, errors.New("region_id is required")
	}

	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.failRegions[reg] {
		return RawObservation{}, ErrProviderUnavailable
	}
	obs, ok := p.observations[reg]
	if !ok {
		return RawObservation{}, ErrProviderUnavailable
	}
	return obs, nil
}

func (p *StaticProvider) FetchForecast(ctx context.Context, regionID string, horizon time.Duration, now time.Time) ([]RawObservation, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	reg := strings.TrimSpace(regionID)
	if reg == "" {
		return nil, errors.New("region_id is required")
	}
	if horizon <= 0 {
		return nil, errors.New("forecast horizon must be positive")
	}

	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.failRegions[reg] {
		return nil, ErrProviderUnavailable
	}

	cutoff := now.UTC().Add(horizon)
	items := p.forecasts[reg]
	out := make([]RawObservation, 0, len(items))
	for _, it := range items {
		if !it.ObservedAt.IsZero() && !it.ObservedAt.After(cutoff) {
			out = append(out, it)
		}
	}
	return out, nil
}