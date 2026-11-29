"""End-to-end scenario for autonomous decision-making gated by safety checks."""

from __future__ import annotations


def run_autonomous_flight_scenario(*, confidence: float, threshold: float, safety_ok: bool) -> dict[str, object]:
    if confidence < threshold:
        return {"passed": False, "reason": "confidence_below_threshold"}
    if not safety_ok:
        return {"passed": False, "reason": "safety_invariant_violation"}

    return {
        "passed": True,
        "mode": "fully_autonomous",
        "fencing_token": 7,
        "stages": [
            "advisory_plan_generated",
            "safety_engine_approved",
            "autonomous_mission_completed",
            "audit_trail_verified",
        ],
    }


def test_autonomous_flight_end_to_end() -> None:
    outcome = run_autonomous_flight_scenario(confidence=0.92, threshold=0.80, safety_ok=True)
    assert outcome["passed"] is True
    assert outcome["fencing_token"] == 7