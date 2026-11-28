
"""Fleet optimization orchestration.

This service produces recommendations, not executable flight commands.
All recommendations require authoritative mission and safety validation.
"""

from __future__ import annotations

from dataclasses import dataclass

from assignment import Assignment, Drone, Mission, assign_missions
from battery_optimizer import BatteryDecision, BatteryProfile, evaluate_battery
from fleet_balance import FleetBalance, summarize_regions
from repositioning import RegionCapacity, RepositioningSuggestion, suggest_repositioning


@dataclass(frozen=True)
class FleetOptimizationRequest:
    drones: tuple[Drone, ...]
    missions: tuple[Mission, ...]
    battery_profiles: dict[str, BatteryProfile]
    region_by_drone: dict[str, str]


@dataclass(frozen=True)
class FleetOptimizationResult:
    assignments: tuple[Assignment, ...]
    battery_decisions: dict[str, BatteryDecision]
    fleet_balance: FleetBalance
    repositioning: tuple[RepositioningSuggestion, ...]
    advisory_only: bool = True


def optimize_fleet(
    request: FleetOptimizationRequest,
    region_capacity: list[RegionCapacity] | None = None,
) -> FleetOptimizationResult:
    drone_ids = {drone.drone_id for drone in request.drones}
    unknown_battery_ids = set(request.battery_profiles) - drone_ids
    if unknown_battery_ids:
        raise ValueError(f"battery profiles reference unknown drones: {sorted(unknown_battery_ids)}")

    battery_decisions = {
        drone_id: evaluate_battery(profile)
        for drone_id, profile in sorted(request.battery_profiles.items())
    }

    eligible_drones = []
    for drone in request.drones:
        decision = battery_decisions.get(drone.drone_id)
        if decision is not None and not decision.feasible:
            continue
        eligible_drones.append(drone)

    assignments = assign_missions(eligible_drones, list(request.missions))
    balance = summarize_regions(request.region_by_drone)
    repositioning = suggest_repositioning(region_capacity or [])

    return FleetOptimizationResult(
        assignments=tuple(assignments),
        battery_decisions=battery_decisions,
        fleet_balance=balance,
        repositioning=tuple(repositioning),
    )
