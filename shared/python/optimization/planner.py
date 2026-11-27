"""
Simple deterministic candidate-to-task assignment.

For large-scale optimization, replace or augment this with
an LP, MILP, or domain-specific optimization solver.
"""

from dataclasses import dataclass
from typing import Iterable


@dataclass(frozen=True)
class Candidate:
    candidate_id: str
    capacity: float
    cost: float
    score: float = 0.0


@dataclass(frozen=True)
class Assignment:
    task_id: str
    candidate_id: str
    units: float
    estimated_cost: float


def greedy_assign(
    task_id: str,
    units: float,
    candidates: Iterable[Candidate],
) -> Assignment:
    if not task_id:
        raise ValueError("task_id is required")

    if units <= 0:
        raise ValueError("units must be positive")

    feasible = [
        candidate
        for candidate in candidates
        if candidate.capacity >= units
        and candidate.cost >= 0
    ]

    if not feasible:
        raise ValueError(
            "no feasible candidate for requested units"
        )

    chosen = min(
        feasible,
        key=lambda candidate: (
            candidate.cost
            / max(candidate.score, 1e-9),
            candidate.cost,
            candidate.candidate_id,
        ),
    )

    return Assignment(
        task_id=task_id,
        candidate_id=chosen.candidate_id,
        units=units,
        estimated_cost=units * chosen.cost,
    )