package tests

import (
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/commands"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/compliance"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/decisions"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/events"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/retention"
)

func TestDecisionCommandComplianceAndRetentionTrails(t *testing.T) {
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)

	decTrail := decisions.NewTrail()
	dec, err := decTrail.RecordDecision(
		"dec-1", "tenant-1", "ap-south-1", "drone-1", "m-1",
		"planner-4d", "reroute_candidate", "accepted", "cleared conflict", now,
		map[string]string{"confidence": "0.98"},
	)
	if err != nil {
		t.Fatalf("RecordDecision error: %v", err)
	}
	if !events.VerifyChecksum(dec.AuditEvent) {
		t.Fatalf("expected valid decision audit checksum")
	}
	if got := decTrail.ListByDrone("tenant-1", "drone-1"); len(got) != 1 {
		t.Fatalf("expected 1 decision record for drone-1, got %d", len(got))
	}

	cmdTrail := commands.NewTrail()
	cmd1, err := cmdTrail.RecordCommand(
		"cmd-1", "idem-1", "tenant-1", "ap-south-1", "drone-1",
		"op-1", "drone.command", "goto_waypoint", 42, "issued", "operator dispatch", now,
	)
	if err != nil {
		t.Fatalf("RecordCommand error: %v", err)
	}
	cmd2, err := cmdTrail.RecordCommand(
		"cmd-1", "idem-1", "tenant-1", "ap-south-1", "drone-1",
		"op-1", "drone.command", "goto_waypoint", 42, "executed", "ack received", now.Add(2*time.Second),
	)
	if err != nil {
		t.Fatalf("RecordCommand executed error: %v", err)
	}
	if got := cmdTrail.ListByCommand("cmd-1"); len(got) != 2 {
		t.Fatalf("expected 2 command trail entries, got %d", len(got))
	}

	cmpTrail := compliance.NewTrail()
	cmpPass, err := cmpTrail.RecordCheck("chk-1", "tenant-1", "ap-south-1", "drone-1", "GEOFENCE_BOUNDS", true, "info", "within bounds", now)
	if err != nil {
		t.Fatalf("RecordCheck pass error: %v", err)
	}
	cmpFail, err := cmpTrail.RecordCheck("chk-2", "tenant-1", "ap-south-1", "drone-1", "BATTERY_RESERVE", false, "critical", "below reserve", now)
	if err != nil {
		t.Fatalf("RecordCheck fail error: %v", err)
	}
	if nonComp := cmpTrail.NonCompliantRecords(); len(nonComp) != 1 || nonComp[0].CheckID != "chk-2" {
		t.Fatalf("expected 1 non-compliant record chk-2, got %+v", nonComp)
	}

	// Retention test: old decision past 90d pruned, recent compliance retained
	oldEvent, err := events.NewAuditEvent(
		"aud-old", "tenant-1", "ap-south-1", "sys", "system",
		events.CategoryDecision, "old_dec", "drone-1", "ok", 0,
		now.Add(-120*24*time.Hour), nil,
	)
	if err != nil {
		t.Fatalf("NewAuditEvent old error: %v", err)
	}

	retMgr := retention.NewManager(retention.DefaultPolicy())
	retained, pruned, err := retMgr.PruneExpired([]events.AuditEvent{
		dec.AuditEvent,
		cmd1.AuditEvent,
		cmd2.AuditEvent,
		cmpPass.AuditEvent,
		cmpFail.AuditEvent,
		oldEvent,
	}, now)
	if err != nil {
		t.Fatalf("PruneExpired error: %v", err)
	}
	if len(pruned) != 1 || pruned[0].EventID != "aud-old" {
		t.Fatalf("expected aud-old to be pruned, got %+v", pruned)
	}
	if len(retained) != 5 {
		t.Fatalf("expected 5 retained events, got %d", len(retained))
	}
}