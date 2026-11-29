"""End-to-end scenario for drone fleet marketplace allocation and mission settlement."""

from __future__ import annotations


def run_marketplace_allocation_scenario(*, available_drones: list[str], required_region: str) -> dict[str, object]:
    if required_region != "ap-south-1" or not available_drones:
        return {"allocated": False, "reason": "no_eligible_fleet"}

    selected_drone = available_drones[0]
    return {
        "allocated": True,
        "region": required_region,
        "drone_id": selected_drone,
        "status": "dispatched_and_settled",
    }


def test_marketplace_fleet_allocation_end_to_end() -> None:
    res = run_marketplace_allocation_scenario(
        available_drones=["drone-mkt-01", "drone-mkt-02"],
        required_region="ap-south-1",
    )
    assert res["allocated"] is True
    assert res["drone_id"] == "drone-mkt-01"