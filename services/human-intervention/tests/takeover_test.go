package tests

import (
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/approval"
	signing "github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/command-signing"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/escalation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/takeover"
)

func TestTakeoverEscalationApprovalAndSigning(t *testing.T) {
	now := time.Date(2026, 11, 28, 14, 0, 0, 0, time.UTC)
	mgr := takeover.NewManager(15 * time.Minute)

	sess, err := mgr.Acquire("sess-1", "tenant-1", "ap-south-1", "drone-1", "op-1", "conflict avoidance", 10, now, 0)
	if err != nil || !sess.Active {
		t.Fatalf("Acquire failed: sess=%+v err=%v", sess, err)
	}

	// Duplicate active takeover should be rejected
	if _, err := mgr.Acquire("sess-2", "tenant-1", "ap-south-1", "drone-1", "op-2", "duplicate", 11, now.Add(time.Second), 0); !errors.Is(err, takeover.ErrTakeoverAlreadyActive) {
		t.Fatalf("expected ErrTakeoverAlreadyActive, got %v", err)
	}

	// Stale fencing token should be rejected even after release
	if _, err := mgr.Release("tenant-1", "drone-1", "op-1", now.Add(5*time.Second)); err != nil {
		t.Fatalf("Release failed: %v", err)
	}
	if _, err := mgr.Acquire("sess-3", "tenant-1", "ap-south-1", "drone-1", "op-2", "stale token", 10, now.Add(10*time.Second), 0); !errors.Is(err, takeover.ErrInvalidFencingToken) {
		t.Fatalf("expected ErrInvalidFencingToken, got %v", err)
	}

	pol := escalation.NewPolicy(escalation.DefaultRules())
	dec, err := pol.Evaluate(escalation.Trigger{
		TenantID:   "tenant-1",
		RegionID:   "ap-south-1",
		DroneID:    "drone-1",
		MissionID:  "m-10",
		SignalCode: "CONFLICT_DETECTED",
		Severity:   7,
		OccurredAt: now,
	}, now)
	if err != nil || dec.Tier != escalation.TierSupervisor {
		t.Fatalf("expected TierSupervisor decision, got %+v err=%v", dec, err)
	}

	wf := approval.NewWorkflow(5 * time.Minute)
	req, err := wf.CreateRequest("apr-1", "tenant-1", "ap-south-1", "drone-1", "reroute_hold", "op-1", false, now, 0)
	if err != nil {
		t.Fatalf("CreateRequest failed: %v", err)
	}
	decided, err := wf.Decide("apr-1", true, "sup-1", "approved", now.Add(2*time.Second))
	if err != nil || decided.Status != approval.StatusApproved {
		t.Fatalf("Decide failed: %+v err=%v", decided, err)
	}

	signer := signing.NewSigner("test-secret")
	signed, err := signer.Sign(signing.CommandPayload{
		CommandID:    "cmd-1",
		TenantID:     "tenant-1",
		RegionID:     "ap-south-1",
		DroneID:      "drone-1",
		OperatorID:   "op-1",
		Kind:         "reroute_hold",
		FencingToken: 12,
		Emergency:    false,
		IssuedAt:     now,
	})
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	ok, err := signer.Verify(signed)
	if err != nil || !ok {
		t.Fatalf("Verify failed: ok=%v err=%v", ok, err)
	}
}