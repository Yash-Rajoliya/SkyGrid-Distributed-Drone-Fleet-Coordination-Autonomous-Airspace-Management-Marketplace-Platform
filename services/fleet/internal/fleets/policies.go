package fleets

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidFleetPolicy = errors.New("invalid fleet policy")

type Policy struct {
	FleetID                    string
	MaxConcurrentMissions      int
	RequireHumanApproval       bool
	AllowAutonomousAssignment  bool
	AllowCrossRegionAssignment bool
	MinimumBatteryPercent      float64
	MinimumHealthScore         float64
}

func ValidatePolicy(p Policy) error {
	if strings.TrimSpace(p.FleetID) == "" {
		return fmt.Errorf("%w: fleet_id is required", ErrInvalidFleetPolicy)
	}

	if p.MaxConcurrentMissions <= 0 {
		return fmt.Errorf(
			"%w: max_concurrent_missions must be positive",
			ErrInvalidFleetPolicy,
		)
	}

	if p.MinimumBatteryPercent < 0 ||
		p.MinimumBatteryPercent > 100 {
		return fmt.Errorf(
			"%w: minimum battery must be between 0 and 100",
			ErrInvalidFleetPolicy,
		)
	}

	if p.MinimumHealthScore < 0 ||
		p.MinimumHealthScore > 100 {
		return fmt.Errorf(
			"%w: minimum health score must be between 0 and 100",
			ErrInvalidFleetPolicy,
		)
	}

	if p.AllowCrossRegionAssignment {
		// Cross-region operation must still be validated by the
		// regional airspace and safety authorities.
		if p.MinimumBatteryPercent < 30 {
			return fmt.Errorf(
				"%w: cross-region assignment requires battery >= 30%%",
				ErrInvalidFleetPolicy,
			)
		}
	}

	return nil
}

func CanAcceptMission(
	p Policy,
	activeMissions int,
	autonomous bool,
	humanApproved bool,
) bool {
	if activeMissions < 0 || activeMissions >= p.MaxConcurrentMissions {
		return false
	}

	if autonomous && !p.AllowAutonomousAssignment {
		return false
	}

	if p.RequireHumanApproval && !humanApproved {
		return false
	}

	return true
}