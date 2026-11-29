"""Deterministic state replay over ordered timeline events."""

from __future__ import annotations

from dataclasses import dataclass

from timeline import TimelineEvent, parse_timestamp_utc


@dataclass(frozen=True)
class ReplayStep:
    step: int
    event_id: str
    timestamp: str
    event_type: str
    subject_id: str
    state_snapshot: dict[str, object]


@dataclass(frozen=True)
class ReplayResult:
    total_events: int
    steps_replayed: int
    final_state: dict[str, object]
    steps: list[ReplayStep]


def replay_timeline(
    events: list[TimelineEvent],
    *,
    max_steps: int | None = None,
) -> ReplayResult:
    if max_steps is not None and max_steps < 0:
        raise ValueError("max_steps must be non-negative")

    limit = len(events) if max_steps is None else min(len(events), max_steps)
    subjects: dict[str, dict[str, object]] = {}
    steps: list[ReplayStep] = []
    high_water_ts: float | None = None
    clamped_timestamp_events = 0
    incomplete_events = 0

    for idx in range(limit):
        ev = events[idx]
        subject_key = ev.subject_id.strip() or "unassigned-subject"

        try:
            ev_ts = parse_timestamp_utc(ev.timestamp).timestamp()
            if high_water_ts is not None and ev_ts < high_water_ts:
                ev_ts = high_water_ts
                clamped_timestamp_events += 1
            else:
                high_water_ts = ev_ts
            effective_ts = ev_ts
        except ValueError:
            effective_ts = high_water_ts if high_water_ts is not None else 0.0
            clamped_timestamp_events += 1
            incomplete_events += 1

        subj_state = dict(subjects.get(subject_key, {}))
        subj_state["last_event_id"] = ev.event_id or f"missing-id-{idx}"
        subj_state["last_event_type"] = ev.event_type or "unknown"
        subj_state["last_timestamp"] = ev.timestamp
        subj_state["last_effective_ts"] = effective_ts
        subj_state["event_count"] = int(subj_state.get("event_count", 0)) + 1

        has_known_field = False
        if "batteryPercent" in ev.payload and ev.payload["batteryPercent"] is not None:
            subj_state["battery_percent"] = ev.payload["batteryPercent"]
            has_known_field = True
        if "position" in ev.payload and isinstance(ev.payload["position"], dict):
            subj_state["position"] = dict(ev.payload["position"])
            has_known_field = True
        if not has_known_field:
            incomplete_events += 1
            subj_state["incomplete_sequence"] = True

        subjects[subject_key] = subj_state

        snapshot: dict[str, object] = {
            "replayed_events": idx + 1,
            "clamped_timestamp_events": clamped_timestamp_events,
            "incomplete_events": incomplete_events,
            "subjects": {k: dict(v) for k, v in sorted(subjects.items())},
        }
        steps.append(
            ReplayStep(
                step=idx + 1,
                event_id=ev.event_id,
                timestamp=ev.timestamp,
                event_type=ev.event_type,
                subject_id=subject_key,
                state_snapshot=snapshot,
            )
        )

    final_state: dict[str, object] = {
        "replayed_events": len(steps),
        "clamped_timestamp_events": clamped_timestamp_events,
        "incomplete_events": incomplete_events,
        "subjects": {k: dict(v) for k, v in sorted(subjects.items())},
    }

    return ReplayResult(
        total_events=len(events),
        steps_replayed=len(steps),
        final_state=final_state,
        steps=steps,
    )