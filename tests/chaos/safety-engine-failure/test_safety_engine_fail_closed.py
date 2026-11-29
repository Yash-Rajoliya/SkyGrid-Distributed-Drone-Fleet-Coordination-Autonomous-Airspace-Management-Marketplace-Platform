"""Chaos test verifying fail-closed safety behavior during outage and recovery."""

from __future__ import annotations


def evaluate_command_during_safety_outage(
    *,
    safety_engine_reachable: bool,
    state_synced_after_outage: bool = True,
) -> dict[str, object]:
    if not safety_engine_reachable:
        return {
            "command_allowed": False,
            "fail_closed": True,
            "reason": "safety_engine_unavailable",
        }
    if not state_synced_after_outage:
        return {
            "command_allowed": False,
            "fail_closed": True,
            "reason": "safety_state_unsynced",
        }
    return {"command_allowed": True, "fail_closed": False, "reason": "ok"}


def test_safety_engine_outage_fails_closed_until_state_synced() -> None:
    outage = evaluate_command_during_safety_outage(safety_engine_reachable=False)
    unsynced = evaluate_command_during_safety_outage(
        safety_engine_reachable=True,
        state_synced_after_outage=False,
    )
    healthy = evaluate_command_during_safety_outage(
        safety_engine_reachable=True,
        state_synced_after_outage=True,
    )

    assert outage["command_allowed"] is False and outage["fail_closed"] is True
    assert unsynced["command_allowed"] is False and unsynced["fail_closed"] is True
    assert healthy["command_allowed"] is True and healthy["fail_closed"] is False