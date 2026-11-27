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
	Subject   Subject
	Resource  Resource
	ResourceName string
	Action    string
	RegionID  string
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

	if strings.TrimSpace(req.Action) == "" {
		return DecisionDeny, errors.New("action is required")
	}

	if err := p.rbac.Authorize(
		req.Subject.Roles,
		req.ResourceName,
		req.Action,
	); err != nil {
		return DecisionDeny, err
	}

	if err := p.abac.Evaluate(
		req.Subject,
		req.Resource,
		Environment{
			RegionID:      req.RegionID,
			RequestTenant: req.Subject.TenantID,
			Authenticated: true,
		},
	); err != nil {
		return DecisionDeny, err
	}

	return DecisionAllow, nil
}