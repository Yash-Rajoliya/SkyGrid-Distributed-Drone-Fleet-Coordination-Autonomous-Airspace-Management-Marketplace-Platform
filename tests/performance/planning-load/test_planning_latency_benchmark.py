"""Benchmark harness for route planning latency percentiles."""

from __future__ import annotations


def percentile_nearest_rank(samples: list[float], pct: float) -> float:
    ordered = sorted(samples)
    if not ordered:
        return 0.0
    idx = max(0, min(len(ordered) - 1, int(round((pct / 100.0) * (len(ordered) - 1)))))
    return ordered[idx]


def test_planning_latency_percentiles() -> None:
    latencies_ms = [12.0, 15.0, 18.0, 22.0, 45.0, 19.0, 16.0, 25.0, 30.0, 20.0]
    p95 = percentile_nearest_rank(latencies_ms, 95)
    assert p95 >= 30.0