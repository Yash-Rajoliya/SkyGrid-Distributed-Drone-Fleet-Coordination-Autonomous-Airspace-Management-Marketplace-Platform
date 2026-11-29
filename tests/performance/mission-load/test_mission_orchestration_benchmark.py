"""Benchmark harness for concurrent mission scheduling and completion metrics."""

from __future__ import annotations


def evaluate_mission_batch(*, submitted: int, completed: int, failed: int) -> dict[str, float]:
    completion_ratio = completed / max(submitted, 1)
    failure_ratio = failed / max(submitted, 1)
    return {
        "completion_ratio": round(completion_ratio, 4),
        "failure_ratio": round(failure_ratio, 4),
    }


def test_mission_batch_metrics() -> None:
    metrics = evaluate_mission_batch(submitted=200, completed=196, failed=4)
    assert metrics["completion_ratio"] == 0.98
    assert metrics["failure_ratio"] == 0.02