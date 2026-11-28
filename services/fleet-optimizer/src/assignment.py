
"""Deterministic, constraint-aware drone-to-mission assignment."""

from __future__ import annotations

from dataclasses import dataclass
import math


@dataclass(frozen=True)
class Drone:
    drone_id: str
    region_id: str
    x: float
    y: float
    battery_pct: float
    payload_capacity_kg: float
    available: bool = True


@dataclass(frozen=True)
class Mission:
    mission_id: str
    region_id: str
    x: float
    y: float
    required_battery_pct: float
    payload_kg: float
    priority: int = 0


@dataclass(frozen=True)
class Assignment:
    mission_id: str
    drone_id: str
    score: float


def _finite(*values: float) -> bool:
    return all(math.isfinite(value) for value in values)


def assignment_score(drone: Drone, mission: Mission) -> float:
    if not _finite(
        drone.x, drone.y, drone.battery_pct, drone.payload_capacity_kg,
        mission.x, mission.y, mission.required_battery_pct, mission.payload_kg,
    ):
        raise ValueError("assignment inputs must be finite")
    if drone.battery_pct < 0 or drone.battery_pct > 100:
        raise ValueError("drone battery must be in [0, 100]")
    if mission.required_battery_pct < 0 or mission.required_battery_pct > 100:
        raise ValueError("required battery must be in [0, 100]")
    if mission.payload_kg < 0 or drone.payload_capacity_kg < 0:
        raise ValueError("payload values cannot be negative")
    if not drone.available or drone.region_id != mission.region_id:
        return math.inf
    if drone.battery_pct < mission.required_battery_pct:
        return math.inf
    if drone.payload_capacity_kg < mission.payload_kg:
        return math.inf

    distance = math.hypot(drone.x - mission.x, drone.y - mission.y)
    battery_margin = drone.battery_pct - mission.required_battery_pct
    # Lower is better: distance dominates, then prefer greater battery margin.
    return distance + max(0.0, 100.0 - battery_margin) * 0.01


def assign_missions(drones: list[Drone], missions: list[Mission]) -> list[Assignment]:
    """Greedy deterministic assignment; each drone and mission used at most once."""
    drone_ids = [d.drone_id for d in drones]
    mission_ids = [m.mission_id for m in missions]
    if any(not value for value in drone_ids + mission_ids):
        raise ValueError("drone and mission IDs are required")
    if len(set(drone_ids)) != len(drone_ids) or len(set(mission_ids)) != len(mission_ids):
        raise ValueError("IDs must be unique")

    candidates = []
    for mission in missions:
        for drone in drones:
            score = assignment_score(drone, mission)
            if math.isfinite(score):
                candidates.append((score, -mission.priority, mission.mission_id, drone.drone_id))

    candidates.sort()
    assigned_missions: set[str] = set()
    assigned_drones: set[str] = set()
    result: list[Assignment] = []

    for score, _, mission_id, drone_id in candidates:
        if mission_id in assigned_missions or drone_id in assigned_drones:
            continue
        assigned_missions.add(mission_id)
        assigned_drones.add(drone_id)
        result.append(Assignment(mission_id, drone_id, score))

    return sorted(result, key=lambda item: item.mission_id)
