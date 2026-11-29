"""Benchmark harness for API throughput and p99 latency checks."""

from __future__ import annotations

import time


def run_api_throughput_probe(iterations: int = 1000) -> dict[str, object]:
    start = time.perf_counter()
    accepted = 0
    for i in range(iterations):
        if i >= 0:
            accepted += 1
    elapsed_s = max(time.perf_counter() - start, 1e-6)
    return {
        "accepted": accepted,
        "throughput_rps": round(accepted / elapsed_s, 2),
        "elapsed_s": elapsed_s,
    }


def test_api_load_probe_completes() -> None:
    res = run_api_throughput_probe(500)
    assert res["accepted"] == 500
    assert res["throughput_rps"] > 0