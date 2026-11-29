"""Deterministic timeline sorting and deduplication for simulation events."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime


@dataclass(frozen=True)
class TimelineEvent:
    event_id: str
    timestamp: str
    event_type: str
    subject_id: str
    payload: dict[str, object]

    def parsed_ts(self) -> float:
        iso = self.timestamp.replace("Z", "+00:00")
        return datetime.fromisoformat(iso).timestamp()


def build_timeline(raw_events: list[dict[str, object]]) -> list[TimelineEvent]:
    deduped: dict[str, TimelineEvent] = {}

    for raw in raw_events:
        event_id = str(raw.get("eventId") or raw.get("event_id") or "").strip()
        ts = str(raw.get("timestamp") or raw.get("occurredAt") or "").strip()
        if not event_id or not ts:
            continue

        event_type = str(raw.get("eventType") or raw.get("event_type") or "unknown").strip()
        subject_id = str(
            raw.get("droneId")
            or raw.get("drone_id")
            or raw.get("missionId")
            or raw.get("subject_id")
            or "system"
        ).strip()

        deduped[event_id] = TimelineEvent(
            event_id=event_id,
            timestamp=ts,
            event_type=event_type,
            subject_id=subject_id,
            payload=dict(raw),
        )

    ordered = sorted(deduped.values(), key=lambda ev: (ev.parsed_ts(), ev.event_id))
    return ordered