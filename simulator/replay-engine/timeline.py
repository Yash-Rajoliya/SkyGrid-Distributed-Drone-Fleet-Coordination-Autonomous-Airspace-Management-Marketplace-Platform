"""Deterministic timeline sorting, timestamp normalization, and deduplication."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class TimelineEvent:
    event_id: str
    timestamp: str
    event_type: str
    subject_id: str
    payload: dict[str, object]
    sequence: int = 0

    def parsed_ts(self) -> float:
        return parse_timestamp_utc(self.timestamp).timestamp()


def parse_timestamp_utc(raw_ts: object) -> datetime:
    if isinstance(raw_ts, datetime):
        dt = raw_ts
    elif isinstance(raw_ts, (int, float)) and not isinstance(raw_ts, bool):
        return datetime.fromtimestamp(float(raw_ts), tz=timezone.utc)
    elif isinstance(raw_ts, str):
        cleaned = raw_ts.strip()
        if not cleaned:
            raise ValueError("empty timestamp")
        if cleaned.endswith("Z") or cleaned.endswith("z"):
            cleaned = cleaned[:-1] + "+00:00"
        dt = datetime.fromisoformat(cleaned)
    else:
        raise ValueError("unsupported timestamp type")

    if dt.tzinfo is None:
        return dt.replace(tzinfo=timezone.utc)
    return dt.astimezone(timezone.utc)


def _extract_sequence(raw: dict[str, object], fallback: int) -> int:
    for key in ("sequence", "seq", "offset", "step"):
        val = raw.get(key)
        if isinstance(val, int) and not isinstance(val, bool) and val >= 0:
            return val
    return fallback


def build_timeline(raw_events: list[dict[str, object]]) -> list[TimelineEvent]:
    deduped: dict[str, TimelineEvent] = {}

    for idx, raw in enumerate(raw_events):
        if not isinstance(raw, dict):
            continue

        event_id = str(raw.get("eventId") or raw.get("event_id") or raw.get("id") or "").strip()
        raw_ts = raw.get("timestamp") or raw.get("occurredAt") or raw.get("observedAt")
        if not event_id or raw_ts is None:
            continue

        try:
            normalized_dt = parse_timestamp_utc(raw_ts)
        except ValueError:
            continue

        event_type = str(
            raw.get("eventType") or raw.get("event_type") or raw.get("type") or "unknown"
        ).strip() or "unknown"

        subject_id = str(
            raw.get("droneId")
            or raw.get("drone_id")
            or raw.get("missionId")
            or raw.get("mission_id")
            or raw.get("subject_id")
            or "unassigned-subject"
        ).strip() or "unassigned-subject"

        seq = _extract_sequence(raw, idx)
        deduped[event_id] = TimelineEvent(
            event_id=event_id,
            timestamp=normalized_dt.isoformat(),
            event_type=event_type,
            subject_id=subject_id,
            payload=dict(raw),
            sequence=seq,
        )

    ordered = sorted(
        deduped.values(),
        key=lambda ev: (ev.parsed_ts(), ev.sequence, ev.event_id),
    )
    return ordered