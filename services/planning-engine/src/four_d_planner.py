
"""Four-dimensional route validation: horizontal position, altitude, and time."""

from __future__ import annotations

from dataclasses import replace
import math

from constraints import Point4D, RouteConstraints, validate_route
from planner import PlanningError, PlanningRequest, PlanningResult, validate_request


class FourDPlanner:
    VERSION = "4d-1.0"

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        route = (request.start, *request.candidate_waypoints[:request.max_candidates], request.goal)
        violations = validate_route(list(route), request.constraints)

        # Reject non-increasing time independently for clearer 4D diagnostics.
        for i, (a, b) in enumerate(zip(route, route[1:])):
            if b.time_s <= a.time_s:
                violations.append(f"segment[{i}]: time must strictly increase")

        return PlanningResult(
            mission_id=request.mission_id,
            region_id=request.region_id,
            route=tuple(route),
            feasible=not violations,
            violations=tuple(dict.fromkeys(violations)),
            planner_version=self.VERSION,
            advisory_only=True,
        )

    @staticmethod
    def interpolate(a: Point4D, b: Point4D, at_time_s: float) -> Point4D:
        if not all(math.isfinite(v) for v in (a.time_s, b.time_s, at_time_s)):
            raise ValueError("timestamps must be finite")
        if b.time_s <= a.time_s:
            raise ValueError("segment times must strictly increase")
        if not a.time_s <= at_time_s <= b.time_s:
            raise ValueError("requested time is outside segment")

        ratio = (at_time_s - a.time_s) / (b.time_s - a.time_s)
        return Point4D(
            x=a.x + ratio * (b.x - a.x),
            y=a.y + ratio * (b.y - a.y),
            altitude_m=a.altitude_m + ratio * (b.altitude_m - a.altitude_m),
            time_s=at_time_s,
        )
