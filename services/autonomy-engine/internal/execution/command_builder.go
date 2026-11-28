package execution

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/decision"
)

type CommandKind string

const (
	CommandContinue   CommandKind = "CONTINUE"
	CommandReplan     CommandKind = "REPLAN"
	CommandPause      CommandKind = "PAUSE"
	CommandReturnHome CommandKind = "RETURN_HOME"
	CommandLand       CommandKind = "LAND_AT_APPROVED_SITE"
)

type ProposedCommand struct {
	ID           string
	TenantID     string
	RegionID     string
	MissionID    string
	DroneID      string
	Kind         CommandKind
	Reason       string
	Sequence     uint64
	CreatedAt    time.Time
	ExpiresAt    time.Time
	DecisionID   string
	ModelID      string
	ModelVersion string
}

type BuildInput struct {
	Decision      decision.Decision
	Sequence      uint64
	TTL           time.Duration
	HumanTakeover bool
	SafetyHold    bool
	LeaseToken    uint64
	Now           time.Time
}

func BuildCommand(in BuildInput) (ProposedCommand, error) {
	d := in.Decision

	if strings.TrimSpace(d.ID) == "" ||
		strings.TrimSpace(d.TenantID) == "" ||
		strings.TrimSpace(d.RegionID) == "" ||
		strings.TrimSpace(d.MissionID) == "" ||
		strings.TrimSpace(d.DroneID) == "" {
		return ProposedCommand{}, errors.New("decision identity fields are required")
	}
	if in.Sequence == 0 || in.LeaseToken == 0 {
		return ProposedCommand{}, errors.New("sequence and lease token are required")
	}
	if in.TTL <= 0 || in.TTL > 30*time.Second {
		return ProposedCommand{}, errors.New("command TTL must be in (0,30s]")
	}
	if in.HumanTakeover || in.SafetyHold {
		return ProposedCommand{}, errors.New("command creation blocked by takeover or safety hold")
	}
	if !d.RequiresSafetyValidation {
		return ProposedCommand{}, errors.New("decision is missing mandatory safety-validation requirement")
	}
	if d.RequiresHumanApproval {
		return ProposedCommand{}, errors.New("decision requires human approval before command creation")
	}

	var kind CommandKind
	switch d.Kind {
	case decision.DecisionContinue:
		kind = CommandContinue
	case decision.DecisionReplan:
		kind = CommandReplan
	case decision.DecisionPause:
		kind = CommandPause
	case decision.DecisionReturnHome:
		kind = CommandReturnHome
	case decision.DecisionLand:
		kind = CommandLand
	default:
		return ProposedCommand{}, fmt.Errorf("decision %q cannot create an execution command", d.Kind)
	}

	now := in.Now.UTC()
	if now.IsZero() {
		return ProposedCommand{}, errors.New("current time is required")
	}

	return ProposedCommand{
		ID:           uuid.NewString(),
		TenantID:     d.TenantID,
		RegionID:     d.RegionID,
		MissionID:    d.MissionID,
		DroneID:      d.DroneID,
		Kind:         kind,
		Reason:       d.Reason,
		Sequence:     in.Sequence,
		CreatedAt:    now,
		ExpiresAt:    now.Add(in.TTL),
		DecisionID:   d.ID,
		ModelID:      d.ModelID,
		ModelVersion: d.ModelVersion,
	}, nil
}