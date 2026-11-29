"""Mission route replanning simulator for dynamic hazards."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class ReplannedRoute:
    plan_id: str
    mission_id: str
    trigger_hazard: str
    new_altitude_m: float
    waypoint_count: int
    requires_revalidation: bool
    created_at: str


def simulate_route_replan(
    *,
    plan_id: str,
    mission_id: str,
    trigger_hazard: str,
    current_altitude_m: float,
    existing_waypoints: int = 2,
    timestamp: datetime | None = None,
) -> ReplannedRoute:
    if not plan_id.strip() or not mission_id.strip() or not trigger_hazard.strip():
        raise ValueError("plan_id, mission_id, and trigger_hazard are required")
    if existing_waypoints < 0:
        raise ValueError("existing_waypoints must be non-negative")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc).isoformat()
    hazard = trigger_hazard.strip().lower()
    altitude_delta = 15.0 if hazard in {"weather", "storm", "terrain"} else 5.0
    new_alt = round(max(20.0, min(400.0, current_altitude_m + altitude_delta)), 2)

    return ReplannedRoute(
        plan_id=plan_id.strip(),
        mission_id=mission_id.strip(),
        trigger_hazard=hazard,
        new_altitude_m=new_alt,
        waypoint_count=existing_waypoints + 1,
        requires_revalidation=True,
        created_at=ts,
    )