package retention

import (
	"errors"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/events"
)

type Policy struct {
	DefaultRetention    time.Duration
	ComplianceRetention time.Duration
	CommandRetention    time.Duration
	DecisionRetention   time.Duration
}

func DefaultPolicy() Policy {
	return Policy{
		DefaultRetention:    30 * 24 * time.Hour,
		ComplianceRetention: 365 * 24 * time.Hour,
		CommandRetention:    90 * 24 * time.Hour,
		DecisionRetention:   90 * 24 * time.Hour,
	}
}

type Manager struct {
	policy Policy
}

func NewManager(policy Policy) *Manager {
	if policy.DefaultRetention <= 0 {
		policy.DefaultRetention = 30 * 24 * time.Hour
	}
	if policy.ComplianceRetention <= 0 {
		policy.ComplianceRetention = 365 * 24 * time.Hour
	}
	if policy.CommandRetention <= 0 {
		policy.CommandRetention = 90 * 24 * time.Hour
	}
	if policy.DecisionRetention <= 0 {
		policy.DecisionRetention = 90 * 24 * time.Hour
	}
	return &Manager{policy: policy}
}

func (m *Manager) RetentionFor(cat events.Category) time.Duration {
	switch cat {
	case events.CategoryCompliance:
		return m.policy.ComplianceRetention
	case events.CategoryCommand:
		return m.policy.CommandRetention
	case events.CategoryDecision:
		return m.policy.DecisionRetention
	default:
		return m.policy.DefaultRetention
	}
}

func (m *Manager) IsExpired(ev events.AuditEvent, now time.Time) (bool, error) {
	if now.IsZero() {
		return false, errors.New("now timestamp is required")
	}
	if ev.OccurredAt.IsZero() {
		return false, errors.New("event occurred_at is required")
	}
	maxAge := m.RetentionFor(ev.Category)
	return now.UTC().Sub(ev.OccurredAt.UTC()) > maxAge, nil
}

func (m *Manager) PruneExpired(all []events.AuditEvent, now time.Time) (retained []events.AuditEvent, pruned []events.AuditEvent, err error) {
	if now.IsZero() {
		return nil, nil, errors.New("now timestamp is required")
	}
	retained = make([]events.AuditEvent, 0, len(all))
	pruned = make([]events.AuditEvent, 0)
	for _, ev := range all {
		expired, checkErr := m.IsExpired(ev, now)
		if checkErr != nil {
			return nil, nil, checkErr
		}
		if expired {
			pruned = append(pruned, ev)
		} else {
			retained = append(retained, ev)
		}
	}
	return retained, pruned, nil
}