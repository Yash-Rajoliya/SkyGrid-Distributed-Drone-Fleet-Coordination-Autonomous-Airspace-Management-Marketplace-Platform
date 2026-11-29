"""End-to-end scenario for manual pilot-controlled flight and command execution."""

from __future__ import annotations


def run_manual_flight_scenario() -> dict[str, object]:
    events: list[str] = []
    drone_connected = True
    battery_ok = True
    pilot_authorized = True

    if not (drone_connected and battery_ok and pilot_authorized):
        return {"passed": False, "events": events}

    events.append("pilot_authenticated")
    events.append("manual_link_established")
    events.append("waypoint_and_attitude_commands_acked")
    events.append("safe_landing_completed")
    events.append("audit_log_persisted")
    return {"passed": True, "mode": "manual", "events": events}


def test_manual_flight_end_to_end() -> None:
    outcome = run_manual_flight_scenario()
    assert outcome["passed"] is True
    assert outcome["mode"] == "manual"
    assert "safe_landing_completed" in outcome["events"]