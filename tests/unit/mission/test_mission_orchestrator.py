"""Unit tests for mission lifecycle transitions and queue state."""

from __future__ import annotations

import pytest


VALID_TRANSITIONS: dict[str, set[str]] = {
    "planned": {"queued", "cancelled"},
    "queued": {"running", "cancelled"},
    "running": {"completed", "failed", "aborted"},
    "completed": set(),
    "failed": set(),
    "aborted": set(),
    "cancelled": set(),
}


class MissionCoordinator:
    def __init__(self) -> None:
        self.missions: dict[str, str] = {}
        self.queue: list[str] = []

    def create_mission(self, mission_id: str) -> str:
        if mission_id in self.missions:
            raise ValueError(f"duplicate mission: {mission_id}")
        self.missions[mission_id] = "planned"
        return "planned"

    def transition(self, mission_id: str, target_state: str) -> str:
        current = self.missions[mission_id]
        if target_state not in VALID_TRANSITIONS[current]:
            raise ValueError(f"invalid transition from {current} to {target_state}")
        self.missions[mission_id] = target_state
        if target_state == "queued" and mission_id not in self.queue:
            self.queue.append(mission_id)
        elif mission_id in self.queue:
            self.queue.remove(mission_id)
        return target_state


def test_nominal_mission_progression() -> None:
    coord = MissionCoordinator()
    assert coord.create_mission("msn-100") == "planned"
    assert coord.transition("msn-100", "queued") == "queued"
    assert coord.queue == ["msn-100"]
    assert coord.transition("msn-100", "running") == "running"
    assert coord.queue == []
    assert coord.transition("msn-100", "completed") == "completed"


def test_rejects_invalid_state_transition() -> None:
    coord = MissionCoordinator()
    coord.create_mission("msn-101")
    with pytest.raises(ValueError):
        coord.transition("msn-101", "completed")