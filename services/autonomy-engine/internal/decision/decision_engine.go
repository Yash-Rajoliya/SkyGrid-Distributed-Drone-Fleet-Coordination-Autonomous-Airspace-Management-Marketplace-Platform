package decision

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/policies"
)

type Kind string

const (
	DecisionContinue   Kind = "CONTINUE"
	DecisionReplan     Kind = "REPLAN"
	DecisionPause      Kind = "PAUSE"
	DecisionReturnHome Kind = "RETURN_HOME"
	DecisionLand       Kind = "LAND_AT_APPROVED_SITE"
	DecisionEscalate   Kind = "ESCALATE_TO_HUMAN"
)

type Proposal struct {
	Kind         Kind
	Reason       string
	TargetID     string
	Confidence   Confidence
	ModelID      string
	ModelVersion string
}

type Decision struct {
	ID                       string
	TenantID                 string
	RegionID                 string
	MissionID                string
	DroneID                  string
	Kind                     Kind
	Reason                   string
	TargetID                 string
	Confidence               float64
	ModelID                  string
	ModelVersion             string
	PolicyVersion            string
	CreatedAt                time.Time
	RequiresHumanApproval    bool
	RequiresSafetyValidation bool
}

type Planner interface {
	Propose(ctx context.Context, mission MissionContext) (Proposal, error)
}

type PolicyEvaluator interface {
	Evaluate(ctx context.Context, mission MissionContext, proposal Proposal) (policies.Result, error)
}

type Engine struct {
	planner  Planner
	policies PolicyEvaluator
	now      func() time.Time
}

func NewEngine(planner Planner, evaluator PolicyEvaluator) *Engine {
	return &Engine{planner: planner, policies: evaluator, now: time.Now}
}

func (e *Engine) Decide(
	ctx context.Context,
	mission MissionContext,
) (Decision, error) {
	if ctx == nil {
		return Decision{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return Decision{}, err
	}
	if e == nil || e.planner == nil || e.policies == nil {
		return Decision{}, errors.New("planner and policy evaluator are required")
	}

	nowFn := e.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	if err := mission.Validate(now, 5*time.Second, 60*time.Second); err != nil {
		return Decision{}, fmt.Errorf("mission context rejected: %w", err)
	}

	// Never let the planner initiate commands when control is held by a
	// human or the deterministic safety system has suspended execution.
	if mission.HumanTakeover || mission.SafetyHold {
		return Decision{}, errors.New("autonomy blocked by takeover or safety hold")
	}
	if mission.Mode == ModeHumanControlled {
		return Decision{}, errors.New("human-controlled missions cannot receive autonomous commands")
	}

	proposal, err := e.planner.Propose(ctx, mission)
	if err != nil {
		if mission.EscalationLimitReached() {
			return e.deterministicFallback(mission, now, "planner failed after escalation limit reached", "fallback-policy"), nil
		}
		return Decision{}, fmt.Errorf("planner failed: %w", err)
	}
	if strings.TrimSpace(proposal.Reason) == "" ||
		strings.TrimSpace(proposal.ModelID) == "" ||
		strings.TrimSpace(proposal.ModelVersion) == "" {
		return Decision{}, errors.New("planner proposal lacks required provenance")
	}

	confidence, err := proposal.Confidence.Aggregate()
	if err != nil {
		return Decision{}, err
	}

	policyResult, err := e.policies.Evaluate(ctx, mission, proposal)
	if err != nil {
		return Decision{}, fmt.Errorf("policy evaluation failed: %w", err)
	}
	if !policyResult.Allowed {
		if mission.Mode == ModeFullyAutonomous && !mission.EscalationLimitReached() {
			return e.deterministicFallback(mission, now, "policy rejected proposal: "+policyResult.Reason, policyResult.PolicyVersion), nil
		}
		return Decision{}, fmt.Errorf("proposal rejected by policy: %s", policyResult.Reason)
	}

	threshold := DefaultSemiAutonomousConfidenceThreshold
	if mission.Mode == ModeFullyAutonomous {
		threshold = DefaultFullyAutonomousConfidenceThreshold
	}

	kind := proposal.Kind
	reason := proposal.Reason
	requiresApproval := mission.Mode == ModeSemiAutonomous || confidence < threshold

	if confidence < threshold {
		if kind == DecisionContinue || kind == DecisionReplan {
			if mission.EscalationLimitReached() {
				kind = DecisionReturnHome
				reason = "confidence below threshold and escalation limit reached; returning home"
				requiresApproval = false
			} else {
				kind = DecisionEscalate
				reason = "confidence below threshold; escalating to human operator"
				requiresApproval = true
			}
		}
	}

	if kind == DecisionEscalate && mission.EscalationLimitReached() {
		kind = DecisionReturnHome
		reason = "escalation loop prevented; falling back to return home"
		requiresApproval = false
	}

	return Decision{
		ID:                       uuid.NewString(),
		TenantID:                 mission.TenantID,
		RegionID:                 mission.RegionID,
		MissionID:                mission.MissionID,
		DroneID:                  mission.DroneID,
		Kind:                     kind,
		Reason:                   reason,
		TargetID:                 proposal.TargetID,
		Confidence:               confidence,
		ModelID:                  proposal.ModelID,
		ModelVersion:             proposal.ModelVersion,
		PolicyVersion:            policyResult.PolicyVersion,
		CreatedAt:                now,
		RequiresHumanApproval:    requiresApproval,
		RequiresSafetyValidation: true,
	}, nil
}

func (e *Engine) deterministicFallback(
	mission MissionContext,
	now time.Time,
	reason string,
	policyVersion string,
) Decision {
	kind := DecisionReturnHome
	if !mission.AirspaceReserved || !mission.GeofenceClear {
		kind = DecisionLand
	}

	return Decision{
		ID:                       uuid.NewString(),
		TenantID:                 mission.TenantID,
		RegionID:                 mission.RegionID,
		MissionID:                mission.MissionID,
		DroneID:                  mission.DroneID,
		Kind:                     kind,
		Reason:                   reason,
		Confidence:               0,
		ModelID:                  "deterministic-fallback",
		ModelVersion:             "v1",
		PolicyVersion:            policyVersion,
		CreatedAt:                now,
		RequiresHumanApproval:    false,
		RequiresSafetyValidation: true,
	}
}