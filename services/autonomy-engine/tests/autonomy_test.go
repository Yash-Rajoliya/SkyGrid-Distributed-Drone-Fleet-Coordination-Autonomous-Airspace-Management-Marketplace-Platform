package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/decision"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/policies"
)

type plannerStub struct {
	proposal decision.Proposal
	err      error
}

func (p plannerStub) Propose(context.Context, decision.MissionContext) (decision.Proposal, error) {
	return p.proposal, p.err
}

type evaluatorStub struct {
	result policies.Result
	err    error
}

func (e evaluatorStub) Evaluate(
	context.Context,
	decision.MissionContext,
	decision.Proposal,
) (policies.Result, error) {
	return e.result, e.err
}

func validContext(now time.Time) decision.MissionContext {
	return decision.MissionContext{
		TenantID: "tenant-1", RegionID: "region-1", MissionID: "mission-1",
		DroneID: "drone-1", FleetID: "fleet-1",
		Mode: decision.ModeFullyAutonomous, MissionStatus: "ACTIVE",
		CurrentLatitude: 12.9, CurrentLongitude: 77.6,
		AltitudeMeters: 80, BatteryPercent: 90,
		TelemetryObserved: now.Add(-time.Second),
		WeatherObserved:   now.Add(-time.Second),
		PositionUncertaintyMeters: 1,
		GeofenceClear: true, AirspaceReserved: true, CommunicationHealthy: true,
	}
}

func validProposal() decision.Proposal {
	return decision.Proposal{
		Kind:   decision.DecisionContinue,
		Reason: "route remains valid",
		Confidence: decision.Confidence{
			Model: 0.99, Telemetry: 0.99, Weather: 0.98, Route: 0.99, Policy: 1,
		},
		ModelID: "planner-1", ModelVersion: "v1",
	}
}

func TestDecisionRequiresPolicyAndSafetyValidation(t *testing.T) {
	now := time.Now().UTC()
	policy := policies.AutonomyPolicy{
		Version:                     "policy-v1",
		AllowFullyAutonomous:        true,
		MinimumBatteryPercent:       15,
		RequireHealthyCommunication: true,
	}

	engine := decision.NewEngine(
		plannerStub{proposal: validProposal()},
		policy,
	)

	got, err := engine.Decide(context.Background(), validContext(now))
	if err != nil {
		t.Fatal(err)
	}
	if !got.RequiresSafetyValidation {
		t.Fatal("all autonomy decisions must require safety validation")
	}
	if got.ID == "" || got.PolicyVersion != "policy-v1" {
		t.Fatalf("decision missing provenance: %+v", got)
	}
}

func TestDecisionRejectsHumanControlledMode(t *testing.T) {
	now := time.Now().UTC()
	m := validContext(now)
	m.Mode = decision.ModeHumanControlled

	engine := decision.NewEngine(
		plannerStub{proposal: validProposal()},
		policies.AutonomyPolicy{Version: "policy-v1"},
	)

	if _, err := engine.Decide(context.Background(), m); err == nil {
		t.Fatal("human-controlled mission must reject autonomous decisions")
	}
}

func TestDecisionRejectsTakeover(t *testing.T) {
	now := time.Now().UTC()
	m := validContext(now)
	m.HumanTakeover = true

	engine := decision.NewEngine(
		plannerStub{proposal: validProposal()},
		policies.AutonomyPolicy{
			Version: "policy-v1", AllowFullyAutonomous: true,
		},
	)

	if _, err := engine.Decide(context.Background(), m); err == nil {
		t.Fatal("autonomy must be blocked during human takeover")
	}
}

func TestDecisionPropagatesPlannerFailure(t *testing.T) {
	engine := decision.NewEngine(
		plannerStub{err: errors.New("planner unavailable")},
		policies.AutonomyPolicy{Version: "policy-v1"},
	)

	if _, err := engine.Decide(context.Background(), validContext(time.Now().UTC())); err == nil {
		t.Fatal("expected planner failure")
	}
}

func TestDecisionRejectsStaleTelemetry(t *testing.T) {
	now := time.Now().UTC()
	m := validContext(now)
	m.TelemetryObserved = now.Add(-time.Minute)

	engine := decision.NewEngine(
		plannerStub{proposal: validProposal()},
		policies.AutonomyPolicy{
			Version: "policy-v1", AllowFullyAutonomous: true,
		},
	)

	if _, err := engine.Decide(context.Background(), m); err == nil {
		t.Fatal("expected stale telemetry to be rejected")
	}
}

func TestDecisionEscalatesOnLowConfidenceAndPreventsLoop(t *testing.T) {
	now := time.Now().UTC()
	m := validContext(now)
	prop := validProposal()
	prop.Confidence.Telemetry = 0.65

	engine := decision.NewEngine(
		plannerStub{proposal: prop},
		policies.AutonomyPolicy{
			Version:              "policy-v1",
			AllowFullyAutonomous: true,
		},
	)

	escalated, err := engine.Decide(context.Background(), m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if escalated.Kind != decision.DecisionEscalate {
		t.Fatalf("expected DecisionEscalate, got %s", escalated.Kind)
	}

	m.EscalationCount = 3
	m.MaxEscalations = 3
	fallback, err := engine.Decide(context.Background(), m)
	if err != nil {
		t.Fatalf("unexpected fallback error: %v", err)
	}
	if fallback.Kind != decision.DecisionReturnHome {
		t.Fatalf("expected deterministic fallback DecisionReturnHome after max escalations, got %s", fallback.Kind)
	}
}