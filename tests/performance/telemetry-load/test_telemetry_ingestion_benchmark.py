"""Benchmark harness for sustained telemetry event ingestion throughput."""

from __future__ import annotations


def simulate_telemetry_ingestion_rate(*, workers: int, events_per_worker: int) -> dict[str, int]:
    total_events = workers * events_per_worker
    return {"workers": workers, "total_events": total_events}


def test_telemetry_load_calculation() -> None:
    res = simulate_telemetry_ingestion_rate(workers=8, events_per_worker=2500)
    assert res["total_events"] == 20000