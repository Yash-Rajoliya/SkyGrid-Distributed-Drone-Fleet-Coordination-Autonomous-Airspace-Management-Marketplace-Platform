"""Integration tests for mission clearance against airspace reservations and geofences."""

from __future__ import annotations


class AirspaceService:
    def __init__(self, restricted_zones: set[str] | None = None) -> None:
        self.restricted_zones = set(restricted_zones or set())
        self.active_reservations: dict[str, str] = {}

    def request_clearance(self, mission_id: str, corridor_id: str) -> dict[str, object]:
        if corridor_id in self.restricted_zones:
            return {"cleared": False, "reason": "restricted_geofence", "corridor_id": corridor_id}

        holder = self.active_reservations.get(corridor_id)
        if holder is not None and holder != mission_id:
            return {"cleared": False, "reason": "corridor_reserved", "holder_mission_id": holder}

        self.active_reservations[corridor_id] = mission_id
        return {"cleared": True, "reason": "approved", "corridor_id": corridor_id}

    def release_clearance(self, mission_id: str, corridor_id: str) -> None:
        if self.active_reservations.get(corridor_id) == mission_id:
            del self.active_reservations[corridor_id]


def test_corridor_reservation_and_geofence_rejection() -> None:
    airspace = AirspaceService(restricted_zones={"zone-nfz-01"})

    blocked = airspace.request_clearance("msn-10", "zone-nfz-01")
    assert blocked["cleared"] is False
    assert blocked["reason"] == "restricted_geofence"

    first = airspace.request_clearance("msn-10", "corridor-a")
    second = airspace.request_clearance("msn-11", "corridor-a")
    assert first["cleared"] is True
    assert second["cleared"] is False
    assert second["reason"] == "corridor_reserved"

    airspace.release_clearance("msn-10", "corridor-a")
    third = airspace.request_clearance("msn-11", "corridor-a")
    assert third["cleared"] is True