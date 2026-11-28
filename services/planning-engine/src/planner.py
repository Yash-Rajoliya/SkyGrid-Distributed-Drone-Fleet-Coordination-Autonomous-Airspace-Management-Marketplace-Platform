
"""Shared planner models and safe-by-default orchestration."""

from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum
import math
from typing import Protocol

from constraints import Point4D, RouteConstraints, validate_route


class PlanningError(RuntimeError):
    """Raised when a planning request cannot be safely evaluated."""


class PlanningMode(str, Enum):
    GLOBAL = "global"
    REGIONAL = "regional"
    CORRIDOR = "corridor"
    LOCAL = "local"
    FOUR_D = "four_d"


@dataclass(frozen=True)
class PlanningRequest:
    mission_id: str
    region_id: str
    start: Point4D
    goal: Point4D
    constraints: RouteConstraints
    mode: PlanningMode = PlanningMode.REGIONAL
    candidate_waypoints: tuple[Point4D, ...] = ()
    max_candidates: int = 100
    metadata: dict[str, str] = field(default_factory=dict)


@dataclass(frozen=True)
class PlanningResult:
    mission_id: str
    region_id: str
    route: tuple[Point4D, ...]
    feasible: bool
    violations: tuple[str, ...]
    planner_version: str
    advisory_only: bool = True


class RoutePlanner(Protocol):
    def plan(self, request: PlanningRequest) -> PlanningResult:
        ...


def validate_request(request: PlanningRequest) -> None:
    if not request.mission_id.strip() or not request.region_id.strip():
        raise PlanningError("mission_id and region_id are required")
    if request.max_candidates < 1:
        raise PlanningError("max_candidates must be positive")

    for point in (request.start, request.goal, *request.candidate_waypoints):
        values = (point.x, point.y, point.altitude_m, point.time_s)
        if not all(math.isfinite(value) for value in values):
            raise PlanningError("all waypoint values must be finite")

    if request.goal.time_s <= request.start.time_s:
        raise PlanningError("goal time must be after start time")


class BaselinePlanner:
    """Builds a route from supplied candidates; it does not search the airspace."""

    VERSION = "baseline-1.0"

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        candidates = request.candidate_waypoints[: request.max_candidates]
        route = (request.start, *candidates, request.goal)
        violations = validate_route(list(route), request.constraints)

        return PlanningResult(
            mission_id=request.mission_id,
            region_id=request.region_id,
            route=tuple(route),
            feasible=not violations,
            violations=tuple(violations),
            planner_version=self.VERSION,
            advisory_only=True,
        )


def require_feasible(result: PlanningResult) -> PlanningResult:
    if not result.feasible:
        raise PlanningError("route is infeasible: " + "; ".join(result.violations))
    return result
