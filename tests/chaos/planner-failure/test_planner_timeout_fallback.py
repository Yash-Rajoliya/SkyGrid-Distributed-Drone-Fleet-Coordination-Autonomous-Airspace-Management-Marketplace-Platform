"""Chaos test verifying mission fallback when the route planner service times out."""

from __future__ import annotations


def execute_planning_step(*, planner_timed_out: bool, has_verified_hold_path: bool) -> dict[str, object]:
    if not planner_timed_out:
        return {"status": "planned", "path": "optimal_corridor"}
    if has_verified_hold_path:
        return {"status": "degraded_safe", "path": "verified_loiter_hold"}
    return {"status": "aborted", "path": "emergency_rtl"}


def test_planner_timeout_falls_back_to_verified_hold() -> None:
    res = execute_planning_step(planner_timed_out=True, has_verified_hold_path=True)
    assert res["status"] == "degraded_safe"
    assert res["path"] == "verified_loiter_hold"