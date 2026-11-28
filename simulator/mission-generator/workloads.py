"""Workload definitions for synthetic mission traffic."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class WorkloadProfile:
    name: str
    missions_per_minute: int
    average_waypoints: int
    priority_weights: tuple[float, float, float, float]
    description: str


WORKLOADS: dict[str, WorkloadProfile] = {
    "steady": WorkloadProfile(
        name="steady",
        missions_per_minute=100,
        average_waypoints=5,
        priority_weights=(0.10, 0.20, 0.55, 0.15),
        description="Stable mission arrival rate",
    ),
    "peak": WorkloadProfile(
        name="peak",
        missions_per_minute=1000,
        average_waypoints=8,
        priority_weights=(0.15, 0.25, 0.45, 0.15),
        description="Peak-hour arrival surge",
    ),
    "emergency_surge": WorkloadProfile(
        name="emergency_surge",
        missions_per_minute=500,
        average_waypoints=4,
        priority_weights=(0.60, 0.25, 0.10, 0.05),
        description="Synthetic high-priority mission surge",
    ),
}