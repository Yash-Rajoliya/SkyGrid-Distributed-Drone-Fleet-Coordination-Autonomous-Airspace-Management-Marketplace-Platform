
package tests

import (
	"testing"
	"time"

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
