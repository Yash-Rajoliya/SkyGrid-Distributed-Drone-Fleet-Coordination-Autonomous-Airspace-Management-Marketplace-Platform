
package tests

import (
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/safety-engine/internal/rules"
)

func TestEmergencyBlocksAutonomousCommands(t *testing.T) {
	state := rules.EmergencyState{
		Active: true, Reason: "airspace hazard",
		ActivatedAt: time.Now(), FencingToken: 10,
	}
	if err := state.Validate(); err != nil {
		t.Fatal(err)
	}
	if !state.BlocksAutonomousCommands() {
		t.Fatal("active emergency must block autonomous commands")
	}
}

func TestActiveEmergencyRequiresFence(t *testing.T) {
	state := rules.EmergencyState{
		Active: true, Reason: "manual emergency", ActivatedAt: time.Now(),
	}
	if err := state.Validate(); err == nil {
		t.Fatal("expected missing fencing token to be rejected")
	}
}
