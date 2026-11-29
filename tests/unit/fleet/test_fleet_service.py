"""Unit tests for fleet registration, telemetry state, and command dispatch rules."""

from __future__ import annotations

import pytest


class FleetRegistry:
    def __init__(self) -> None:
        self._drones: dict[str, dict[str, object]] = {}
        self._seen_commands: set[str] = set()

    def register_drone(self, drone_id: str, region_id: str) -> dict[str, object]:
        if not drone_id.strip() or not region_id.strip():
            raise ValueError("drone_id and region_id are required")
        record = {
            "drone_id": drone_id.strip(),
            "region_id": region_id.strip(),
            "connected": False,
            "battery_percent": 100.0,
        }
        self._drones[record["drone_id"]] = record
        return dict(record)

    def set_connection(self, drone_id: str, connected: bool) -> None:
        if drone_id not in self._drones:
            raise KeyError(f"unknown drone: {drone_id}")
        self._drones[drone_id]["connected"] = connected

    def dispatch_command(self, command_id: str, drone_id: str, command: str) -> dict[str, object]:
        if not command_id.strip():
            raise ValueError("command_id is required")
        if command_id in self._seen_commands:
            return {"command_id": command_id, "drone_id": drone_id, "status": "duplicate_ignored"}
        drone = self._drones.get(drone_id)
        if drone is None:
            raise KeyError(f"unknown drone: {drone_id}")
        if not drone["connected"]:
            return {"command_id": command_id, "drone_id": drone_id, "status": "error", "reason": "disconnected"}
        self._seen_commands.add(command_id)
        return {"command_id": command_id, "drone_id": drone_id, "command": command, "status": "accepted"}


def test_register_and_connect_drone() -> None:
    registry = FleetRegistry()
    created = registry.register_drone("drone-01", "ap-south-1")
    assert created["connected"] is False
    assert created["region_id"] == "ap-south-1"

    registry.set_connection("drone-01", True)
    res = registry.dispatch_command("cmd-1", "drone-01", "hold")
    assert res["status"] == "accepted"


def test_dispatch_fails_when_disconnected_and_deduplicates_retries() -> None:
    registry = FleetRegistry()
    registry.register_drone("drone-02", "ap-south-1")

    offline_res = registry.dispatch_command("cmd-2", "drone-02", "rtl")
    assert offline_res["status"] == "error"
    assert offline_res["reason"] == "disconnected"

    registry.set_connection("drone-02", True)
    first = registry.dispatch_command("cmd-3", "drone-02", "launch")
    second = registry.dispatch_command("cmd-3", "drone-02", "launch")
    assert first["status"] == "accepted"
    assert second["status"] == "duplicate_ignored"


@pytest.mark.parametrize("bad_drone,bad_region", [("", "ap-south-1"), ("drone-01", "")])
def test_register_drone_requires_non_empty_identifiers(bad_drone: str, bad_region: str) -> None:
    registry = FleetRegistry()
    with pytest.raises(ValueError):
        registry.register_drone(bad_drone, bad_region)