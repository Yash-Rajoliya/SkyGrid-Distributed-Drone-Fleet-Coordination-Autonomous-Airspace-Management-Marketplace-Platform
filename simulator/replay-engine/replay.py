"""Deterministic state replay over ordered timeline events."""

from __future__ import annotations

from dataclasses import dataclass

from timeline import TimelineEvent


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

    for idx in range(limit):
        ev = events[idx]
        subj_state = dict(subjects.get(ev.subject_id, {}))
        subj_state["last_event_id"] = ev.event_id
        subj_state["last_event_type"] = ev.event_type
        subj_state["last_timestamp"] = ev.timestamp
        subj_state["event_count"] = int(subj_state.get("event_count", 0)) + 1

        if "batteryPercent" in ev.payload:
            subj_state["battery_percent"] = ev.payload["batteryPercent"]
        if "position" in ev.payload:
            subj_state["position"] = ev.payload["position"]

        subjects[ev.subject_id] = subj_state

        snapshot: dict[str, object] = {
            "replayed_events": idx + 1,
            "subjects": {k: dict(v) for k, v in sorted(subjects.items())},
        }
        steps.append(
            ReplayStep(
                step=idx + 1,
                event_id=ev.event_id,
                timestamp=ev.timestamp,
                event_type=ev.event_type,
                subject_id=ev.subject_id,
                state_snapshot=snapshot,
            )
        )

    final_state: dict[str, object] = {
        "replayed_events": len(steps),
        "subjects": {k: dict(v) for k, v in sorted(subjects.items())},
    }

    return ReplayResult(
        total_events=len(events),
        steps_replayed=len(steps),
        final_state=final_state,
        steps=steps,
    )