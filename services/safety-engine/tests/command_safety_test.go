
package tests

import (
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/safety-engine/internal/validation"
)

func TestCommandRejectsStaleFenceAndSequence(t *testing.T) {
	now := time.Now()
	cmd := validation.Command{
		ID: "cmd-1", MissionID: "mission-1", DroneID: "drone-1",
		RegionID: "region-1", Sequence: 8, FencingToken: 4,
		IdempotencyKey: "mission-1:8", Kind: "navigate",
		ExpiresAt: now.Add(5 * time.Second),
		Target: validation.Waypoint{
			X: 10, Y: 20, AltitudeM: 50, ETA: now.Add(time.Second),
		},
	}
	ctx := validation.CommandContext{
		ExpectedRegion: "region-1", CurrentFencingToken: 5,
		LastAcceptedSequence: 7, Now: now, MaxTTL: 10 * time.Second,
	}
	if err := validation.ValidateCommand(cmd, ctx); err == nil {
		t.Fatal("expected stale fence rejection")
	}

	cmd.FencingToken = 5
	ctx.LastAcceptedSequence = 8
	if err := validation.ValidateCommand(cmd, ctx); err == nil {
		t.Fatal("expected stale sequence rejection")
	}
}
