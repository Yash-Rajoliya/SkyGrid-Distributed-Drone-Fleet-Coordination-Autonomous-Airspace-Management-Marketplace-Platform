package decision

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/autonomy-engine/internal/policies"
)

type Kind string

const (
	DecisionContinue    Kind = "CONTINUE"
	DecisionReplan      Kind = "REPLAN"
	DecisionPause       Kind = "PAUSE"
	DecisionReturnHome  Kind = "RETURN_HOME"
	DecisionLand        Kind = "LAND_AT_APPROVED_SITE"
	DecisionEscalate    Kind = "ESCALATE_TO_HUMAN"
)

type Proposal struct {
	Kind        Kind
	Reason      string
	TargetID    string
	Confidence  Confidence
	ModelID     string
	ModelVersion string
}

type Decision struct {
	ID          string
	TenantID    string
	RegionID    string
	MissionID   string
	DroneID     string
	Kind        Kind
	Reason      string
	TargetID    string
	Confidence  float64
	ModelID     string
	ModelVersion string
	PolicyVersion string
	CreatedAt   time.Time
	RequiresHumanApproval bool
	RequiresSafetyValidation bool
}

type Planner interface {
	Propose(ctx context.Context, mission MissionContext) (Proposal, error)
}

type PolicyEvaluator interface {
	Evaluate(ctx context.Context, mission MissionContext, proposal Proposal) (policies.Result, error)
}

type Engine struct {
	planner Planner
	policies PolicyEvaluator
	now     func() time.Time
}

func NewEngine(planner Planner, evaluator PolicyEvaluator) *Engine {
	return &Engine{planner: planner, policies: evaluator, now: time.Now}
}

func (e *Engine) Decide(
	ctx context.Context,
	mission MissionContext,
) (Decision, error) {
	if e.planner == nil || e.policies == nil {
		return Decision{}, errors.New("planner and policy evaluator are required")
	}

	now := e.now().UTC()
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
		return Decision{}, fmt.Errorf("planner failed: %w", err)
	}
	if proposal.Reason == "" || proposal.ModelID == "" || proposal.ModelVersion == "" {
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
		return Decision{}, fmt.Errorf("proposal rejected by policy: %s", policyResult.Reason)
	}

	requiresApproval := mission.Mode == ModeSemiAutonomous || confidence < 0.8
	if mission.Mode == ModeFullyAutonomous && confidence < 0.9 {
		requiresApproval = true
	}

	return Decision{
		ID:                        uuid.NewString(),
		TenantID:                  mission.TenantID,
		RegionID:                  mission.RegionID,
		MissionID:                 mission.MissionID,
		DroneID:                   mission.DroneID,
		Kind:                      proposal.Kind,
		Reason:                    proposal.Reason,
		TargetID:                  proposal.TargetID,
		Confidence:                confidence,
		ModelID:                   proposal.ModelID,
		ModelVersion:              proposal.ModelVersion,
		PolicyVersion:             policyResult.PolicyVersion,
		CreatedAt:                 now,
		RequiresHumanApproval:     requiresApproval,
		RequiresSafetyValidation: true,
	}, nil
}