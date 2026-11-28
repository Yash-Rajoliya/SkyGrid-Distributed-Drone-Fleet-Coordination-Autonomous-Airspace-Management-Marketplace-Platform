package enrichment

import (
	"context"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/normalization"
)

type DroneMetadata struct {
	FleetID           string
	RegionID          string
	ActiveMissionID   string
	Model             string
	AutonomyEnabled   bool
	HealthScore       float64
	MaxSafeAltitudeM  float64
}

type MetadataProvider interface {
	LookupDrone(ctx context.Context, tenantID, droneID string) (DroneMetadata, bool, error)
}

type EnrichedTelemetry struct {
	normalization.NormalizedTelemetry
	DroneModel         string
	AutonomyEnabled    bool
	HealthScore        float64
	GeofenceBreachRisk bool
	EnrichedAt         time.Time
}

type Enricher struct {
	provider MetadataProvider
	now      func() time.Time
}

func NewEnricher(provider MetadataProvider) *Enricher {
	return &Enricher{
		provider: provider,
		now:      time.Now,
	}
}

func (e *Enricher) Enrich(
	ctx context.Context,
	item normalization.NormalizedTelemetry,
) (EnrichedTelemetry, error) {
	nowFn := e.now
	if nowFn == nil {
		nowFn = time.Now
	}

	enriched := EnrichedTelemetry{
		NormalizedTelemetry: item,
		HealthScore:         100,
		EnrichedAt:          nowFn().UTC(),
	}

	if e.provider != nil && ctx != nil {
		if meta, ok, err := e.provider.LookupDrone(ctx, item.TenantID, item.DroneID); err != nil {
			return EnrichedTelemetry{}, err
		} else if ok {
			if enriched.FleetID == "" {
				enriched.FleetID = strings.TrimSpace(meta.FleetID)
			}
			if enriched.RegionID == "" {
				enriched.RegionID = strings.TrimSpace(meta.RegionID)
			}
			if enriched.MissionID == "" {
				enriched.MissionID = strings.TrimSpace(meta.ActiveMissionID)
			}
			enriched.DroneModel = strings.TrimSpace(meta.Model)
			enriched.AutonomyEnabled = meta.AutonomyEnabled
			if meta.HealthScore >= 0 && meta.HealthScore <= 100 {
				enriched.HealthScore = meta.HealthScore
			}
			if meta.MaxSafeAltitudeM > 0 && item.AltitudeMeters > meta.MaxSafeAltitudeM {
				enriched.GeofenceBreachRisk = true
			}
		}
	}

	if enriched.RegionID == "" {
		enriched.RegionID = "default-region"
	}
	if enriched.FleetID == "" {
		enriched.FleetID = "default-fleet"
	}

	return enriched, nil
}