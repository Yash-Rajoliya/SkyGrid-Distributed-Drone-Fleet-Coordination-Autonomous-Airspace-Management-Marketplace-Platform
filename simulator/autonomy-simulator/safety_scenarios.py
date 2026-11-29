"""Safety scenario presets for autonomy and fail-safe testing."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class SafetyScenario:
    name: str
    trigger_signal: str
    severity: int
    recommended_action: str
    requires_emergency_approval: bool


SAFETY_SCENARIOS: dict[str, SafetyScenario] = {
    "geofence_boundary_approach": SafetyScenario(
        name="geofence_boundary_approach",
        trigger_signal="GEOFENCE_BREACH",
        severity=8,
        recommended_action="hold_position",
        requires_emergency_approval=True,
    ),
    "low_battery_return": SafetyScenario(
        name="low_battery_return",
        trigger_signal="LOW_BATTERY_CRITICAL",
        severity=8,
        recommended_action="return_to_home",
        requires_emergency_approval=True,
    ),
    "storm_cell_encroachment": SafetyScenario(
        name="storm_cell_encroachment",
        trigger_signal="WEATHER_DEGRADED",
        severity=7,
        recommended_action="replan_or_hold",
        requires_emergency_approval=False,
    ),
    "traffic_conflict_resolution": SafetyScenario(
        name="traffic_conflict_resolution",
        trigger_signal="CONFLICT_DETECTED",
        severity=9,
        recommended_action="emergency_land",
        requires_emergency_approval=True,
    ),
}


def get_safety_scenario(name: str) -> SafetyScenario:
    key = name.strip().lower()
    if key not in SAFETY_SCENARIOS:
        available = ", ".join(sorted(SAFETY_SCENARIOS))
        raise ValueError(f"unknown safety scenario '{name}'; expected one of: {available}")
    return SAFETY_SCENARIOS[key]