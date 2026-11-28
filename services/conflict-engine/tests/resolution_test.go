package tests

import (
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/resolution"
)

func TestRankMissionsIsDeterministic(t *testing.T) {
	input := []resolution.MissionPriority{
		{MissionID: "m-b", DroneID: "d-b", Priority: 2, Deadline: 100},
		{MissionID: "m-a", DroneID: "d-a", Priority: 2, Deadline: 100},
		{MissionID: "m-c", DroneID: "d-c", Priority: 1, Deadline: 50},
	}
	got, err := resolution.RankMissions(input)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].MissionID != "m-a" || got[1].MissionID != "m-b" || got[2].MissionID != "m-c" {
		t.Fatalf("unexpected order: %+v", got)
	}
}

func TestProposalRejectsExpiredCandidate(t *testing.T) {
	now := time.Now()
	err := resolution.ValidateProposal(resolution.Proposal{
		ID: "p1", DroneID: "d1", Kind: "reroute", ExpiresAt: now,
	}, now)
	if err == nil {
		t.Fatal("expected expired proposal to be rejected")
	}
}

func TestRerouteGuardPreventsLoop(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	guard := resolution.NewRerouteGuard(2, time.Minute)

	if err := guard.Allow("drone-1", now); err != nil {
		t.Fatalf("unexpected error on reroute 1: %v", err)
	}
	if err := guard.Allow("drone-1", now.Add(10*time.Second)); err != nil {
		t.Fatalf("unexpected error on reroute 2: %v", err)
	}
	err := guard.Allow("drone-1", now.Add(20*time.Second))
	if !errors.Is(err, resolution.ErrRerouteLoopDetected) {
		t.Fatalf("expected ErrRerouteLoopDetected, got %v", err)
	}

	route := []resolution.Waypoint{
		{Position: detection.Point3D{X: 0, Y: 0, Z: 50}, ETA: now},
		{Position: detection.Point3D{X: 20, Y: 20, Z: 50}, ETA: now.Add(30 * time.Second)},
	}
	if _, err := resolution.BuildRerouteProposal("r-1", "drone-1", route, now, 30*time.Second); err != nil {
		t.Fatalf("unexpected BuildRerouteProposal error: %v", err)
	}
}