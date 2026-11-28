package tests

import (
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/fallback"
)

func TestHumanTakeoverBlocksAutonomy(t *testing.T) {
	result, err := fallback.Select(fallback.Input{
		Cause: fallback.CauseHumanTakeover,
		BatteryPercent: 80,
		Now: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != fallback.ActionBlockAutonomy {
		t.Fatalf("action = %s, want BLOCK_AUTONOMY", result.Action)
	}
}

func TestLowBatteryRequiresValidatedRecovery(t *testing.T) {
	result, err := fallback.Select(fallback.Input{
		Cause: fallback.CauseLowBattery,
		BatteryPercent: 5,
		ApprovedReturnPath: false,
		ApprovedLandingSite: false,
		Now: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != fallback.ActionEscalate {
		t.Fatalf("action = %s, want ESCALATE", result.Action)
	}
}