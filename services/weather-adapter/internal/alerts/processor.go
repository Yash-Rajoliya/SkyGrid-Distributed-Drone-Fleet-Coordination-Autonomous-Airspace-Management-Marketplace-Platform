package alerts

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/normalization"
)

type Thresholds struct {
	MaxWindMPS         float64
	MaxPrecipitationMMH float64
	MinVisibilityMeters float64
	MaxObservationAge   time.Duration
}

func DefaultThresholds() Thresholds {
	return Thresholds{
		MaxWindMPS:          15.0,
		MaxPrecipitationMMH: 5.0,
		MinVisibilityMeters: 1500.0,
		MaxObservationAge:   10 * time.Minute,
	}
}

type Alert struct {
	RegionID   string
	Code       string
	Severity   string
	Message    string
	ObservedAt time.Time
	TriggeredAt time.Time
}

type Processor struct {
	mu         sync.Mutex
	thresholds Thresholds
	cooldown   time.Duration
	lastSent   map[string]time.Time
}

func NewProcessor(thresholds Thresholds, cooldown time.Duration) *Processor {
	if cooldown < 0 {
		cooldown = 0
	}
	return &Processor{
		thresholds: thresholds,
		cooldown:   cooldown,
		lastSent:   make(map[string]time.Time),
	}
}

func (p *Processor) Evaluate(w normalization.NormalizedWeather, now time.Time) ([]Alert, error) {
	if strings.TrimSpace(w.RegionID) == "" {
		return nil, errors.New("region_id is required")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	var candidates []Alert
	if p.thresholds.MaxObservationAge > 0 && now.Sub(w.ObservedAt) > p.thresholds.MaxObservationAge {
		candidates = append(candidates, Alert{
			RegionID:    w.RegionID,
			Code:        "STALE_WEATHER",
			Severity:    "warning",
			Message:     "weather observation exceeded maximum allowed age",
			ObservedAt:  w.ObservedAt,
			TriggeredAt: now.UTC(),
		})
	}
	if w.WindSpeedMPS > p.thresholds.MaxWindMPS {
		candidates = append(candidates, Alert{
			RegionID:    w.RegionID,
			Code:        "HIGH_WIND",
			Severity:    "critical",
			Message:     "wind speed exceeded flight threshold",
			ObservedAt:  w.ObservedAt,
			TriggeredAt: now.UTC(),
		})
	}
	if w.PrecipitationMMH > p.thresholds.MaxPrecipitationMMH {
		candidates = append(candidates, Alert{
			RegionID:    w.RegionID,
			Code:        "HEAVY_PRECIPITATION",
			Severity:    "critical",
			Message:     "precipitation rate exceeded flight threshold",
			ObservedAt:  w.ObservedAt,
			TriggeredAt: now.UTC(),
		})
	}
	if w.VisibilityMeters < p.thresholds.MinVisibilityMeters {
		candidates = append(candidates, Alert{
			RegionID:    w.RegionID,
			Code:        "LOW_VISIBILITY",
			Severity:    "warning",
			Message:     "visibility dropped below minimum flight threshold",
			ObservedAt:  w.ObservedAt,
			TriggeredAt: now.UTC(),
		})
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	out := make([]Alert, 0, len(candidates))
	for _, c := range candidates {
		key := c.RegionID + ":" + c.Code
		if prev, ok := p.lastSent[key]; ok && p.cooldown > 0 && now.Sub(prev) < p.cooldown {
			continue
		}
		p.lastSent[key] = now.UTC()
		out = append(out, c)
	}
	return out, nil
}