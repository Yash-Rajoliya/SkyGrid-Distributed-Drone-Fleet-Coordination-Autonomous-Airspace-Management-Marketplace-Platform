
"""Corridor-constrained planning helpers."""

from __future__ import annotations

from dataclasses import dataclass

from planner import PlanningError
from constraints import Point4D


@dataclass(frozen=True)
class Corridor:
    corridor_id: str
    centerline: tuple[tuple[float, float], ...]
    half_width_m: float
    min_altitude_m: float
    max_altitude_m: float


def _point_segment_distance(
    p: tuple[float, float],
    a: tuple[float, float],
    b: tuple[float, float],
) -> float:
    import math

    dx, dy = b[0] - a[0], b[1] - a[1]
    length_squared = dx * dx + dy * dy
    if length_squared == 0:
        return math.hypot(p[0] - a[0], p[1] - a[1])
    t = max(0.0, min(1.0, ((p[0] - a[0]) * dx + (p[1] - a[1]) * dy) / length_squared))
    return math.hypot(p[0] - (a[0] + t * dx), p[1] - (a[1] + t * dy))


def validate_corridor(corridor: Corridor) -> None:
    if not corridor.corridor_id or len(corridor.centerline) < 2:
        raise ValueError("corridor ID and at least two centerline points are required")
    if corridor.half_width_m <= 0 or corridor.max_altitude_m <= corridor.min_altitude_m:
        raise ValueError("invalid corridor width or altitude band")


def point_in_corridor(point: Point4D, corridor: Corridor) -> bool:
    validate_corridor(corridor)
    if not corridor.min_altitude_m <= point.altitude_m <= corridor.max_altitude_m:
        return False
    distance = min(
        _point_segment_distance((point.x, point.y), a, b)
        for a, b in zip(corridor.centerline, corridor.centerline[1:])
    )
    return distance <= corridor.half_width_m


def require_route_in_corridor(route: tuple[Point4D, ...], corridor: Corridor) -> None:
    outside = [i for i, point in enumerate(route) if not point_in_corridor(point, corridor)]
    if outside:
        raise PlanningError(f"route waypoints outside corridor: {outside}")
