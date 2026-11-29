"""Integration tests for fleet assignment and mission orchestration coordination."""

from __future__ import annotations

from dataclasses import dataclass, field


@dataclass
class DroneState:
    drone_id: str
    region_id: str
    connected: bool = True
    assigned_mission_id: str | None = None


@dataclass
class MissionRecord:
    mission_id: str
    region_id: str
    status: str = "planned"
    drone_id: str | None = None
    audit_events: list[str] = field(default_factory=list)


class FleetMissionOrchestrator:
    def __init__(self) -> None:
        self.drones: dict[str, DroneState] = {}
        self.missions: dict[str, MissionRecord] = {}

    def register_drone(self, drone_id: str, region_id: str, connected: bool = True) -> DroneState:
        state = DroneState(drone_id=drone_id, region_id=region_id, connected=connected)
        self.drones[drone_id] = state
        return state

    def create_mission(self, mission_id: str, region_id: str) -> MissionRecord:
        record = MissionRecord(mission_id=mission_id, region_id=region_id)
        self.missions[mission_id] = record
        return record

    def assign_and_launch(self, mission_id: str, drone_id: str) -> dict[str, object]:
        mission = self.missions[mission_id]
        drone = self.drones[drone_id]

        if not drone.connected:
            mission.status = "blocked"
            mission.audit_events.append(f"launch_blocked:drone_disconnected:{drone_id}")
            return {"ok": False, "status": mission.status, "reason": "drone_disconnected"}

        if drone.assigned_mission_id and drone.assigned_mission_id != mission_id:
            mission.status = "blocked"
            mission.audit_events.append(f"launch_blocked:drone_busy:{drone.assigned_mission_id}")
            return {"ok": False, "status": mission.status, "reason": "drone_busy"}

        drone.assigned_mission_id = mission_id
        mission.drone_id = drone_id
        mission.status = "running"
        mission.audit_events.append(f"mission_launched:{mission_id}:drone:{drone_id}")
        return {"ok": True, "status": mission.status, "drone_id": drone_id}


def test_assign_and_launch_mission_across_fleet_and_mission_services() -> None:
    orch = FleetMissionOrchestrator()
    orch.register_drone("drone-01", "ap-south-1", connected=True)
    orch.create_mission("msn-01", "ap-south-1")

    res = orch.assign_and_launch("msn-01", "drone-01")
    assert res["ok"] is True
    assert orch.missions["msn-01"].status == "running"
    assert orch.drones["drone-01"].assigned_mission_id == "msn-01"


def test_blocks_launch_when_drone_disconnected() -> None:
    orch = FleetMissionOrchestrator()
    orch.register_drone("drone-02", "ap-south-1", connected=False)
    orch.create_mission("msn-02", "ap-south-1")

    res = orch.assign_and_launch("msn-02", "drone-02")
    assert res["ok"] is False
    assert res["reason"] == "drone_disconnected"
    assert orch.missions["msn-02"].status == "blocked"