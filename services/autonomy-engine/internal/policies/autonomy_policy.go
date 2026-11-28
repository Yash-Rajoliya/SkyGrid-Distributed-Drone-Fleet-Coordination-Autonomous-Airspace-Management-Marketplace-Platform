package policies

import (
	"context"
	"errors"
	"strings"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/decision"
)

type Result struct {
	Allowed       bool
	Reason        string
	PolicyVersion string
}

type AutonomyPolicy struct {
	Version                     string
	AllowSemiAutonomous         bool
	AllowFullyAutonomous        bool
	MinimumBatteryPercent       float64
	RequireHealthyCommunication bool
}

func (p AutonomyPolicy) Evaluate(
	_ context.Context,
	mission decision.MissionContext,
	proposal decision.Proposal,
) (Result, error) {
	if strings.TrimSpace(p.Version) == "" {
		return Result{}, errors.New("policy version is required")
	}

	deny := func(reason string) (Result, error) {
		return Result{Allowed: false, Reason: reason, PolicyVersion: p.Version}, nil
	}

	if mission.HumanTakeover {
		return deny("human takeover is active")
	}
	if mission.SafetyHold {
		return deny("safety hold is active")
	}
	if !mission.GeofenceClear {
		return deny("geofence status is not clear")
	}
	if !mission.AirspaceReserved {
		return deny("required airspace is not reserved")
	}
	if mission.BatteryPercent < p.MinimumBatteryPercent {
		return deny("battery below autonomy policy minimum")
	}
	if p.RequireHealthyCommunication && !mission.CommunicationHealthy {
		return deny("communication health requirement not met")
	}

	switch mission.Mode {
	case decision.ModeHumanControlled:
		return deny("human-controlled mode prohibits autonomy commands")
	case decision.ModeSemiAutonomous:
		if !p.AllowSemiAutonomous {
			return deny("semi-autonomous mode disabled by policy")
		}
		if proposal.Kind == decision.DecisionContinue || proposal.Kind == decision.DecisionReplan {
			return deny("semi-autonomous mode requires human approval for continue/replan")
		}
	case decision.ModeFullyAutonomous:
		if !p.AllowFullyAutonomous {
			return deny("fully autonomous mode disabled by policy")
		}
	default:
		return deny("unsupported mission mode")
	}

	switch proposal.Kind {
	case decision.DecisionContinue, decision.DecisionReplan,
		decision.DecisionPause, decision.DecisionReturnHome,
		decision.DecisionLand, decision.DecisionEscalate:
	default:
		return deny("unsupported decision kind")
	}

	return Result{
		Allowed: true, Reason: "policy checks passed", PolicyVersion: p.Version,
	}, nil
}