"""Unit tests for telemetry event normalization, deduplication, and staleness detection."""

from __future__ import annotations

from datetime import datetime, timezone


def normalize_telemetry_batch(
    raw_events: list[dict[str, object]],
    *,
    reference_now: datetime,
    max_age_seconds: float = 5.0,
) -> list[dict[str, object]]:
    by_id: dict[str, dict[str, object]] = {}
    for ev in raw_events:
        event_id = str(ev.get("event_id") or ev.get("eventId") or "").strip()
        drone_id = str(ev.get("drone_id") or ev.get("droneId") or "").strip()
        ts_raw = ev.get("timestamp")
        if not event_id or not drone_id or not isinstance(ts_raw, str):
            continue
        ts = datetime.fromisoformat(ts_raw.replace("Z", "+00:00")).astimezone(timezone.utc)
        age_sec = (reference_now.astimezone(timezone.utc) - ts).total_seconds()
        by_id[event_id] = {
            "event_id": event_id,
            "drone_id": drone_id,
            "timestamp": ts.isoformat(),
            "stale": age_sec > max_age_seconds,
        }
    return sorted(by_id.values(), key=lambda item: (item["timestamp"], item["event_id"]))


def test_deduplicates_sorts_and_flags_stale_telemetry() -> None:
    now = datetime(2026, 11, 29, 0, 0, 10, tzinfo=timezone.utc)
    events = [
        {"eventId": "e-2", "droneId": "d-1", "timestamp": "2026-11-29T00:00:08Z"},
        {"eventId": "e-1", "droneId": "d-1", "timestamp": "2026-11-29T00:00:01Z"},
        {"eventId": "e-2", "droneId": "d-1", "timestamp": "2026-11-29T00:00:08Z"},
    ]
    result = normalize_telemetry_batch(events, reference_now=now, max_age_seconds=5.0)
    assert [r["event_id"] for r in result] == ["e-1", "e-2"]
    assert result[0]["stale"] is True
    assert result[1]["stale"] is False