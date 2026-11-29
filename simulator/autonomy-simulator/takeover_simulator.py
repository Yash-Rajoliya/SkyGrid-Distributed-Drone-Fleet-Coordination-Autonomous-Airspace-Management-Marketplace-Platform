"""Human takeover session and fencing simulation."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class TakeoverSimulationResult:
    session_id: str
    drone_id: str
    operator_id: str
    fencing_token: int
    state: str  # acquired | rejected | released
    reason: str
    occurred_at: str


def simulate_takeover_cycle(
    *,
    session_id: str,
    drone_id: str,
    operator_id: str,
    fencing_token: int,
    previous_fencing_token: int = 0,
    release_after_acquire: bool = False,
    timestamp: datetime | None = None,
) -> list[TakeoverSimulationResult]:
    if not session_id.strip() or not drone_id.strip() or not operator_id.strip():
        raise ValueError("session_id, drone_id, and operator_id are required")
    if fencing_token <= 0:
        raise ValueError("fencing_token must be positive")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc).isoformat()
    if fencing_token <= previous_fencing_token:
        return [
            TakeoverSimulationResult(
                session_id=session_id.strip(),
                drone_id=drone_id.strip(),
                operator_id=operator_id.strip(),
                fencing_token=fencing_token,
                state="rejected",
                reason="stale_or_non_monotonic_fencing_token",
                occurred_at=ts,
            )
        ]

    events = [
        TakeoverSimulationResult(
            session_id=session_id.strip(),
            drone_id=drone_id.strip(),
            operator_id=operator_id.strip(),
            fencing_token=fencing_token,
            state="acquired",
            reason="human_control_acquired",
            occurred_at=ts,
        )
    ]

    if release_after_acquire:
        events.append(
            TakeoverSimulationResult(
                session_id=session_id.strip(),
                drone_id=drone_id.strip(),
                operator_id=operator_id.strip(),
                fencing_token=fencing_token,
                state="released",
                reason="operator_released_takeover",
                occurred_at=ts,
            )
        )

    return events