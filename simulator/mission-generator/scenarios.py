"""Airspace and mission scenarios for workload generation."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class Coordinate3D:
    latitude: float
    longitude: float
    altitude_m: float


@dataclass(frozen=True)
class MissionScenario:
    name: str
    region_id: str
    origin: Coordinate3D
    destination: Coordinate3D
    waypoints: tuple[Coordinate3D, ...]
    tags: tuple[str, ...] = ()


SCENARIOS: dict[str, MissionScenario] = {
    "urban_corridor_delivery": MissionScenario(
        name="urban_corridor_delivery",
        region_id="ap-south-1",
        origin=Coordinate3D(latitude=18.5204, longitude=73.8567, altitude_m=60.0),
        destination=Coordinate3D(latitude=18.5600, longitude=73.9100, altitude_m=75.0),
        waypoints=(
            Coordinate3D(latitude=18.5350, longitude=73.8780, altitude_m=65.0),
            Coordinate3D(latitude=18.5480, longitude=73.8950, altitude_m=70.0),
        ),
        tags=("corridor", "delivery", "urban"),
    ),
    "coastal_inspection": MissionScenario(
        name="coastal_inspection",
        region_id="ap-west-1",
        origin=Coordinate3D(latitude=19.0760, longitude=72.8777, altitude_m=80.0),
        destination=Coordinate3D(latitude=19.1200, longitude=72.8200, altitude_m=90.0),
        waypoints=(
            Coordinate3D(latitude=19.0950, longitude=72.8500, altitude_m=85.0),
        ),
        tags=("inspection", "coastal"),
    ),
    "emergency_reroute_drill": MissionScenario(
        name="emergency_reroute_drill",
        region_id="ap-south-1",
        origin=Coordinate3D(latitude=18.5100, longitude=73.8400, altitude_m=55.0),
        destination=Coordinate3D(latitude=18.5500, longitude=73.8800, altitude_m=65.0),
        waypoints=(
            Coordinate3D(latitude=18.5300, longitude=73.8600, altitude_m=60.0),
        ),
        tags=("emergency", "reroute", "drill"),
    ),
    "high_density_fleet_test": MissionScenario(
        name="high_density_fleet_test",
        region_id="ap-central-1",
        origin=Coordinate3D(latitude=21.1458, longitude=79.0882, altitude_m=70.0),
        destination=Coordinate3D(latitude=21.1800, longitude=79.1200, altitude_m=85.0),
        waypoints=(
            Coordinate3D(latitude=21.1600, longitude=79.1020, altitude_m=75.0),
            Coordinate3D(latitude=21.1700, longitude=79.1120, altitude_m=80.0),
        ),
        tags=("scale", "high-density"),
    ),
}


def get_scenario(name: str) -> MissionScenario:
    key = name.strip().lower()
    if key not in SCENARIOS:
        available = ", ".join(sorted(SCENARIOS))
        raise ValueError(f"unknown scenario '{name}'; expected one of: {available}")
    return SCENARIOS[key]