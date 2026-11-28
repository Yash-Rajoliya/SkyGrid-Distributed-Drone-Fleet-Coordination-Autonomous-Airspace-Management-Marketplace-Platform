package fallback

import (
	"errors"
	"time"
)

type Cause string

const (
	CauseStaleTelemetry Cause = "STALE_TELEMETRY"
	CausePlannerFailure Cause = "PLANNER_FAILURE"
	CauseLowBattery     Cause = "LOW_BATTERY"
	CauseWeatherRisk    Cause = "WEATHER_RISK"
	CauseAirspaceConflict Cause = "AIRSPACE_CONFLICT"
	CauseSafetyHold     Cause = "SAFETY_HOLD"
	CauseHumanTakeover  Cause = "HUMAN_TAKEOVER"
)

type Action string

const (
	ActionEscalate     Action = "ESCALATE"
	ActionPause        Action = "PAUSE"
	ActionReturnHome   Action = "RETURN_HOME"
	ActionLandApproved Action = "LAND_AT_APPROVED_SITE"
	ActionBlockAutonomy Action = "BLOCK_AUTONOMY"
)

type Input struct {
	Cause              Cause
	BatteryPercent     float64
	ApprovedReturnPath bool
	ApprovedLandingSite bool
	HumanAvailable     bool
	Now                time.Time
}

type Result struct {
	Action Action
	Reason string
}

func Select(in Input) (Result, error) {
	if in.Now.IsZero() || in.BatteryPercent < 0 || in.BatteryPercent > 100 {
		return Result{}, errors.New("invalid fallback input")
	}

	switch in.Cause {
	case CauseHumanTakeover:
		return Result{Action: ActionBlockAutonomy, Reason: "human takeover has precedence"}, nil
	case CauseSafetyHold:
		return Result{Action: ActionBlockAutonomy, Reason: "safety authority holds execution"}, nil
	case CauseAirspaceConflict:
		return Result{Action: ActionPause, Reason: "conflict requires safety-approved resolution"}, nil
	case CauseLowBattery:
		if in.ApprovedReturnPath {
			return Result{Action: ActionReturnHome, Reason: "approved return path available"}, nil
		}
		if in.ApprovedLandingSite {
			return Result{Action: ActionLandApproved, Reason: "approved landing site available"}, nil
		}
		return Result{Action: ActionEscalate, Reason: "no validated recovery path"}, nil
	case CauseStaleTelemetry, CausePlannerFailure, CauseWeatherRisk:
		if in.HumanAvailable {
			return Result{Action: ActionEscalate, Reason: "uncertainty requires supervisor"}, nil
		}
		return Result{Action: ActionPause, Reason: "uncertainty requires conservative hold"}, nil
	default:
		return Result{}, errors.New("unknown fallback cause")
	}
}