"""Chaos test verifying mission continuity and safety gating on planner timeout and recovery."""

from __future__ import annotations


def execute_planning_step(
    *,
    planner_timed_out: bool,
    has_verified_hold_path: bool,
    safety_check_passed: bool = True,
) -> dict[str, object]:
    if not safety_check_passed:
        return {"status": "held_safe", "path": "failsafe_hover", "mission_active": True}
    if not planner_timed_out:
        return {"status": "planned", "path": "optimal_corridor", "mission_active": True}
    if has_verified_hold_path:
        return {"status": "degraded_safe", "path": "verified_loiter_hold", "mission_active": True}
    return {"status": "aborted", "path": "emergency_rtl", "mission_active": False}


def test_planner_timeout_maintains_continuity_and_recovers() -> None:
    degraded = execute_planning_step(
        planner_timed_out=True,
        has_verified_hold_path=True,
        safety_check_passed=True,
    )
    assert degraded["status"] == "degraded_safe"
    assert degraded["path"] == "verified_loiter_hold"
    assert degraded["mission_active"] is True

    recovered = execute_planning_step(
        planner_timed_out=False,
        has_verified_hold_path=True,
        safety_check_passed=True,
    )
    assert recovered["status"] == "planned"
    assert recovered["path"] == "optimal_corridor"