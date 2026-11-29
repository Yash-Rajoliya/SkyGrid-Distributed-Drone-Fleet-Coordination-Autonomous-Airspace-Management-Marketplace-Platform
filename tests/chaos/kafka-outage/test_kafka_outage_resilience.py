"""Chaos test simulating Kafka broker outage, buffered replay, and full recovery state."""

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
        "published": published,
    }


def verify_recovery_state(*, remaining_buffer: list[str], published_ids: list[str], expected_ids: list[str]) -> bool:
    return (
        len(remaining_buffer) == 0
        and set(expected_ids).issubset(set(published_ids))
        and len(published_ids) == len(set(published_ids))
    )


def test_buffers_events_during_kafka_outage_and_verifies_full_recovery() -> None:
    expected = ["evt-1", "evt-2", "evt-3"]
    during_outage = simulate_kafka_outage(expected, broker_available=False)
    assert during_outage["buffered_count"] == 3
    assert during_outage["published_count"] == 0

    after_recovery = simulate_kafka_outage(during_outage["buffered"], broker_available=True)
    assert after_recovery["published_count"] == 3
    assert after_recovery["buffered_count"] == 0
    assert verify_recovery_state(
        remaining_buffer=after_recovery["buffered"],
        published_ids=after_recovery["published"],
        expected_ids=expected,
    )