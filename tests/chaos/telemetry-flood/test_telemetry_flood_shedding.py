"""Chaos test verifying backpressure shedding and post-burst queue recovery."""

from __future__ import annotations


def process_telemetry_burst(
    batch_size: int,
    *,
    max_capacity: int,
    queued_backlog: int = 0,
    drain_rate: int = 5000,
) -> dict[str, int]:
    accepted = min(batch_size, max_capacity)
    dropped = max(0, batch_size - max_capacity)
    new_backlog = max(0, queued_backlog + accepted - drain_rate)
    return {
        "accepted": accepted,
        "dropped": dropped,
        "backlog": new_backlog,
        "recovered": new_backlog == 0,
    }


def test_telemetry_flood_sheds_load_and_tracks_recovery_drain() -> None:
    burst = process_telemetry_burst(15000, max_capacity=10000, queued_backlog=0, drain_rate=6000)
    assert burst["accepted"] == 10000
    assert burst["dropped"] == 5000
    assert burst["backlog"] == 4000
    assert burst["recovered"] is False

    drained = process_telemetry_burst(0, max_capacity=10000, queued_backlog=burst["backlog"], drain_rate=4000)
    assert drained["backlog"] == 0
    assert drained["recovered"] is True