"""Integration tests for mission workflow interaction with autonomy recommendations."""

from __future__ import annotations


def coordinate_mission_with_autonomy(
    *,
    mission_id: str,
    requested_mode: str,
    confidence: float,
    min_confidence: float,
    telemetry_fresh: bool,
) -> dict[str, object]:
    if not telemetry_fresh:
        return {
            "mission_id": mission_id,
            "execution_mode": "safe_hold",
            "autonomy_utilized": False,
            "reason": "stale_telemetry",
        }
    if requested_mode == "fully_autonomous" and confidence < min_confidence:
        return {
            "mission_id": mission_id,
            "execution_mode": "semi_autonomous",
            "autonomy_utilized": False,
            "reason": "low_confidence_downgrade",
        }
    return {
        "mission_id": mission_id,
        "execution_mode": requested_mode,
        "autonomy_utilized": requested_mode != "human_controlled",
        "reason": "nominal",
    }


def test_mission_autonomy_downgrade_and_freshness_gating() -> None:
    downgraded = coordinate_mission_with_autonomy(
        mission_id="msn-20",
        requested_mode="fully_autonomous",
        confidence=0.62,
        min_confidence=0.80,
        telemetry_fresh=True,
    )
    assert downgraded["execution_mode"] == "semi_autonomous"
    assert downgraded["reason"] == "low_confidence_downgrade"

    held = coordinate_mission_with_autonomy(
        mission_id="msn-21",
        requested_mode="fully_autonomous",
        confidence=0.95,
        min_confidence=0.80,
        telemetry_fresh=False,
    )
    assert held["execution_mode"] == "safe_hold"
    assert held["autonomy_utilized"] is False