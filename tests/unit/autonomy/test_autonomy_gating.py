"""Unit tests for autonomy confidence gating, human takeover, and emergency preemption."""

from __future__ import annotations


def decide_autonomy_action(
    *,
    requested_mode: str,
    confidence: float,
    threshold: float,
    human_takeover_active: bool,
    emergency_active: bool,
    telemetry_stale: bool,
) -> dict[str, object]:
    if emergency_active:
        return {"mode": "emergency_hold", "approved": False, "reason": "emergency_preemption"}
    if human_takeover_active:
        return {"mode": "human_controlled", "approved": False, "reason": "human_takeover_active"}
    if telemetry_stale:
        return {"mode": "safe_fallback", "approved": False, "reason": "stale_telemetry"}
    if confidence < threshold:
        return {"mode": "human_review", "approved": False, "reason": "below_confidence_threshold"}
    return {"mode": requested_mode, "approved": True, "reason": "approved"}


def test_emergency_and_takeover_override_autonomy() -> None:
    emg = decide_autonomy_action(
        requested_mode="fully_autonomous",
        confidence=0.99,
        threshold=0.80,
        human_takeover_active=True,
        emergency_active=True,
        telemetry_stale=False,
    )
    assert emg["mode"] == "emergency_hold"
    assert emg["approved"] is False

    takeover = decide_autonomy_action(
        requested_mode="fully_autonomous",
        confidence=0.95,
        threshold=0.80,
        human_takeover_active=True,
        emergency_active=False,
        telemetry_stale=False,
    )
    assert takeover["mode"] == "human_controlled"
    assert takeover["approved"] is False


def test_stale_telemetry_and_low_confidence_fallback() -> None:
    stale = decide_autonomy_action(
        requested_mode="semi_autonomous",
        confidence=0.90,
        threshold=0.75,
        human_takeover_active=False,
        emergency_active=False,
        telemetry_stale=True,
    )
    assert stale["mode"] == "safe_fallback"

    low_conf = decide_autonomy_action(
        requested_mode="fully_autonomous",
        confidence=0.60,
        threshold=0.85,
        human_takeover_active=False,
        emergency_active=False,
        telemetry_stale=False,
    )
    assert low_conf["mode"] == "human_review"
    assert low_conf["approved"] is False