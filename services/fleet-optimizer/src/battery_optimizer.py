
"""Battery feasibility estimates for candidate fleet assignments."""

from __future__ import annotations

from dataclasses import dataclass
import math


@dataclass(frozen=True)
class BatteryProfile:
    current_pct: float
    estimated_mission_consumption_pct: float
    return_reserve_pct: float
    uncertainty_margin_pct: float = 5.0


@dataclass(frozen=True)
class BatteryDecision:
    feasible: bool
    estimated_remaining_pct: float
    required_reserve_pct: float
    reason: str


def evaluate_battery(profile: BatteryProfile) -> BatteryDecision:
    values = (
        profile.current_pct,
        profile.estimated_mission_consumption_pct,
        profile.return_reserve_pct,
        profile.uncertainty_margin_pct,
    )
    if not all(math.isfinite(v) for v in values):
        raise ValueError("battery values must be finite")
    if not 0 <= profile.current_pct <= 100:
        raise ValueError("current battery must be in [0, 100]")
    if profile.estimated_mission_consumption_pct < 0:
        raise ValueError("estimated consumption cannot be negative")
    if not 0 <= profile.return_reserve_pct <= 100:
        raise ValueError("return reserve must be in [0, 100]")
    if not 0 <= profile.uncertainty_margin_pct <= 100:
        raise ValueError("uncertainty margin must be in [0, 100]")

    remaining = profile.current_pct - profile.estimated_mission_consumption_pct
    reserve = profile.return_reserve_pct + profile.uncertainty_margin_pct
    feasible = remaining >= reserve
    return BatteryDecision(
        feasible=feasible,
        estimated_remaining_pct=remaining,
        required_reserve_pct=reserve,
        reason="battery budget satisfied" if feasible else "insufficient battery reserve",
    )
