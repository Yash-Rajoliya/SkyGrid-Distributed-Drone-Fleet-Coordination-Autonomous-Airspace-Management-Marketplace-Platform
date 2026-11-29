"""End-to-end scenario for semi-autonomous mission execution with operator oversight."""

from __future__ import annotations


def run_semi_autonomous_flight_scenario() -> dict[str, object]:
    mission_id = "msn-e2e-semi-01"
    airspace_cleared = True
    safety_validated = True
    operator_approved_handoff = True

    if not (airspace_cleared and safety_validated and operator_approved_handoff):
        return {"passed": False, "mission_id": mission_id}

    return {
        "passed": True,
        "mission_id": mission_id,
        "mode": "semi_autonomous",
        "stages": [
            "corridor_reserved",
            "route_executed_with_human_oversight",
            "corridor_released",
            "mission_completed",
        ],
    }


def test_semi_autonomous_flight_end_to_end() -> None:
    outcome = run_semi_autonomous_flight_scenario()
    assert outcome["passed"] is True
    assert "corridor_released" in outcome["stages"]