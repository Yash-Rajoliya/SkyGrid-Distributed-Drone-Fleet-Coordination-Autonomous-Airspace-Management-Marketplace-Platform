package policies

import (
	"errors"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/decision"
)

type MissionPolicy struct {
	AllowedMissionTypes map[string]bool
	AllowedModes        map[decision.OperationMode]bool
	MaxMissionDurationSeconds int64
	PolicyVersion       string
}

type MissionPolicyInput struct {
	MissionType       string
	Mode              decision.OperationMode
	DurationSeconds   int64
	RequiresRestrictedAirspace bool
	HasValidReservation bool
}

func (p MissionPolicy) Validate(in MissionPolicyInput) error {
	if p.PolicyVersion == "" || p.MaxMissionDurationSeconds <= 0 {
		return errors.New("invalid mission policy configuration")
	}
	if in.MissionType == "" || in.DurationSeconds <= 0 {
		return errors.New("mission type and positive duration are required")
	}
	if !p.AllowedMissionTypes[in.MissionType] {
		return errors.New("mission type not allowed by policy")
	}
	if !p.AllowedModes[in.Mode] {
		return errors.New("operation mode not allowed by policy")
	}
	if in.DurationSeconds > p.MaxMissionDurationSeconds {
		return errors.New("mission duration exceeds policy limit")
	}
	if in.RequiresRestrictedAirspace && !in.HasValidReservation {
		return errors.New("required airspace reservation is missing")
	}
	return nil
}