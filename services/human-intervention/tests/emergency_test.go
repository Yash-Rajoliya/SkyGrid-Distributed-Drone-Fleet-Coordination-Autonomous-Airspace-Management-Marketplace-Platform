package tests

import (
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/approval"
	signing "github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/command-signing"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/emergency"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/escalation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/supervisor"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/takeover"
)

func TestEmergencyOverrideAndPriorityDispatch(t *testing.T) {
	now := time.Date(2026, 11, 28, 14, 15, 0, 0, time.UTC)

	emg := emergency.NewHandler()
	if _, err := emg.ActivateAndApprove(
		"inc-unauth", "tenant-1", "ap-south-1", "drone-2", "low battery",
		"emergency_land", "op-regular", []string{"drone.command"}, 5, now,
	); !errors.Is(err, emergency.ErrUnauthorizedEmergency) {
		t.Fatalf("expected ErrUnauthorizedEmergency for non-emergency role, got %v", err)
	}

	sup := supervisor.NewController(
		takeover.NewManager(15*time.Minute),
		escalation.NewPolicy(escalation.DefaultRules()),
		approval.NewWorkflow(5*time.Minute),
		emg,
		signing.NewSigner("emergency-secret"),
	)

	out, err := sup.DispatchEmergencyOverride(supervisor.EmergencyDispatchInput{
		IncidentID:   "inc-1",
		CommandID:    "cmd-emg-1",
		TenantID:     "tenant-1",
		RegionID:     "ap-south-1",
		DroneID:      "drone-2",
		OperatorID:   "cmdr-1",
		Roles:        []string{"drone.emergency"},
		Reason:       "geofence breach imminent",
		CommandKind:  "emergency_land",
		FencingToken: 99,
		Now:          now,
	})
	if err != nil {
		t.Fatalf("DispatchEmergencyOverride failed: %v", err)
	}
	if !out.Incident.Active || !out.Incident.Approved {
		t.Fatalf("expected active & approved emergency incident, got %+v", out.Incident)
	}
	if out.Approval.Status != approval.StatusApproved {
		t.Fatalf("expected approved emergency request, got %+v", out.Approval)
	}
	if !out.Command.Payload.Emergency || out.Command.Signature == "" {
		t.Fatalf("expected signed emergency command, got %+v", out.Command)
	}
}