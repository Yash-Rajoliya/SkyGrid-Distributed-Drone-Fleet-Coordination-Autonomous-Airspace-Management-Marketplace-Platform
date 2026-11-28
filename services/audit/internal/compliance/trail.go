package compliance

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/events"
)

type CheckRecord struct {
	CheckID     string
	TenantID    string
	RegionID    string
	SubjectID   string
	PolicyCode  string
	Compliant   bool
	Severity    string
	Detail      string
	CheckedAt   time.Time
	AuditEvent  events.AuditEvent
}

type Trail struct {
	mu      sync.RWMutex
	records []CheckRecord
}

func NewTrail() *Trail {
	return &Trail{}
}

func (t *Trail) RecordCheck(
	checkID string,
	tenantID string,
	regionID string,
	subjectID string,
	policyCode string,
	compliant bool,
	severity string,
	detail string,
	checkedAt time.Time,
) (CheckRecord, error) {
	if strings.TrimSpace(checkID) == "" ||
		strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(subjectID) == "" ||
		strings.TrimSpace(policyCode) == "" {
		return CheckRecord{}, errors.New("check_id, tenant_id, region_id, subject_id, and policy_code are required")
	}
	if checkedAt.IsZero() {
		checkedAt = time.Now().UTC()
	}

	sev := strings.ToLower(strings.TrimSpace(severity))
	if sev == "" {
		if compliant {
			sev = "info"
		} else {
			sev = "high"
		}
	}

	outcome := "compliant"
	if !compliant {
		outcome = "non_compliant"
	}

	meta := map[string]string{
		"policy_code": strings.ToUpper(strings.TrimSpace(policyCode)),
		"severity":    sev,
	}
	if strings.TrimSpace(detail) != "" {
		meta["detail"] = strings.TrimSpace(detail)
	}

	ev, err := events.NewAuditEvent(
		"aud-cmp-"+strings.TrimSpace(checkID),
		tenantID,
		regionID,
		"compliance_engine",
		"compliance_verifier",
		events.CategoryCompliance,
		"compliance."+outcome,
		strings.TrimSpace(subjectID),
		outcome,
		0,
		checkedAt,
		meta,
	)
	if err != nil {
		return CheckRecord{}, err
	}

	rec := CheckRecord{
		CheckID:    strings.TrimSpace(checkID),
		TenantID:   strings.TrimSpace(tenantID),
		RegionID:   strings.TrimSpace(regionID),
		SubjectID:  strings.TrimSpace(subjectID),
		PolicyCode: strings.ToUpper(strings.TrimSpace(policyCode)),
		Compliant:  compliant,
		Severity:   sev,
		Detail:     strings.TrimSpace(detail),
		CheckedAt:  checkedAt.UTC(),
		AuditEvent: ev,
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	t.records = append(t.records, rec)
	return rec, nil
}

func (t *Trail) NonCompliantRecords() []CheckRecord {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var out []CheckRecord
	for _, r := range t.records {
		if !r.Compliant {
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