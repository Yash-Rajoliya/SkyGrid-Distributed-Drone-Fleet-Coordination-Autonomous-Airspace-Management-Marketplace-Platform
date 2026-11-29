"""Integration tests for human takeover acquisition, preemption, and release."""

from __future__ import annotations


class TakeoverController:
    def __init__(self) -> None:
        self.active_operator: str | None = None
        self.fencing_token: int = 0
        self.pending_autonomous_command: str | None = "resume_corridor"

    def acquire(self, operator_id: str, token: int) -> dict[str, object]:
        if token <= self.fencing_token:
            return {"acquired": False, "reason": "non_monotonic_token", "token": self.fencing_token}
        self.fencing_token = token
        self.active_operator = operator_id
        self.pending_autonomous_command = None
        return {
            "acquired": True,
            "operator_id": operator_id,
            "token": self.fencing_token,
            "autonomy_preempted": True,
        }

    def release(self, operator_id: str, token: int) -> dict[str, object]:
        if self.active_operator != operator_id or token < self.fencing_token:
            return {"released": False, "reason": "unauthorized_or_stale_token"}
        self.active_operator = None
        return {"released": True, "operator_id": operator_id, "token": self.fencing_token}


def test_human_takeover_preempts_autonomy_and_enforces_token_order() -> None:
    ctrl = TakeoverController()

    rejected = ctrl.acquire("pilot-01", 0)
    assert rejected["acquired"] is False

    acquired = ctrl.acquire("pilot-01", 5)
    assert acquired["acquired"] is True
    assert acquired["autonomy_preempted"] is True
    assert ctrl.pending_autonomous_command is None

    released = ctrl.release("pilot-01", 5)
    assert released["released"] is True
    assert ctrl.active_operator is None