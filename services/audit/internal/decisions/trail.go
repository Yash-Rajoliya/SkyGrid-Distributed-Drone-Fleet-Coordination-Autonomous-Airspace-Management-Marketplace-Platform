package decisions

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/events"
)

type Record struct {
	DecisionID   string
	TenantID     string
	RegionID     string
	DroneID      string
	MissionID    string
	DecidedBy    string
	DecisionType string
	Outcome      string
	Rationale    string
	RecordedAt   time.Time
	AuditEvent   events.AuditEvent
}

type Trail struct {
	mu      sync.RWMutex
	records []Record
}

func NewTrail() *Trail {
	return &Trail{}
}

func (t *Trail) RecordDecision(
	decisionID string,
	tenantID string,
	regionID string,
	droneID string,
	missionID string,
	decidedBy string,
	decisionType string,
	outcome string,
	rationale string,
	recordedAt time.Time,
	meta map[string]string,
) (Record, error) {
	if strings.TrimSpace(decisionID) == "" ||
		strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(droneID) == "" ||
		strings.TrimSpace(decidedBy) == "" ||
		strings.TrimSpace(decisionType) == "" ||
		strings.TrimSpace(outcome) == "" {
		return Record{}, errors.New("decision_id, tenant_id, region_id, drone_id, decided_by, decision_type, and outcome are required")
	}
	if recordedAt.IsZero() {
		recordedAt = time.Now().UTC()
	}

	mergedMeta := make(map[string]string, len(meta)+3)
	for k, v := range meta {
		mergedMeta[k] = v
	}
	mergedMeta["drone_id"] = strings.TrimSpace(droneID)
	if strings.TrimSpace(missionID) != "" {
		mergedMeta["mission_id"] = strings.TrimSpace(missionID)
	}
	if strings.TrimSpace(rationale) != "" {
		mergedMeta["rationale"] = strings.TrimSpace(rationale)
	}

	ev, err := events.NewAuditEvent(
		"aud-dec-"+strings.TrimSpace(decisionID),
		tenantID,
		regionID,
		decidedBy,
		"decision_engine",
		events.CategoryDecision,
		strings.TrimSpace(decisionType),
		strings.TrimSpace(droneID),
		outcome,
		0,
		recordedAt,
		mergedMeta,
	)
	if err != nil {
		return Record{}, err
	}

	rec := Record{
		DecisionID:   strings.TrimSpace(decisionID),
		TenantID:     strings.TrimSpace(tenantID),
		RegionID:     strings.TrimSpace(regionID),
		DroneID:      strings.TrimSpace(droneID),
		MissionID:    strings.TrimSpace(missionID),
		DecidedBy:    strings.TrimSpace(decidedBy),
		DecisionType: strings.TrimSpace(decisionType),
		Outcome:      strings.TrimSpace(outcome),
		Rationale:    strings.TrimSpace(rationale),
		RecordedAt:   recordedAt.UTC(),
		AuditEvent:   ev,
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	t.records = append(t.records, rec)
	return rec, nil
}

func (t *Trail) ListByDrone(tenantID, droneID string) []Record {
	tid := strings.TrimSpace(tenantID)
	did := strings.TrimSpace(droneID)

	t.mu.RLock()
	defer t.mu.RUnlock()

	var out []Record
	for _, r := range t.records {
		if (tid == "" || r.TenantID == tid) && (did == "" || r.DroneID == did) {
			out = append(out, r)
		}
	}
	return out
}

func (t *Trail) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.records)
}