package tests

import (
	"context"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/decision"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/policies"
)

func TestPolicyBlocksUnreservedAirspace(t *testing.T) {
	policy := policies.AutonomyPolicy{
		Version: "policy-v1", AllowFullyAutonomous: true,
		MinimumBatteryPercent: 10,
	}
	m := validContext(time.Now().UTC())
	m.AirspaceReserved = false

	result, err := policy.Evaluate(context.Background(), m, validProposal())
	if err != nil {
		t.Fatal(err)
	}
	if result.Allowed {
		t.Fatal("policy must reject unreserved airspace")
	}
}

func TestPolicyBlocksLowBattery(t *testing.T) {
	policy := policies.AutonomyPolicy{
		Version: "policy-v1", AllowFullyAutonomous: true,
		MinimumBatteryPercent: 20,
	}
	m := validContext(time.Now().UTC())
	m.BatteryPercent = 5

	result, err := policy.Evaluate(context.Background(), m, validProposal())
	if err != nil {
		t.Fatal(err)
	}
	if result.Allowed {
		t.Fatal("policy must reject low battery")
	}
}

func TestConfidenceUsesConservativeMinimum(t *testing.T) {
	confidence := decision.Confidence{
		Model: 0.99, Telemetry: 0.95, Weather: 0.7, Route: 0.98, Policy: 1,
	}
	got, err := confidence.Aggregate()
	if err != nil {
		t.Fatal(err)
	}
	if got != 0.7 {
		t.Fatalf("confidence = %f, want 0.7", got)
	}
}

func TestEscalationPolicyDetectsStaleTelemetry(t *testing.T) {
	policy := policies.EscalationPolicy{
		MinimumConfidence: 0.8,
		MaxTelemetryAge: time.Second,
		MaxWeatherAge: time.Minute,
		MaxPositionUncertaintyM: 10,
		MinimumBatteryPercent: 15,
	}
	result, err := policy.Evaluate(policies.EscalationInput{
		Confidence: 0.99,
		TelemetryAge: 10 * time.Second,
		WeatherAge: time.Second,
		PositionUncertaintyMeters: 1,
		BatteryPercent: 80,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Required {
		t.Fatal("stale telemetry must trigger escalation")
	}
}