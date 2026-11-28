"""Regional planning policy with explicit region-scoped request validation."""

from dataclasses import replace

from planner import (
    BaselinePlanner,
    PlanningError,
    PlanningRequest,
    PlanningResult,
    validate_request,
)


class RegionalPlanner:
    VERSION = "regional-1.0"

    def __init__(self, allowed_regions: set[str]) -> None:
        self._allowed_regions = frozenset(r.strip() for r in allowed_regions if r.strip())

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        region = request.region_id.strip()
        if not region or region not in self._allowed_regions:
            raise PlanningError("request region is not served by this planner instance")
        result = BaselinePlanner().plan(request)
        return replace(result, planner_version=self.VERSION)