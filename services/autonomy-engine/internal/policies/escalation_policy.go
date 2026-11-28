package policies

import (
	"errors"
	"time"
)

type EscalationInput struct {
	Confidence               float64
	TelemetryAge             time.Duration
	WeatherAge               time.Duration
	PositionUncertaintyMeters float64
	BatteryPercent           float64
	ConflictDetected         bool
	SafetyViolation          bool
	HumanRequestedTakeover   bool
	PlannerError             bool
}

type EscalationPolicy struct {
	MinimumConfidence        float64
	MaxTelemetryAge          time.Duration
	MaxWeatherAge            time.Duration
	MaxPositionUncertaintyM  float64
	MinimumBatteryPercent    float64
}

type EscalationResult struct {
	Required bool
	Reasons  []string
}

func (p EscalationPolicy) Evaluate(in EscalationInput) (EscalationResult, error) {
	if p.MinimumConfidence < 0 || p.MinimumConfidence > 1 ||
		p.MaxTelemetryAge <= 0 || p.MaxWeatherAge <= 0 ||
		p.MaxPositionUncertaintyM <= 0 ||
		p.MinimumBatteryPercent < 0 || p.MinimumBatteryPercent > 100 {
		return EscalationResult{}, errors.New("invalid escalation policy configuration")
	}
	if in.Confidence < 0 || in.Confidence > 1 ||
		in.BatteryPercent < 0 || in.BatteryPercent > 100 ||
		in.TelemetryAge < 0 || in.WeatherAge < 0 ||
		in.PositionUncertaintyMeters < 0 {
		return EscalationResult{}, errors.New("invalid escalation input")
	}

	var reasons []string
	add := func(reason string) { reasons = append(reasons, reason) }

	if in.Confidence < p.MinimumConfidence {
		add("LOW_CONFIDENCE")
	}
	if in.TelemetryAge > p.MaxTelemetryAge {
		add("STALE_TELEMETRY")
	}
	if in.WeatherAge > p.MaxWeatherAge {
		add("STALE_WEATHER")
	}
	if in.PositionUncertaintyMeters > p.MaxPositionUncertaintyM {
		add("POSITION_UNCERTAINTY")
	}
	if in.BatteryPercent < p.MinimumBatteryPercent {
		add("LOW_BATTERY")
	}
	if in.ConflictDetected {
		add("AIRSPACE_CONFLICT")
	}
	if in.SafetyViolation {
		add("SAFETY_VIOLATION")
	}
	if in.HumanRequestedTakeover {
		add("HUMAN_TAKEOVER_REQUESTED")
	}
	if in.PlannerError {
		add("PLANNER_FAILURE")
	}

	return EscalationResult{Required: len(reasons) > 0, Reasons: reasons}, nil
}