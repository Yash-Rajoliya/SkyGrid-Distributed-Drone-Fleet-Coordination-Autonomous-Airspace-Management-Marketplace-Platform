package tests

import (
	"errors"
	"testing"

	"drone-fleet-platform/services/identity/internal/auth"
	"drone-fleet-platform/services/identity/internal/authorization"
)

func TestRBACFleetOperator(t *testing.T) {
	rbac := authorization.NewRBAC()

	if err := rbac.Authorize(
		[]string{"fleet_operator"},
		"mission",
		"read",
	); err != nil {
		t.Fatalf("expected mission read to be allowed: %v", err)
	}

	if err := rbac.Authorize(
		[]string{"fleet_operator"},
		"policy",
		"write",
	); err == nil {
		t.Fatal("expected policy write to be denied")
	}
}

func TestABACTenantIsolation(t *testing.T) {
	abac := authorization.NewABAC()

	err := abac.Evaluate(
		authorization.Subject{
			ID:       "user-1",
			TenantID: "tenant-a",
			Roles:    []string{"fleet_operator"},
		},
		authorization.Resource{
			Type:     "fleet",
			ID:       "fleet-2",
			TenantID: "tenant-b",
		},
		authorization.Environment{
			RequestTenant: "tenant-a",
			Authenticated: true,
		},
	)

	if err == nil {
		t.Fatal("expected cross-tenant access to be denied")
	}
}

func TestABACPlatformAdminCrossTenant(t *testing.T) {
	abac := authorization.NewABAC()

	err := abac.Evaluate(
		authorization.Subject{
			ID:       "admin",
			TenantID: "platform",
			Roles:    []string{"platform_admin"},
		},
		authorization.Resource{
			Type:     "fleet",
			ID:       "fleet-2",
			TenantID: "tenant-b",
		},
		authorization.Environment{
			Authenticated: true,
		},
	)

	if err != nil {
		t.Fatalf("expected platform admin to be allowed: %v", err)
	}
}

func TestMFARejectsInvalidCode(t *testing.T) {
	service := auth.NewMFAService("Drone Fleet Platform")

	key, err := service.GenerateSecret("operator@example.invalid")
	if err != nil {
		t.Fatalf("generate MFA secret: %v", err)
	}

	if service.Validate(key.Secret(), "000000") {
		t.Fatal("expected invalid MFA code to be rejected")
	}
}

func TestMFARetryLockoutEdgeCases(t *testing.T) {
	service := auth.NewMFAService("Drone Fleet Platform")

	key, err := service.GenerateSecret("retry-user@example.invalid")
	if err != nil {
		t.Fatalf("generate MFA secret: %v", err)
	}

	for i := 0; i < 5; i++ {
		ok, err := service.ValidateWithIdentity("retry-user", key.Secret(), "123456")
		if ok || err == nil {
			t.Fatalf("attempt %d: expected failure", i+1)
		}
	}

	_, err = service.ValidateWithIdentity("retry-user", key.Secret(), "123456")
	if !errors.Is(err, auth.ErrMFALockedOut) {
		t.Fatalf("expected ErrMFALockedOut after repeated failures, got %v", err)
	}
}

func TestValidateRedirectURLRejectsMismatch(t *testing.T) {
	if err := auth.ValidateRedirectURL(
		"https://app.example.com/callback",
		"https://evil.example.com/callback",
	); !errors.Is(err, auth.ErrInvalidOAuthState) {
		t.Fatalf("expected ErrInvalidOAuthState for mismatched host, got %v", err)
	}
}

func TestPolicyEngine(t *testing.T) {
	engine := authorization.NewPolicyEngine()

	decision, err := engine.Evaluate(
		authorization.Request{
			Subject: authorization.Subject{
				ID:       "user-1",
				TenantID: "tenant-a",
				Roles:    []string{"fleet_operator"},
			},
			Resource: authorization.Resource{
				Type:     "fleet",
				ID:       "fleet-1",
				TenantID: "tenant-a",
			},
			ResourceName: "fleet",
			Action:       "read",
			RegionID:     "ap-south-1",
		},
	)

	if err != nil {
		t.Fatalf("unexpected authorization error: %v", err)
	}

	if decision != authorization.DecisionAllow {
		t.Fatalf("expected allow, got %s", decision)
	}
}