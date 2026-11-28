package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/aggregation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/enrichment"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/normalization"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/state"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/storage"
)

type stubMetaProvider struct {
	meta enrichment.DroneMetadata
	ok   bool
}

func (s stubMetaProvider) LookupDrone(_ context.Context, _, _ string) (enrichment.DroneMetadata, bool, error) {
	return s.meta, s.ok, nil
}

func TestNormalizeEnrichStateAggregateAndStore(t *testing.T) {
	baseTime := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

	norm := normalization.NewNormalizer()
	enr := enrichment.NewEnricher(stubMetaProvider{
		ok: true,
		meta: enrichment.DroneMetadata{
			FleetID:          "fleet-alpha",
			RegionID:         "ap-south-1",
			ActiveMissionID:  "mission-9",
			Model:            "QuadX-Pro",
			AutonomyEnabled:  true,
			HealthScore:      94,
			MaxSafeAltitudeM: 120,
		},
	})
	stStore := state.NewStore()
	agg := aggregation.NewAggregator(30 * time.Second)
	memStore := storage.NewMemoryStore()

	n1, err := norm.Normalize(normalization.RawTelemetry{
		EventID:        "ev-1",
		TenantID:       "tenant-1",
		DroneID:        "drone-1",
		Latitude:       18.5204,
		Longitude:      73.8567,
		Altitude:       100,
		AltitudeUnit:   "ft",
		Speed:          10,
		SpeedUnit:      "knots",
		BatteryPercent: 75,
		Temperature:    77,
		TempUnit:       "f",
		Timestamp:      baseTime.Add(5 * time.Second),
	})
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if n1.AltitudeMeters <= 30.4 || n1.AltitudeMeters >= 30.5 {
		t.Fatalf("expected ~30.48m altitude, got %f", n1.AltitudeMeters)
	}
	if n1.TemperatureC <= 24.9 || n1.TemperatureC >= 25.1 {
		t.Fatalf("expected ~25C temperature, got %f", n1.TemperatureC)
	}

	e1, err := enr.Enrich(context.Background(), n1)
	if err != nil {
		t.Fatalf("Enrich error: %v", err)
	}
	if e1.FleetID != "fleet-alpha" || e1.DroneModel != "QuadX-Pro" {
		t.Fatalf("unexpected enriched metadata: %+v", e1)
	}

	currentState, err := stStore.Upsert(e1)
	if err != nil {
		t.Fatalf("Upsert error: %v", err)
	}
	if currentState.LastEventID != "ev-1" {
		t.Fatalf("expected LastEventID ev-1, got %s", currentState.LastEventID)
	}

	// Out-of-order older sample should be rejected by state store
	nOlder, err := norm.Normalize(normalization.RawTelemetry{
		EventID:        "ev-older",
		TenantID:       "tenant-1",
		DroneID:        "drone-1",
		Latitude:       18.5204,
		Longitude:      73.8567,
		Altitude:       50,
		BatteryPercent: 80,
		Timestamp:      baseTime.Add(1 * time.Second),
	})
	if err != nil {
		t.Fatalf("Normalize older error: %v", err)
	}
	if _, err := stStore.Upsert(enrichment.EnrichedTelemetry{NormalizedTelemetry: nOlder}); !errors.Is(err, state.ErrStaleTelemetry) {
		t.Fatalf("expected ErrStaleTelemetry, got %v", err)
	}

	summary, err := agg.Record(e1)
	if err != nil {
		t.Fatalf("Record aggregate error: %v", err)
	}
	if summary.SampleCount != 1 {
		t.Fatalf("expected sample count 1, got %d", summary.SampleCount)
	}

	flushed := agg.FlushBefore(baseTime.Add(35 * time.Second))
	if len(flushed) != 1 {
		t.Fatalf("expected 1 flushed window, got %d", len(flushed))
	}

	if err := memStore.SaveEvent(context.Background(), e1); err != nil {
		t.Fatalf("SaveEvent error: %v", err)
	}
	if err := memStore.SaveState(context.Background(), currentState); err != nil {
		t.Fatalf("SaveState error: %v", err)
	}
	if err := memStore.SaveAggregates(context.Background(), flushed); err != nil {
		t.Fatalf("SaveAggregates error: %v", err)
	}
	if memStore.EventCount() != 1 || memStore.AggregateCount() != 1 {
		t.Fatalf("unexpected store counts: events=%d aggs=%d", memStore.EventCount(), memStore.AggregateCount())
	}
}