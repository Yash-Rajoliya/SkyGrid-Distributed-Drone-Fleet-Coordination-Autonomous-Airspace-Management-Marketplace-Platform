package authorization

import (
	"errors"
	"fmt"
	"strings"
)

type Subject struct {
	ID       string
	TenantID string
	Roles    []string
}

type Resource struct {
	Type     string
	ID       string
	TenantID string
	RegionID string
	FleetID  string
}

type Environment struct {
	RegionID       string
	RequestTenant  string
	Authenticated  bool
}

type ABAC struct{}

func NewABAC() *ABAC {
	return &ABAC{}
}

func (a *ABAC) Evaluate(
	subject Subject,
	resource Resource,
	env Environment,
) error {
	if strings.TrimSpace(subject.ID) == "" {
		return errors.New("subject id is required")
	}

	if strings.TrimSpace(subject.TenantID) == "" {
		return errors.New("subject tenant id is required")
	}

	if !env.Authenticated {
		return errors.New("subject is not authenticated")
	}

	if env.RequestTenant != "" &&
		env.RequestTenant != subject.TenantID {
		return errors.New("request tenant does not match subject tenant")
	}

	if resource.TenantID != "" &&
		resource.TenantID != subject.TenantID &&
		!containsRole(subject.Roles, string(RolePlatformAdmin)) {
		return fmt.Errorf(
			"tenant boundary violation: subject=%s resource=%s",
			subject.TenantID,
			resource.TenantID,
		)
	}

	if resource.RegionID != "" &&
		env.RegionID != "" &&
		resource.RegionID != env.RegionID &&
		!containsRole(subject.Roles, string(RolePlatformAdmin)) &&
		!containsRole(subject.Roles, string(RoleRegulator)) {
		return errors.New("regional access boundary violation")
	}

	return nil
}

func containsRole(roles []string, expected string) bool {
	for _, role := range roles {
		if strings.EqualFold(role, expected) {
			return true
		}
	}

	return false
}