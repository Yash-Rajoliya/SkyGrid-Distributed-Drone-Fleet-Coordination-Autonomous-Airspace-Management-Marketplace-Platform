"""Local route candidate selection for short-horizon replanning."""

from __future__ import annotations

from dataclasses import replace
import math

from battery_planner import estimate_battery
from global_planner import _battery_model_from_request
from planner import BaselinePlanner, PlanningRequest, PlanningResult, validate_request


class LocalPlanner:
    VERSION = "local-candidate-1.0"

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        model = _battery_model_from_request(request)
        start_pct = float(request.metadata.get("starting_battery_pct", "100") or "100")

        candidates: list[tuple[float, PlanningResult]] = []

        # Compare direct path with one-intermediate alternatives.
        alternatives: list[tuple] = [()]
        alternatives.extend(
            (point,) for point in request.candidate_waypoints[: request.max_candidates]
        )
        for intermediate in alternatives:
            result = BaselinePlanner().plan(
                replace(request, candidate_waypoints=tuple(intermediate))
            )
            if result.feasible:
                if model is not None:
                    est = estimate_battery(list(result.route), start_pct, model)
                    if not est.feasible:
                        continue
                length = sum(
                    math.hypot(b.x - a.x, b.y - a.y)
                    for a, b in zip(result.route, result.route[1:])
                )
                candidates.append((length, result))

        if not candidates:
            base = BaselinePlanner().plan(request)
            violations = list(base.violations)
            if base.feasible and model is not None:
                violations.append("no battery-feasible local candidate found")
            return replace(
                base,
                feasible=False if violations else base.feasible,
                violations=tuple(dict.fromkeys(violations)),
                planner_version=self.VERSION,
            )
        best = min(candidates, key=lambda item: item[0])[1]
        return replace(best, planner_version=self.VERSION)