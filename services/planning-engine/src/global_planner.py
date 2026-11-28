"""Global route candidate selection."""

from __future__ import annotations

from dataclasses import replace
import math

from battery_planner import BatteryModel, estimate_battery
from planner import BaselinePlanner, PlanningRequest, PlanningResult, validate_request


def _battery_model_from_request(request: PlanningRequest) -> BatteryModel | None:
    try:
        cap = float(request.metadata.get("battery_capacity_wh", ""))
        cruise = float(request.metadata.get("cruise_power_w", ""))
        climb = float(request.metadata.get("climb_extra_power_w", "0"))
        start_pct = float(request.metadata.get("starting_battery_pct", "100"))
        reserve_pct = float(
            request.metadata.get("reserve_pct", str(request.constraints.min_battery_reserve_pct))
        )
        safety = float(request.metadata.get("battery_safety_factor", "1.25"))
    except ValueError:
        return None
    if cap <= 0 or cruise < 0:
        return None
    return BatteryModel(
        usable_capacity_wh=cap,
        cruise_power_w=cruise,
        climb_extra_power_w=climb,
        reserve_pct=reserve_pct,
        safety_factor=safety,
    )


class GlobalPlanner:
    """Selects the shortest feasible route among supplied candidate sequences.

    Global graph construction and authoritative airspace querying are integration
    responsibilities and are intentionally not fabricated in this baseline.
    """

    VERSION = "global-candidate-1.0"

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        model = _battery_model_from_request(request)
        start_pct = float(request.metadata.get("starting_battery_pct", "100") or "100")

        if not request.candidate_waypoints:
            base = BaselinePlanner().plan(request)
            if base.feasible and model is not None:
                est = estimate_battery(list(base.route), start_pct, model)
                if not est.feasible:
                    return replace(
                        base,
                        feasible=False,
                        violations=(*base.violations, "route is battery-infeasible"),
                        planner_version=self.VERSION,
                    )
            return replace(base, planner_version=self.VERSION)

        # Treat each candidate waypoint as an optional direct intermediate.
        options: list[tuple] = [()]
        options.extend(
            (waypoint,) for waypoint in request.candidate_waypoints[: request.max_candidates]
        )
        feasible: list[tuple[float, PlanningResult]] = []

        for intermediate in options:
            candidate = replace(request, candidate_waypoints=tuple(intermediate))
            result = BaselinePlanner().plan(candidate)
            if result.feasible:
                if model is not None:
                    est = estimate_battery(list(result.route), start_pct, model)
                    if not est.feasible:
                        continue
                distance = sum(
                    math.hypot(b.x - a.x, b.y - a.y)
                    for a, b in zip(result.route, result.route[1:])
                )
                feasible.append((distance, result))

        if not feasible:
            baseline = BaselinePlanner().plan(request)
            violations = list(baseline.violations)
            if not violations:
                violations.append("no feasible candidate route found")
            return replace(
                baseline,
                feasible=False,
                violations=tuple(dict.fromkeys(violations)),
                planner_version=self.VERSION,
            )

        best = min(feasible, key=lambda item: (item[0], len(item[1].route)))[1]
        return replace(best, planner_version=self.VERSION)