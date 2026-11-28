
"""Optional reinforcement-learning candidate adapter.

The model may propose candidates only. Its output is revalidated by deterministic
route constraints; this module does not load or execute an untrusted model.
"""

from __future__ import annotations

from dataclasses import replace
from typing import Protocol

from planner import (
    BaselinePlanner,
    PlanningError,
    PlanningRequest,
    PlanningResult,
    validate_request,
)


class CandidatePolicy(Protocol):
    def propose(self, request: PlanningRequest) -> tuple:
        """Return a sequence of candidate waypoints; never issue flight commands."""
        ...


class RLPlanner:
    VERSION = "rl-adapter-1.0"

    def __init__(self, policy: CandidatePolicy) -> None:
        self._policy = policy

    def plan(self, request: PlanningRequest) -> PlanningResult:
        validate_request(request)
        proposed = self._policy.propose(request)
        if not isinstance(proposed, (list, tuple)):
            raise PlanningError("policy must return a list or tuple of waypoints")
        if len(proposed) > request.max_candidates:
            raise PlanningError("policy returned too many candidate waypoints")

        candidate_request = replace(request, candidate_waypoints=tuple(proposed))
        result = BaselinePlanner().plan(candidate_request)
        return replace(result, planner_version=self.VERSION, advisory_only=True)
