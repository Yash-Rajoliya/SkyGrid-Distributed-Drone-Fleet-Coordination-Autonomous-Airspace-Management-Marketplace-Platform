
"""Local route candidate selection for short-horizon replanning."""

from __future__ import annotations

from dataclasses import replace
import math

from planner import BaselinePlanner, PlanningRequest, PlanningResult, validate_request


class LocalPlanner:
    VERSION = "local-candidate-1.0"

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        candidates: list[tuple[float, PlanningResult]] = []

        # Compare direct path with one-intermediate alternatives.
        alternatives = [()]
        alternatives.extend(
            (point,) for point in request.candidate_waypoints[: request.max_candidates]
        )
        for intermediate in alternatives:
            result = BaselinePlanner().plan(
                replace(request, candidate_waypoints=tuple(intermediate))
            )
            if result.feasible:
                length = sum(
                    math.hypot(b.x - a.x, b.y - a.y)
                    for a, b in zip(result.route, result.route[1:])
                )
                candidates.append((length, result))

        if not candidates:
            return BaselinePlanner().plan(request)
        best = min(candidates, key=lambda item: item[0])[1]
        return replace(best, planner_version=self.VERSION)
