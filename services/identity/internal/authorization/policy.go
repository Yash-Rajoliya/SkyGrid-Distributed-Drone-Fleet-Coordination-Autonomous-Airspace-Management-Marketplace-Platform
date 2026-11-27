package authorization

import (
	"errors"
	"strings"
)

type Decision string

const (
	DecisionAllow Decision = "allow"
	DecisionDeny  Decision = "deny"
)

type Request struct {
	Subject      Subject
	Resource     Resource
	ResourceName string
	Action       string
	RegionID     string
	RequestTenant string
}

type PolicyEngine struct {
	rbac *RBAC
	abac *ABAC
}

func NewPolicyEngine() *PolicyEngine {
	return &PolicyEngine{
		rbac: NewRBAC(),
		abac: NewABAC(),
	}
}

func (p *PolicyEngine) Evaluate(req Request) (Decision, error) {
	if p == nil || p.rbac == nil || p.abac == nil {
		return DecisionDeny, errors.New("policy engine is not initialized")
	}

	resourceName := strings.TrimSpace(req.ResourceName)
	if resourceName == "" {
		resourceName = strings.TrimSpace(req.Resource.Type)
	}

	action := strings.TrimSpace(req.Action)
	if action == "" {
		return DecisionDeny, errors.New("action is required")
	}

	if err := p.rbac.Authorize(
		req.Subject.Roles,
		resourceName,
		action,
	); err != nil {
		return DecisionDeny, err
	}

	requestTenant := strings.TrimSpace(req.RequestTenant)
	if requestTenant == "" {
		requestTenant = strings.TrimSpace(req.Subject.TenantID)
	}

	regionID := strings.TrimSpace(req.RegionID)
	if regionID == "" {
		regionID = strings.TrimSpace(req.Resource.RegionID)
	}

	if err := p.abac.Evaluate(
		req.Subject,
		req.Resource,
		Environment{
			RegionID:      regionID,
			RequestTenant: requestTenant,
			Authenticated: true,
		},
	); err != nil {
		return DecisionDeny, err
	}

	return DecisionAllow, nil
}