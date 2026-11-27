package authorization

import (
	"errors"
	"strings"
)

type Role string

const (
	RolePlatformAdmin  Role = "platform_admin"
	RoleTenantAdmin    Role = "tenant_admin"
	RoleFleetOperator  Role = "fleet_operator"
	RolePilot          Role = "pilot"
	RoleMissionManager Role = "mission_manager"
	RoleSafetyOperator Role = "safety_operator"
	RoleRegulator      Role = "regulator"
	RoleMarketplace    Role = "marketplace_admin"
)

type RBAC struct {
	rolePermissions map[Role]map[string]struct{}
}

func NewRBAC() *RBAC {
	return &RBAC{
		rolePermissions: map[Role]map[string]struct{}{
			RolePlatformAdmin: permissions(
				"*:*",
			),
			RoleTenantAdmin: permissions(
				"fleet:read",
				"fleet:write",
				"drone:read",
				"drone:write",
				"mission:read",
				"mission:write",
				"airspace:read",
				"marketplace:read",
				"marketplace:write",
				"policy:read",
			),
			RoleFleetOperator: permissions(
				"fleet:read",
				"drone:read",
				"drone:write",
				"mission:read",
				"mission:write",
				"telemetry:read",
			),
			RolePilot: permissions(
				"drone:read",
				"mission:read",
				"mission:control",
				"telemetry:read",
			),
			RoleMissionManager: permissions(
				"mission:read",
				"mission:write",
				"fleet:read",
				"drone:read",
				"airspace:read",
				"telemetry:read",
			),
			RoleSafetyOperator: permissions(
				"drone:read",
				"mission:read",
				"mission:control",
				"airspace:read",
				"telemetry:read",
				"safety:control",
			),
			RoleRegulator: permissions(
				"airspace:read",
				"drone:read",
				"mission:read",
				"telemetry:read",
				"audit:read",
			),
			RoleMarketplace: permissions(
				"marketplace:read",
				"marketplace:write",
				"fleet:read",
				"drone:read",
			),
		},
	}
}

func (r *RBAC) Authorize(
	roles []string,
	resource string,
	action string,
) error {
	if r == nil {
		return errors.New("rbac is nil")
	}

	resource = strings.ToLower(strings.TrimSpace(resource))
	action = strings.ToLower(strings.TrimSpace(action))

	if resource == "" || action == "" {
		return errors.New("resource and action are required")
	}

	required := resource + ":" + action

	for _, rawRole := range roles {
		role := Role(strings.ToLower(strings.TrimSpace(rawRole)))

		perms, exists := r.rolePermissions[role]
		if !exists {
			continue
		}

		if _, ok := perms["*:*"]; ok {
			return nil
		}

		if _, ok := perms[required]; ok {
			return nil
		}
	}

	return errors.New("permission denied")
}

func permissions(values ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))

	for _, value := range values {
		result[strings.ToLower(strings.TrimSpace(value))] = struct{}{}
	}

	return result
}