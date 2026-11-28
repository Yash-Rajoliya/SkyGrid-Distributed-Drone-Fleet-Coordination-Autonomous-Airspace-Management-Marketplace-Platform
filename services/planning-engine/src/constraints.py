"""Deterministic validation constraints for candidate routes.

Coordinates must be in one consistent local metric coordinate system.
This module is a planning guard, not an authoritative flight-safety system.
"""

from __future__ import annotations

from dataclasses import dataclass
import math
from typing import Iterable

BOUNDARY_EPSILON = 1e-9


@dataclass(frozen=True)
class Point4D:
    x: float
    y: float
    altitude_m: float
    time_s: float


@dataclass(frozen=True)
class Geofence:
    min_x: float
    min_y: float
    max_x: float
    max_y: float
    min_altitude_m: float
    max_altitude_m: float


@dataclass(frozen=True)
class RouteConstraints:
    geofence: Geofence
    min_waypoint_spacing_m: float = 0.0
    max_speed_mps: float = 25.0
    max_climb_rate_mps: float = 5.0
    max_descent_rate_mps: float = 5.0
    min_battery_reserve_pct: float = 20.0
    earliest_time_s: float | None = None
    latest_time_s: float | None = None


def _finite(values: Iterable[float]) -> bool:
    return all(math.isfinite(value) for value in values)


def validate_geofence(geofence: Geofence) -> None:
    values = (
        geofence.min_x,
        geofence.min_y,
        geofence.max_x,
        geofence.max_y,
        geofence.min_altitude_m,
        geofence.max_altitude_m,
    )
    if not _finite(values):
        raise ValueError("geofence values must be finite")
    if geofence.max_x <= geofence.min_x or geofence.max_y <= geofence.min_y:
        raise ValueError("geofence horizontal bounds are invalid")
    if geofence.max_altitude_m <= geofence.min_altitude_m:
        raise ValueError("geofence altitude bounds are invalid")


def validate_route(
    route: list[Point4D],
    constraints: RouteConstraints,
) -> list[str]:
    """Return all detected violations; an empty list means this check passed."""
    validate_geofence(constraints.geofence)
    if constraints.max_speed_mps <= 0 or not math.isfinite(constraints.max_speed_mps):
        raise ValueError("max_speed_mps must be positive")
    if (
        constraints.max_climb_rate_mps <= 0
        or constraints.max_descent_rate_mps <= 0
        or not _finite((constraints.max_climb_rate_mps, constraints.max_descent_rate_mps))
    ):
        raise ValueError("vertical speed limits must be positive")
    if (
        constraints.min_waypoint_spacing_m < 0
        or not math.isfinite(constraints.min_waypoint_spacing_m)
    ):
        raise ValueError("min waypoint spacing cannot be negative")
    if constraints.earliest_time_s is not None and not math.isfinite(constraints.earliest_time_s):
        raise ValueError("earliest_time_s must be finite")
    if constraints.latest_time_s is not None and not math.isfinite(constraints.latest_time_s):
        raise ValueError("latest_time_s must be finite")
    if (
        constraints.earliest_time_s is not None
        and constraints.latest_time_s is not None
        and constraints.latest_time_s < constraints.earliest_time_s
    ):
        raise ValueError("latest_time_s cannot precede earliest_time_s")

    violations: list[str] = []
    if len(route) < 2:
        return ["route must contain at least two waypoints"]

    g = constraints.geofence
    previous: Point4D | None = None

    for index, point in enumerate(route):
        if not _finite((point.x, point.y, point.altitude_m, point.time_s)):
            violations.append(f"waypoint[{index}]: non-finite value")
            previous = point
            continue

        if not (
            g.min_x - BOUNDARY_EPSILON <= point.x <= g.max_x + BOUNDARY_EPSILON
            and g.min_y - BOUNDARY_EPSILON <= point.y <= g.max_y + BOUNDARY_EPSILON
        ):
            violations.append(f"waypoint[{index}]: outside horizontal geofence")
        if not (
            g.min_altitude_m - BOUNDARY_EPSILON
            <= point.altitude_m
            <= g.max_altitude_m + BOUNDARY_EPSILON
        ):
            violations.append(f"waypoint[{index}]: outside altitude geofence")

        if constraints.earliest_time_s is not None and point.time_s < constraints.earliest_time_s:
            violations.append(f"waypoint[{index}]: time before earliest window bound")
        if constraints.latest_time_s is not None and point.time_s > constraints.latest_time_s:
            violations.append(f"waypoint[{index}]: time after latest window bound")

        if previous is not None and _finite(
            (previous.x, previous.y, previous.altitude_m, previous.time_s)
        ):
            elapsed = point.time_s - previous.time_s
            if elapsed <= 0:
                violations.append(f"segment[{index - 1}]: ETA must strictly increase")
            else:
                horizontal = math.hypot(point.x - previous.x, point.y - previous.y)
                vertical = point.altitude_m - previous.altitude_m
                if (
                    constraints.min_waypoint_spacing_m > 0
                    and horizontal + BOUNDARY_EPSILON < constraints.min_waypoint_spacing_m
                ):
                    violations.append(f"segment[{index - 1}]: waypoints too close")
                if horizontal / elapsed > constraints.max_speed_mps + BOUNDARY_EPSILON:
                    violations.append(f"segment[{index - 1}]: horizontal speed exceeded")
                if vertical / elapsed > constraints.max_climb_rate_mps + BOUNDARY_EPSILON:
                    violations.append(f"segment[{index - 1}]: climb rate exceeded")
                if -vertical / elapsed > constraints.max_descent_rate_mps + BOUNDARY_EPSILON:
                    violations.append(f"segment[{index - 1}]: descent rate exceeded")
        previous = point

    return violations


def validate_battery_reserve(
    estimated_remaining_pct: float,
    required_reserve_pct: float,
) -> None:
    if not math.isfinite(estimated_remaining_pct) or not 0 <= estimated_remaining_pct <= 100:
        raise ValueError("estimated battery percentage must be in [0, 100]")
    if not math.isfinite(required_reserve_pct) or not 0 <= required_reserve_pct <= 100:
        raise ValueError("required battery reserve must be in [0, 100]")
    if estimated_remaining_pct < required_reserve_pct:
        raise ValueError("candidate route violates minimum battery reserve")