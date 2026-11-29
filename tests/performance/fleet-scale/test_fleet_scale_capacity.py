"""Benchmark suite for regional fleet concurrency limits across connected drones."""

from __future__ import annotations


def check_fleet_capacity(*, connected_drones: int, max_region_drones: int) -> dict[str, object]:
    utilization = connected_drones / max(max_region_drones, 1)
    return {
        "within_capacity": connected_drones <= max_region_drones,
        "utilization": round(utilization, 4),
    }


def test_fleet_scale_capacity_check() -> None:
    res = check_fleet_capacity(connected_drones=4500, max_region_drones=5000)
    assert res["within_capacity"] is True
    assert res["utilization"] == 0.9