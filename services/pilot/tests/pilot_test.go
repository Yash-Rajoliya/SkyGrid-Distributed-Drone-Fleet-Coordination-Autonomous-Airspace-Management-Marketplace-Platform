package tests

import (
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/pilot/internal/assignments"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/pilot/internal/authorization"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/pilot/internal/pilots"
)

func TestRegisterPilot(t *testing.T) {
	pilot, err := pilots.Register(
		pilots.RegistrationRequest{
			TenantID:  "tenant-1",
			RegionID:  "region-1",
			FirstName: "Jane",
			LastName:  "Doe",
			Email:     "JANE@example.com",
		},
		time.Now(),
	)

	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if pilot.ID == "" {
		t.Fatal("expected pilot ID")
	}

	if pilot.Status != pilots.StatusPending {
		t.Fatalf(
			"status = %s, want %s",
			pilot.Status,
			pilots.StatusPending,
		)
	}

	if pilot.Email != "jane@example.com" {
		t.Fatalf("email normalization failed: %s", pilot.Email)
	}
}

func TestCertificationValidation(t *testing.T) {
	now := time.Now()

	cert := pilots.Certification{
		ID:            "cert-1",
		PilotID:       "pilot-1",
		Type:          pilots.CertificationRemotePilot,
		CertificateNo: "CERT-001",
		IssuedAt:      now.Add(-24 * time.Hour),
		ExpiresAt:     now.Add(365 * 24 * time.Hour),
		Verified:      true,
	}

	if err := pilots.ValidateCertification(cert, now); err != nil {
		t.Fatalf("ValidateCertification() error = %v", err)
	}
}

func TestAssignmentLifecycle(t *testing.T) {
	now := time.Now()

	a, err := assignments.NewAssignment(
		assignments.CreateRequest{
			TenantID:  "tenant-1",
			PilotID:   "pilot-1",
			MissionID: "mission-1",
			DroneID:   "drone-1",
		},
		now,
	)
	if err != nil {
		t.Fatalf("NewAssignment() error = %v", err)
	}

	if err := a.Accept(now.Add(time.Minute)); err != nil {
		t.Fatalf("Accept() error = %v", err)
	}

	if err := a.Complete(now.Add(10 * time.Minute)); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if a.Status != assignments.Completed {
		t.Fatalf(
			"status = %s, want %s",
			a.Status,
			assignments.Completed,
		)
	}
}

func TestPilotAuthorizationTenantAndMissionBoundary(t *testing.T) {
	pilot := authorization.PilotContext{
		PilotID:            "pilot-1",
		TenantID:           "tenant-1",
		RegionID:           "region-1",
		Active:             true,
		CertificationValid: true,
		AssignedMissionID:  "mission-1",
		AssignedDroneID:    "drone-1",
	}

	mission := authorization.MissionContext{
		TenantID:      "tenant-1",
		RegionID:      "region-1",
		MissionID:     "mission-1",
		DroneID:       "drone-1",
		RequiresPilot: true,
	}

	if err := authorization.Authorize(
		pilot,
		mission,
		authorization.ActionControlDrone,
	); err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
}

func TestPilotAuthorizationRejectsCrossTenantControl(t *testing.T) {
	pilot := authorization.PilotContext{
		PilotID:            "pilot-1",
		TenantID:           "tenant-1",
		RegionID:           "region-1",
		Active:             true,
		CertificationValid: true,
		AssignedMissionID:  "mission-1",
		AssignedDroneID:    "drone-1",
	}

	mission := authorization.MissionContext{
		TenantID:      "tenant-2",
		RegionID:      "region-1",
		MissionID:     "mission-1",
		DroneID:       "drone-1",
		RequiresPilot: true,
	}

	if err := authorization.Authorize(
		pilot,
		mission,
		authorization.ActionControlDrone,
	); err == nil {
		t.Fatal("expected cross-tenant control to be rejected")
	}
}