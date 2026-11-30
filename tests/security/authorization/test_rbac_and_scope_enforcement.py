"""Security tests for RBAC, privilege escalation prevention, and regional scope checks."""

from __future__ import annotations


ROLE_PERMISSIONS: dict[str, set[str]] = {
    "viewer": {"mission:read", "telemetry:read"},
    "operator": {"mission:read", "mission:write", "telemetry:read", "command:dispatch"},
    "safety_officer": {"mission:read", "safety:override", "command:emergency_stop"},
    "admin": {"mission:read", "mission:write", "telemetry:read", "command:dispatch", "role:assign"},
}


def is_authorized(
    role: str,
    permission: str,
    *,
    actor_region: str,
    target_region: str,
    requested_role: str | None = None,
) -> bool:
    if actor_region != target_region:
        return False
    if permission == "role:assign" and requested_role is not None:
        if role != "admin" or requested_role == "admin":
            return False
    return permission in ROLE_PERMISSIONS.get(role, set())


def test_rbac_privilege_escalation_and_cross_region_denial() -> None:
    assert is_authorized("operator", "command:dispatch", actor_region="ap-south-1", target_region="ap-south-1") is True
    assert is_authorized("viewer", "command:dispatch", actor_region="ap-south-1", target_region="ap-south-1") is False
    assert is_authorized("operator", "command:dispatch", actor_region="ap-south-1", target_region="ap-west-1") is False
    assert (
        is_authorized(
            "operator",
            "role:assign",
            actor_region="ap-south-1",
            target_region="ap-south-1",
            requested_role="safety_officer",
        )
        is False
    )
    assert (
        is_authorized(
            "admin",
            "role:assign",
            actor_region="ap-south-1",
            target_region="ap-south-1",
            requested_role="admin",
        )
        is False
    )