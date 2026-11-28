package supervisor

import (
	"errors"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/approval"
	signing "github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/command-signing"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/emergency"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/escalation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/takeover"
)

type Controller struct {
	takeovers *takeover.Manager
	policy    *escalation.Policy
	approvals *approval.Workflow
	emergency *emergency.Handler
	signer    *signing.Signer
}

func NewController(
	takeovers *takeover.Manager,
	policy *escalation.Policy,
	approvals *approval.Workflow,
	emg *emergency.Handler,
	signer *signing.Signer,
) *Controller {
	return &Controller{
		takeovers: takeovers,
		policy:    policy,
		approvals: approvals,
		emergency: emg,
		signer:    signer,
	}
}

type EscalateAndTakeoverInput struct {
	SessionID    string
	TenantID     string
	RegionID     string
	DroneID      string
	MissionID    string
	OperatorID   string
	SignalCode   string
	Severity     int
	Reason       string
	FencingToken uint64
	Now          time.Time
}

type EscalateAndTakeoverOutput struct {
	Escalation escalation.Decision
	Session    takeover.Session
}

func (c *Controller) EscalateAndAcquireTakeover(in EscalateAndTakeoverInput) (EscalateAndTakeoverOutput, error) {
	if c == nil || c.policy == nil || c.takeovers == nil {
		return EscalateAndTakeoverOutput{}, errors.New("supervisor policy and takeover manager are required")
	}
	if in.Now.IsZero() {
		in.Now = time.Now().UTC()
	}

	dec, err := c.policy.Evaluate(escalation.Trigger{
		TenantID:   in.TenantID,
		RegionID:   in.RegionID,
		DroneID:    in.DroneID,
		MissionID:  in.MissionID,
		SignalCode: in.SignalCode,
		Severity:   in.Severity,
		OccurredAt: in.Now,
	}, in.Now)
	if err != nil {
		return EscalateAndTakeoverOutput{}, err
	}

	sess, err := c.takeovers.Acquire(
		in.SessionID,
		in.TenantID,
		in.RegionID,
		in.DroneID,
		in.OperatorID,
		in.Reason,
		in.FencingToken,
		in.Now,
		0,
	)
	if err != nil {
		return EscalateAndTakeoverOutput{}, err
	}

	return EscalateAndTakeoverOutput{
		Escalation: dec,
		Session:    sess,
	}, nil
}

type EmergencyDispatchInput struct {
	IncidentID   string
	CommandID    string
	TenantID     string
	RegionID     string
	DroneID      string
	OperatorID   string
	Roles        []string
	Reason       string
	CommandKind  string
	FencingToken uint64
	Now          time.Time
}

type EmergencyDispatchOutput struct {
	Incident emergency.Incident
	Approval approval.Request
	Command  signing.SignedCommand
}

func (c *Controller) DispatchEmergencyOverride(in EmergencyDispatchInput) (EmergencyDispatchOutput, error) {
	if c == nil || c.emergency == nil || c.approvals == nil || c.signer == nil {
		return EmergencyDispatchOutput{}, errors.New("supervisor emergency, approval, and signing components are required")
	}
	if in.Now.IsZero() {
		in.Now = time.Now().UTC()
	}

	inc, err := c.emergency.ActivateAndApprove(
		in.IncidentID,
		in.TenantID,
		in.RegionID,
		in.DroneID,
		in.Reason,
		in.CommandKind,
		in.OperatorID,
		in.Roles,
		in.FencingToken,
		in.Now,
	)
	if err != nil {
		return EmergencyDispatchOutput{}, err
	}

	reqID := strings.TrimSpace(in.IncidentID) + "-approval"
	req, err := c.approvals.CreateRequest(
		reqID,
		in.TenantID,
		in.RegionID,
		in.DroneID,
		inc.CommandKind,
		in.OperatorID,
		true,
		in.Now,
		30*time.Second,
	)
	if err != nil {
		return EmergencyDispatchOutput{}, err
	}
	approvedReq, err := c.approvals.Decide(req.RequestID, true, in.OperatorID, "emergency override auto-approved", in.Now)
	if err != nil {
		return EmergencyDispatchOutput{}, err
	}

	signedCmd, err := c.signer.Sign(signing.CommandPayload{
		CommandID:    in.CommandID,
		TenantID:     in.TenantID,
		RegionID:     in.RegionID,
		DroneID:      in.DroneID,
		OperatorID:   in.OperatorID,
		Kind:         inc.CommandKind,
		FencingToken: in.FencingToken,
		Emergency:    true,
		IssuedAt:     in.Now,
	})
	if err != nil {
		return EmergencyDispatchOutput{}, err
	}

	return EmergencyDispatchOutput{
		Incident: inc,
		Approval: approvedReq,
		Command:  signedCmd,
	}, nil
}