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
	RegionID      string
	RequestTenant string
	Authenticated bool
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
	subjectID := strings.TrimSpace(subject.ID)
	if subjectID == "" {
		return errors.New("subject id is required")
	}

	subjectTenant := strings.TrimSpace(subject.TenantID)
	if subjectTenant == "" {
		return errors.New("subject tenant id is required")
	}

	if !env.Authenticated {
		return errors.New("subject is not authenticated")
	}

	isPlatformAdmin := containsRole(subject.Roles, string(RolePlatformAdmin))
	isRegulator := containsRole(subject.Roles, string(RoleRegulator))

	requestTenant := strings.TrimSpace(env.RequestTenant)
	if requestTenant != "" &&
		requestTenant != subjectTenant &&
		!isPlatformAdmin {
		return errors.New("request tenant does not match subject tenant")
	}

	resourceTenant := strings.TrimSpace(resource.TenantID)
	if resourceTenant != "" &&
		resourceTenant != subjectTenant &&
		!isPlatformAdmin {
		return fmt.Errorf(
			"tenant boundary violation: subject=%s resource=%s",
			subjectTenant,
			resourceTenant,
		)
	}

	if requestTenant != "" &&
		resourceTenant != "" &&
		requestTenant != resourceTenant &&
		!isPlatformAdmin {
		return fmt.Errorf(
			"request tenant mismatch with resource tenant: request=%s resource=%s",
			requestTenant,
			resourceTenant,
		)
	}

	resourceRegion := strings.TrimSpace(resource.RegionID)
	envRegion := strings.TrimSpace(env.RegionID)
	if resourceRegion != "" &&
		envRegion != "" &&
		!strings.EqualFold(resourceRegion, envRegion) &&
		!isPlatformAdmin &&
		!isRegulator {
		return errors.New("regional access boundary violation")
	}

	return nil
}

func containsRole(roles []string, expected string) bool {
	expected = strings.TrimSpace(expected)
	for _, role := range roles {
		if strings.EqualFold(strings.TrimSpace(role), expected) {
			return true
		}
	}

	return false
}