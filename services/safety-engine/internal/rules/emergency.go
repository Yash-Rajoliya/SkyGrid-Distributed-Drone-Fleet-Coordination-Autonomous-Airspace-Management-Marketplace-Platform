
package rules

import (
	"errors"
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
	if e.Reason == "" || e.ActivatedAt.IsZero() || e.FencingToken == 0 {
		return errors.New("active emergency requires reason, timestamp, and fencing token")
	}
	return nil
}

// BlocksAutonomousCommands deliberately gives emergency state precedence
// over autonomy decisions.
func (e EmergencyState) BlocksAutonomousCommands() bool {
	return e.Active
}
