"""Unit tests for route feasibility checks and replanning triggers."""

from __future__ import annotations


def plan_route(
    *,
    distance_km: float,
    battery_percent: float,
    wh_per_km: float,
    battery_capacity_wh: float,
    reserve_percent: float = 20.0,
    has_geofence_intersection: bool = False,
) -> dict[str, object]:
    if has_geofence_intersection:
        return {"feasible": False, "reason": "geofence_conflict"}

    usable_wh = battery_capacity_wh * max(0.0, (battery_percent - reserve_percent) / 100.0)
    required_wh = distance_km * wh_per_km
    if required_wh > usable_wh:
        return {
            "feasible": False,
            "reason": "insufficient_energy_reserve",
            "required_wh": round(required_wh, 2),
            "usable_wh": round(usable_wh, 2),
        }

    return {
        "feasible": True,
        "reason": "valid_route",
        "required_wh": round(required_wh, 2),
        "usable_wh": round(usable_wh, 2),
    }


def test_route_feasibility_and_energy_reserve() -> None:
    ok_plan = plan_route(
        distance_km=5.0,
        battery_percent=90.0,
        wh_per_km=20.0,
        battery_capacity_wh=500.0,
    )
    assert ok_plan["feasible"] is True
    assert ok_plan["required_wh"] == 100.0

    low_batt_plan = plan_route(
        distance_km=15.0,
        battery_percent=30.0,
        wh_per_km=25.0,
        battery_capacity_wh=500.0,
    )
    assert low_batt_plan["feasible"] is False
    assert low_batt_plan["reason"] == "insufficient_energy_reserve"


def test_geofence_blocks_route() -> None:
    blocked = plan_route(
        distance_km=4.0,
        battery_percent=95.0,
        wh_per_km=20.0,
        battery_capacity_wh=500.0,
        has_geofence_intersection=True,
    )
    assert blocked["feasible"] is False
    assert blocked["reason"] == "geofence_conflict"