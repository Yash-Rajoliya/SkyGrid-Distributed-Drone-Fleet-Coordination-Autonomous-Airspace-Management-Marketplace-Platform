
"""Regional planning policy with explicit region-scoped request validation."""

from dataclasses import replace

from planner import BaselinePlanner, PlanningRequest, PlanningResult, PlanningError


class RegionalPlanner:
    VERSION = "regional-1.0"

    def __init__(self, allowed_regions: set[str]) -> None:
        self._allowed_regions = frozenset(allowed_regions)

    def plan(self, request: PlanningRequest) -> PlanningResult:
        if not request.region_id or request.region_id not in self._allowed_regions:
            raise PlanningError("request region is not served by this planner instance")
        result = BaselinePlanner().plan(request)
        return replace(result, planner_version=self.VERSION)
