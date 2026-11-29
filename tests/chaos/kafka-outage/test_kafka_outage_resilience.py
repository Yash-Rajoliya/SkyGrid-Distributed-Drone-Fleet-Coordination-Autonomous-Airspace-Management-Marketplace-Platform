"""Chaos test simulating Kafka broker outage and buffered telemetry/event recovery."""

from __future__ import annotations


def simulate_kafka_outage(events: list[str], *, broker_available: bool) -> dict[str, object]:
    buffered: list[str] = []
    published: list[str] = []

    for ev in events:
        if broker_available:
            published.append(ev)
        else:
            buffered.append(ev)

    return {
        "buffered_count": len(buffered),
        "published_count": len(published),
        "buffered": buffered,
    }


def test_buffers_events_during_kafka_outage_and_replays_on_recovery() -> None:
    during_outage = simulate_kafka_outage(["evt-1", "evt-2", "evt-3"], broker_available=False)
    assert during_outage["buffered_count"] == 3
    assert during_outage["published_count"] == 0

    after_recovery = simulate_kafka_outage(during_outage["buffered"], broker_available=True)
    assert after_recovery["published_count"] == 3
    assert after_recovery["buffered_count"] == 0