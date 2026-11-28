
"""Global route candidate selection."""

from __future__ import annotations

from dataclasses import replace
import math

from planner import BaselinePlanner, PlanningRequest, PlanningResult, validate_request


class GlobalPlanner:
    """Selects the shortest feasible route among supplied candidate sequences.

    Global graph construction and authoritative airspace querying are integration
    responsibilities and are intentionally not fabricated in this baseline.
    """

    VERSION = "global-candidate-1.0"

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        if not request.candidate_waypoints:
            return BaselinePlanner().plan(request)

        # Treat each candidate waypoint as an optional direct intermediate.
        options = [()]
        options.extend((waypoint,) for waypoint in request.candidate_waypoints[: request.max_candidates])
        feasible: list[tuple[float, PlanningResult]] = []

        for intermediate in options:
            candidate = replace(request, candidate_waypoints=tuple(intermediate))
            result = BaselinePlanner().plan(candidate)
            if result.feasible:
                distance = sum(
                    math.hypot(b.x - a.x, b.y - a.y)
                    for a, b in zip(result.route, result.route[1:])
                )
                feasible.append((distance, result))

        if not feasible:
            baseline = BaselinePlanner().plan(request)
            return replace(
                baseline,
                feasible=False,
                violations=baseline.violations or ("no feasible candidate route found",),
                planner_version=self.VERSION,
            )

        best = min(feasible, key=lambda item: (item[0], len(item[1].route)))[1]
        return replace(best, planner_version=self.VERSION)
