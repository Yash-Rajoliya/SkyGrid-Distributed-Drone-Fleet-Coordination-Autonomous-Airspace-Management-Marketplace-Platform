"""Mission workload profiles for fleet simulation."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class WorkloadProfile:
    name: str
    mission_count: int
    interval_seconds: float
    default_priority: str
    default_autonomy_mode: str
    human_approval_required: bool = True
    burst_multiplier: float = 1.0


WORKLOAD_PROFILES: dict[str, WorkloadProfile] = {
    "steady_dispatch": WorkloadProfile(
        name="steady_dispatch",
        mission_count=10,
        interval_seconds=15.0,
        default_priority="normal",
        default_autonomy_mode="semi_autonomous",
        human_approval_required=True,
        burst_multiplier=1.0,
    ),
    "peak_burst": WorkloadProfile(
        name="peak_burst",
        mission_count=30,
        interval_seconds=2.5,
        default_priority="high",
        default_autonomy_mode="semi_autonomous",
        human_approval_required=True,
        burst_multiplier=3.0,
    ),
    "high_priority_mix": WorkloadProfile(
        name="high_priority_mix",
        mission_count=15,
        interval_seconds=5.0,
        default_priority="critical",
        default_autonomy_mode="human_controlled",
        human_approval_required=True,
        burst_multiplier=1.5,
    ),
    "degraded_weather": WorkloadProfile(
        name="degraded_weather",
        mission_count=8,
        interval_seconds=10.0,
        default_priority="high",
        default_autonomy_mode="human_controlled",
        human_approval_required=True,
        burst_multiplier=1.0,
    ),
}


def get_workload_profile(name: str) -> WorkloadProfile:
    key = name.strip().lower()
    if key not in WORKLOAD_PROFILES:
        available = ", ".join(sorted(WORKLOAD_PROFILES))
        raise ValueError(f"unknown workload profile '{name}'; expected one of: {available}")
    return WORKLOAD_PROFILES[key]