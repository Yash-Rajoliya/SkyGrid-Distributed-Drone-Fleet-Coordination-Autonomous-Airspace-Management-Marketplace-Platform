"""Deterministic mission payload generator."""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timedelta, timezone
import hashlib
import math

from scenarios import Coordinate3D, MissionScenario
from workloads import WorkloadProfile


@dataclass(frozen=True)
class GeneratedMission:
    mission_id: str
    region_id: str
    name: str
    priority: str
    autonomy_mode: str
    human_approval_required: bool
    scheduled_at: str
    origin: dict[str, float]
    destination: dict[str, float]
    waypoints: list[dict[str, float]]
    metadata: dict[str, str] = field(default_factory=dict)


def _offset_coord(coord: Coordinate3D, step: int, spread_deg: float = 0.002) -> dict[str, float]:
    angle = (step * 1.17) % (2.0 * math.pi)
    lat = max(-90.0, min(90.0, coord.latitude + math.sin(angle) * spread_deg))
    lon = max(-180.0, min(180.0, coord.longitude + math.cos(angle) * spread_deg))
    alt = max(10.0, coord.altitude_m + ((step % 5) - 2) * 5.0)
    return {
        "latitude": round(lat, 6),
        "longitude": round(lon, 6),
        "altitudeM": round(alt, 2),
    }


def generate_missions(
    workload: WorkloadProfile,
    scenario: MissionScenario,
    start_time: datetime | None = None,
    count_override: int | None = None,
) -> list[GeneratedMission]:
    count = workload.mission_count if count_override is None else count_override
    if count < 1:
        raise ValueError("mission count must be at least 1")
    if workload.interval_seconds <= 0:
        raise ValueError("interval_seconds must be positive")

    base_time = (start_time or datetime.now(timezone.utc)).astimezone(timezone.utc)
    effective_interval = workload.interval_seconds / max(0.1, workload.burst_multiplier)
    missions: list[GeneratedMission] = []

    for idx in range(count):
        ts = base_time + timedelta(seconds=idx * effective_interval)
        digest = hashlib.sha256(
            f"{scenario.name}:{workload.name}:{idx}:{ts.isoformat()}".encode("utf-8")
        ).hexdigest()[:12]
        mission_id = f"sim-{scenario.region_id}-{digest}"
        origin = _offset_coord(scenario.origin, idx, spread_deg=0.0015)
        destination = _offset_coord(scenario.destination, idx + 2, spread_deg=0.002)
        waypoints = [
            _offset_coord(wp, idx + wp_idx + 1, spread_deg=0.001)
            for wp_idx, wp in enumerate(scenario.waypoints)
        ]

        missions.append(
            GeneratedMission(
                mission_id=mission_id,
                region_id=scenario.region_id,
                name=f"{scenario.name} #{idx + 1}",
                priority=workload.default_priority,
                autonomy_mode=workload.default_autonomy_mode,
                human_approval_required=workload.human_approval_required,
                scheduled_at=ts.isoformat(),
                origin=origin,
                destination=destination,
                waypoints=waypoints,
                metadata={
                    "simulator": "mission-generator",
                    "workload": workload.name,
                    "scenario": scenario.name,
                    "sequence": str(idx + 1),
                },
            )
        )

    return missions