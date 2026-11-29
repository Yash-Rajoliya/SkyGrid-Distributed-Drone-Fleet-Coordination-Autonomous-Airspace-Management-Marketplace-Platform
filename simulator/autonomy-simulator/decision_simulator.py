"""Autonomy decision evaluation simulator."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class AutonomyDecision:
    decision_id: str
    drone_id: str
    requested_mode: str
    granted_mode: str
    human_approval_required: bool
    approved: bool
    reason: str
    evaluated_at: str


def simulate_autonomy_decision(
    *,
    decision_id: str,
    drone_id: str,
    requested_mode: str,
    confidence_score: float,
    telemetry_fresh: bool = True,
    human_approved: bool = False,
    timestamp: datetime | None = None,
) -> AutonomyDecision:
    if not decision_id.strip() or not drone_id.strip():
        raise ValueError("decision_id and drone_id are required")
    if not (0.0 <= confidence_score <= 1.0):
        raise ValueError("confidence_score must be between 0.0 and 1.0")

    mode = requested_mode.strip().lower()
    allowed_modes = {"human_controlled", "semi_autonomous", "fully_autonomous"}
    if mode not in allowed_modes:
        raise ValueError(f"unsupported autonomy mode '{requested_mode}'")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc).isoformat()
    requires_approval = mode in {"semi_autonomous", "fully_autonomous"}

    if not telemetry_fresh:
        return AutonomyDecision(
            decision_id=decision_id.strip(),
            drone_id=drone_id.strip(),
            requested_mode=mode,
            granted_mode="human_controlled",
            human_approval_required=True,
            approved=False,
            reason="stale_telemetry_fallback_to_human_controlled",
            evaluated_at=ts,
        )

    if mode == "fully_autonomous" and (confidence_score < 0.85 or not human_approved):
        fallback = "semi_autonomous" if confidence_score >= 0.65 else "human_controlled"
        return AutonomyDecision(
            decision_id=decision_id.strip(),
            drone_id=drone_id.strip(),
            requested_mode=mode,
            granted_mode=fallback,
            human_approval_required=True,
            approved=False,
            reason="insufficient_confidence_or_missing_human_approval",
            evaluated_at=ts,
        )

    if mode == "semi_autonomous" and (confidence_score < 0.60 or not human_approved):
        return AutonomyDecision(
            decision_id=decision_id.strip(),
            drone_id=drone_id.strip(),
            requested_mode=mode,
            granted_mode="human_controlled",
            human_approval_required=True,
            approved=False,
            reason="semi_autonomous_requires_approval_and_confidence",
            evaluated_at=ts,
        )

    return AutonomyDecision(
        decision_id=decision_id.strip(),
        drone_id=drone_id.strip(),
        requested_mode=mode,
        granted_mode=mode,
        human_approval_required=requires_approval,
        approved=True,
        reason="autonomy_criteria_satisfied",
        evaluated_at=ts,
    )