
"""Deterministic charging queue prioritization."""

from __future__ import annotations

from dataclasses import dataclass
import math


@dataclass(frozen=True)
class ChargingCandidate:
    drone_id: str
    battery_pct: float
    next_mission_priority: int
    estimated_minutes_to_full: float
    stranded_risk: bool = False


def prioritize_charging(candidates: list[ChargingCandidate]) -> list[ChargingCandidate]:
    seen: set[str] = set()
    for candidate in candidates:
        if not candidate.drone_id or candidate.drone_id in seen:
            raise ValueError("drone IDs must be non-empty and unique")
        seen.add(candidate.drone_id)
        if not math.isfinite(candidate.battery_pct) or not 0 <= candidate.battery_pct <= 100:
            raise ValueError("battery percentage must be in [0, 100]")
        if (
            not math.isfinite(candidate.estimated_minutes_to_full)
            or candidate.estimated_minutes_to_full < 0
        ):
            raise ValueError("charging duration must be finite and non-negative")

    # Stranded-risk drones come first, then lower battery, then higher mission priority.
    return sorted(
        candidates,
        key=lambda c: (
            not c.stranded_risk,
            c.battery_pct,
            -c.next_mission_priority,
            c.estimated_minutes_to_full,
            c.drone_id,
        ),
    )
