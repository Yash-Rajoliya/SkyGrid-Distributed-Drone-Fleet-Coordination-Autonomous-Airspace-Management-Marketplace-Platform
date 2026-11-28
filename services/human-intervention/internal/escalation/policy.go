package escalation

import (
	"errors"
	"strings"
	"time"
)

type Tier string

const (
	TierOperator  Tier = "L1_OPERATOR"
	TierSupervisor Tier = "L2_SUPERVISOR"
	TierEmergency  Tier = "L3_EMERGENCY_COMMAND"
)

type Trigger struct {
	TenantID   string
	RegionID   string
	DroneID    string
	MissionID  string
	SignalCode string
	Severity   int // 1 (low) .. 10 (critical)
	OccurredAt time.Time
}

type Rule struct {
	SignalCode      string
	MinSeverity     int
	Tier            Tier
	ResponseSLA     time.Duration
	RequireTakeover bool
}

type Decision struct {
	TenantID        string
	RegionID        string
	DroneID         string
	MissionID       string
	SignalCode      string
	Tier            Tier
	RequireTakeover bool
	ResponseDueAt   time.Time
	EvaluatedAt     time.Time
}

func DefaultRules() []Rule {
	return []Rule{
		{
			SignalCode:      "GEOFENCE_BREACH",
			MinSeverity:     7,
			Tier:            TierEmergency,
			ResponseSLA:     15 * time.Second,
			RequireTakeover: true,
		},
		{
			SignalCode:      "LOW_BATTERY_CRITICAL",
			MinSeverity:     7,
			Tier:            TierEmergency,
			ResponseSLA:     20 * time.Second,
			RequireTakeover: true,
		},
		{
			SignalCode:      "CONFLICT_DETECTED",
			MinSeverity:     6,
			Tier:            TierSupervisor,
			ResponseSLA:     30 * time.Second,
			RequireTakeover: true,
		},
		{
			SignalCode:      "WEATHER_DEGRADED",
			MinSeverity:     4,
			Tier:            TierSupervisor,
			ResponseSLA:     60 * time.Second,
			RequireTakeover: false,
		},
	}
}

type Policy struct {
	rules []Rule
}

func NewPolicy(rules []Rule) *Policy {
	cp := make([]Rule, len(rules))
	copy(cp, rules)
	return &Policy{rules: cp}
}

func (p *Policy) Evaluate(t Trigger, now time.Time) (Decision, error) {
	if strings.TrimSpace(t.TenantID) == "" ||
		strings.TrimSpace(t.RegionID) == "" ||
		strings.TrimSpace(t.DroneID) == "" ||
		strings.TrimSpace(t.SignalCode) == "" {
		return Decision{}, errors.New("tenant, region, drone, and signal code are required")
	}
	if t.Severity < 1 || t.Severity > 10 {
		return Decision{}, errors.New("severity must be between 1 and 10")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	code := strings.ToUpper(strings.TrimSpace(t.SignalCode))
	var matched *Rule
	for i := range p.rules {
		r := p.rules[i]
		if strings.EqualFold(strings.TrimSpace(r.SignalCode), code) && t.Severity >= r.MinSeverity {
			if matched == nil || tierRank(r.Tier) > tierRank(matched.Tier) {
				copyRule := r
				matched = &copyRule
			}
		}
	}

	tier := TierOperator
	sla := 2 * time.Minute
	requireTakeover := t.Severity >= 8

	if t.Severity >= 9 {
		tier = TierEmergency
		sla = 15 * time.Second
		requireTakeover = true
	} else if matched != nil {
		tier = matched.Tier
		if matched.ResponseSLA > 0 {
			sla = matched.ResponseSLA
		}
		requireTakeover = matched.RequireTakeover
	}

	return Decision{
		TenantID:        strings.TrimSpace(t.TenantID),
		RegionID:        strings.TrimSpace(t.RegionID),
		DroneID:         strings.TrimSpace(t.DroneID),
		MissionID:       strings.TrimSpace(t.MissionID),
		SignalCode:      code,
		Tier:            tier,
		RequireTakeover: requireTakeover,
		ResponseDueAt:   now.UTC().Add(sla),
		EvaluatedAt:     now.UTC(),
	}, nil
}

func tierRank(t Tier) int {
	switch t {
	case TierEmergency:
		return 3
	case TierSupervisor:
		return 2
	default:
		return 1
	}
}