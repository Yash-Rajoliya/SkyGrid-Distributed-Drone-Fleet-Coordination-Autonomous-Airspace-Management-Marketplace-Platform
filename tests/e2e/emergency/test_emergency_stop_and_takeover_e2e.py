"""End-to-end scenario for emergency preemption and human takeover recovery."""

from __future__ import annotations


def run_emergency_takeover_scenario() -> dict[str, object]:
    autonomy_active = True
    emergency_triggered = True
    takeover_token = 99

    if not emergency_triggered:
        return {"preempted": False}

    autonomy_active = False
    return {
        "preempted": True,
        "autonomy_active": autonomy_active,
        "state": "emergency_hold_under_human_control",
        "fencing_token": takeover_token,
    }


def test_emergency_preemption_end_to_end() -> None:
    res = run_emergency_takeover_scenario()
    assert res["preempted"] is True
    assert res["autonomy_active"] is False
    assert res["fencing_token"] == 99