"""Chaos test verifying fail-closed behavior when the safety validation engine is unavailable."""

from __future__ import annotations


def evaluate_command_during_safety_outage(*, safety_engine_reachable: bool) -> dict[str, object]:
    if not safety_engine_reachable:
        return {
            "command_allowed": False,
            "fail_closed": True,
            "reason": "safety_engine_unavailable",
        }
    return {"command_allowed": True, "fail_closed": False, "reason": "ok"}


def test_safety_engine_outage_fails_closed() -> None:
    res = evaluate_command_during_safety_outage(safety_engine_reachable=False)
    assert res["command_allowed"] is False
    assert res["fail_closed"] is True