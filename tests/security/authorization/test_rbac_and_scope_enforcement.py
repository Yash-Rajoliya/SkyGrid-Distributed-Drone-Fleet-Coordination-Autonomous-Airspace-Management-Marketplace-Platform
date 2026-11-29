"""Security tests for role-based access control and regional authorization scopes."""

from __future__ import annotations


ROLE_PERMISSIONS: dict[str, set[str]] = {
    "viewer": {"mission:read", "telemetry:read"},
    "operator": {"mission:read", "mission:write", "telemetry:read", "command:dispatch"},
    "safety_officer": {"mission:read", "safety:override", "command:emergency_stop"},
}


def is_authorized(role: str, permission: str, *, actor_region: str, target_region: str) -> bool:
    if actor_region != target_region:
        return False
    return permission in ROLE_PERMISSIONS.get(role, set())


def test_rbac_and_cross_region_denial() -> None:
    assert is_authorized("operator", "command:dispatch", actor_region="ap-south-1", target_region="ap-south-1") is True
    assert is_authorized("viewer", "command:dispatch", actor_region="ap-south-1", target_region="ap-south-1") is False
    assert is_authorized("operator", "command:dispatch", actor_region="ap-south-1", target_region="ap-west-1") is False