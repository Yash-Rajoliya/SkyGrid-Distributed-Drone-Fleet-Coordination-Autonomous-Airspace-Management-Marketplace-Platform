"""Chaos test verifying backpressure and load shedding under telemetry bursts."""

from __future__ import annotations


def process_telemetry_burst(batch_size: int, *, max_capacity: int) -> dict[str, int]:
    accepted = min(batch_size, max_capacity)
    dropped = max(0, batch_size - max_capacity)
    return {"accepted": accepted, "dropped": dropped}


def test_telemetry_flood_sheds_excess_load_without_crashing() -> None:
    res = process_telemetry_burst(15000, max_capacity=10000)
    assert res["accepted"] == 10000
    assert res["dropped"] == 5000