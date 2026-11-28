package rules

import (
	"errors"
	"strings"
	"time"
)

type EmergencyState struct {
	Active       bool
	Reason       string
	ActivatedAt  time.Time
	FencingToken uint64
}

func (e EmergencyState) Validate() error {
	if !e.Active {
		return nil
	}
	if strings.TrimSpace(e.Reason) == "" || e.ActivatedAt.IsZero() || e.FencingToken == 0 {
		return errors.New("active emergency requires reason, timestamp, and fencing token")
	}
	return nil
}

// BlocksAutonomousCommands deliberately gives emergency state precedence
// over ordinary autonomy decisions while allowing authorized emergency overrides.
func (e EmergencyState) BlocksAutonomousCommands() bool {
	return e.Active
}

func (e EmergencyState) AllowsEmergencyAction(commandKind string) bool {
	if !e.Active {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(commandKind)) {
	case "emergency_land", "emergency_stop", "abort", "return_home", "return_to_home", "safety_hold":
		return true
	default:
		return false
	}
}