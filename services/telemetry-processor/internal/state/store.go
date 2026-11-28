package state

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/enrichment"
)

var ErrStaleTelemetry = errors.New("telemetry sample older than current drone state")

type DroneState struct {
	TenantID           string
	RegionID           string
	FleetID            string
	MissionID          string
	DroneID            string
	Latitude           float64
	Longitude          float64
	AltitudeMeters     float64
	SpeedMPS           float64
	BatteryPercent     float64
	TemperatureC       float64
	HealthScore        float64
	LowBatteryAlert    bool
	GeofenceBreachRisk bool
	LastEventID        string
	LastObservedAt     time.Time
	UpdatedAt          time.Time
}

type Store struct {
	mu     sync.RWMutex
	states map[string]DroneState
}

func NewStore() *Store {
	return &Store{
		states: make(map[string]DroneState),
	}
}

func (s *Store) Upsert(sample enrichment.EnrichedTelemetry) (DroneState, error) {
	tenantID := strings.TrimSpace(sample.TenantID)
	droneID := strings.TrimSpace(sample.DroneID)
	if tenantID == "" || droneID == "" {
		return DroneState{}, errors.New("tenant_id and drone_id are required")
	}

	k := makeKey(tenantID, droneID)

	s.mu.Lock()
	defer s.mu.Unlock()

	if prev, exists := s.states[k]; exists {
		if sample.Timestamp.Before(prev.LastObservedAt) {
			return prev, ErrStaleTelemetry
		}
	}

	next := DroneState{
		TenantID:           tenantID,
		RegionID:           sample.RegionID,
		FleetID:            sample.FleetID,
		MissionID:          sample.MissionID,
		DroneID:            droneID,
		Latitude:           sample.Latitude,
		Longitude:          sample.Longitude,
		AltitudeMeters:     sample.AltitudeMeters,
		SpeedMPS:           sample.SpeedMPS,
		BatteryPercent:     sample.BatteryPercent,
		TemperatureC:       sample.TemperatureC,
		HealthScore:        sample.HealthScore,
		LowBatteryAlert:    sample.LowBatteryAlert,
		GeofenceBreachRisk: sample.GeofenceBreachRisk,
		LastEventID:        sample.EventID,
		LastObservedAt:     sample.Timestamp.UTC(),
		UpdatedAt:          sample.EnrichedAt.UTC(),
	}
	s.states[k] = next
	return next, nil
}

func (s *Store) Get(tenantID, droneID string) (DroneState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	st, ok := s.states[makeKey(strings.TrimSpace(tenantID), strings.TrimSpace(droneID))]
	return st, ok
}

func makeKey(tenantID, droneID string) string {
	return tenantID + ":" + droneID
}