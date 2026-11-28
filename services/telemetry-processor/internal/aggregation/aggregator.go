package aggregation

import (
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/enrichment"
)

type WindowSummary struct {
	TenantID         string
	DroneID          string
	WindowStart      time.Time
	WindowEnd        time.Time
	SampleCount      int
	MinAltitudeM     float64
	MaxAltitudeM     float64
	AvgAltitudeM     float64
	MinBatteryPct    float64
	MaxBatteryPct    float64
	AvgBatteryPct    float64
	MaxSpeedMPS      float64
	LowBatteryEvents int
	GeofenceAlerts   int
}

type bucket struct {
	summary    WindowSummary
	altSum     float64
	batterySum float64
}

type Aggregator struct {
	mu         sync.Mutex
	windowSize time.Duration
	buckets    map[string]*bucket
}

func NewAggregator(windowSize time.Duration) *Aggregator {
	if windowSize <= 0 {
		windowSize = 30 * time.Second
	}
	return &Aggregator{
		windowSize: windowSize,
		buckets:    make(map[string]*bucket),
	}
}

func (a *Aggregator) Record(sample enrichment.EnrichedTelemetry) (WindowSummary, error) {
	tenantID := strings.TrimSpace(sample.TenantID)
	droneID := strings.TrimSpace(sample.DroneID)
	if tenantID == "" || droneID == "" {
		return WindowSummary{}, errors.New("tenant_id and drone_id are required")
	}
	if sample.Timestamp.IsZero() {
		return WindowSummary{}, errors.New("sample timestamp is required")
	}

	ts := sample.Timestamp.UTC()
	winStart := ts.Truncate(a.windowSize)
	winEnd := winStart.Add(a.windowSize)
	key := tenantID + ":" + droneID + ":" + winStart.Format(time.RFC3339Nano)

	a.mu.Lock()
	defer a.mu.Unlock()

	b, exists := a.buckets[key]
	if !exists {
		b = &bucket{
			summary: WindowSummary{
				TenantID:      tenantID,
				DroneID:       droneID,
				WindowStart:   winStart,
				WindowEnd:     winEnd,
				MinAltitudeM:  sample.AltitudeMeters,
				MaxAltitudeM:  sample.AltitudeMeters,
				MinBatteryPct: sample.BatteryPercent,
				MaxBatteryPct: sample.BatteryPercent,
				MaxSpeedMPS:   sample.SpeedMPS,
			},
		}
		a.buckets[key] = b
	}

	b.summary.SampleCount++
	b.summary.MinAltitudeM = math.Min(b.summary.MinAltitudeM, sample.AltitudeMeters)
	b.summary.MaxAltitudeM = math.Max(b.summary.MaxAltitudeM, sample.AltitudeMeters)
	b.altSum += sample.AltitudeMeters
	b.summary.AvgAltitudeM = b.altSum / float64(b.summary.SampleCount)

	b.summary.MinBatteryPct = math.Min(b.summary.MinBatteryPct, sample.BatteryPercent)
	b.summary.MaxBatteryPct = math.Max(b.summary.MaxBatteryPct, sample.BatteryPercent)
	b.batterySum += sample.BatteryPercent
	b.summary.AvgBatteryPct = b.batterySum / float64(b.summary.SampleCount)

	b.summary.MaxSpeedMPS = math.Max(b.summary.MaxSpeedMPS, sample.SpeedMPS)

	if sample.LowBatteryAlert {
		b.summary.LowBatteryEvents++
	}
	if sample.GeofenceBreachRisk {
		b.summary.GeofenceAlerts++
	}

	return b.summary, nil
}

func (a *Aggregator) FlushBefore(cutoff time.Time) []WindowSummary {
	a.mu.Lock()
	defer a.mu.Unlock()

	var flushed []WindowSummary
	for k, b := range a.buckets {
		if !b.summary.WindowEnd.After(cutoff.UTC()) {
			flushed = append(flushed, b.summary)
			delete(a.buckets, k)
		}
	}
	return flushed
}