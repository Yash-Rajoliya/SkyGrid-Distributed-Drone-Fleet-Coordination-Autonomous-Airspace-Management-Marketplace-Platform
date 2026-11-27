package authorization

import (
	"errors"
	"fmt"
)

var ErrUnauthorizedPilotAction = errors.New("unauthorized pilot action")

type Action string

const (
	ActionViewMission      Action = "VIEW_MISSION"
	ActionAcceptMission    Action = "ACCEPT_MISSION"
	ActionControlDrone     Action = "CONTROL_DRONE"
	ActionEmergencyControl Action = "EMERGENCY_CONTROL"
)

type PilotContext struct {
	PilotID              string
	TenantID             string
	RegionID             string
	Active               bool
	CertificationValid   bool
	AssignedMissionID    string
	AssignedDroneID      string
	EmergencyAuthorized  bool
}

type MissionContext struct {
	TenantID       string
	RegionID       string
	MissionID      string
	DroneID        string
	RequiresPilot  bool
}

func Authorize(
	pilot PilotContext,
	mission MissionContext,
	action Action,
) error {
	if pilot.PilotID == "" {
		return fmt.Errorf("%w: pilot identity missing", ErrUnauthorizedPilotAction)
	}

	if !pilot.Active {
		return fmt.Errorf(
			"%w: pilot is inactive",
			ErrUnauthorizedPilotAction,
		)
	}

	if pilot.TenantID != mission.TenantID {
		return fmt.Errorf(
			"%w: tenant boundary violation",
			ErrUnauthorizedPilotAction,
		)
	}

	if pilot.RegionID != mission.RegionID {
		return fmt.Errorf(
			"%w: regional boundary violation",
			ErrUnauthorizedPilotAction,
		)
	}

	switch action {
	case ActionViewMission:
		return nil

	case ActionAcceptMission:
		if pilot.AssignedMissionID != mission.MissionID {
			return fmt.Errorf(
				"%w: mission is not assigned to pilot",
				ErrUnauthorizedPilotAction,
			)
		}

		return nil

	case ActionControlDrone:
		if !pilot.CertificationValid {
			return fmt.Errorf(
				"%w: valid certification required",
				ErrUnauthorizedPilotAction,
			)
		}

		if pilot.AssignedMissionID != mission.MissionID ||
			pilot.AssignedDroneID != mission.DroneID {
			return fmt.Errorf(
				"%w: pilot is not assigned to mission/drone",
				ErrUnauthorizedPilotAction,
			)
		}

		if !mission.RequiresPilot {
			return fmt.Errorf(
				"%w: mission does not permit direct pilot control",
				ErrUnauthorizedPilotAction,
			)
		}

		return nil

	case ActionEmergencyControl:
		if !pilot.CertificationValid {
			return fmt.Errorf(
				"%w: valid certification required",
				ErrUnauthorizedPilotAction,
			)
		}

		if !pilot.EmergencyAuthorized {
			return fmt.Errorf(
				"%w: emergency authorization required",
				ErrUnauthorizedPilotAction,
			)
		}

		return nil

	default:
		return fmt.Errorf(
			"%w: unsupported action %q",
			ErrUnauthorizedPilotAction,
			action,
		)
	}
}