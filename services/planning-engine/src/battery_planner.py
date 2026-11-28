"""Conservative battery-budget estimate for candidate routes."""

from __future__ import annotations

from dataclasses import dataclass
import math

from constraints import Point4D, validate_battery_reserve


@dataclass(frozen=True)
class BatteryModel:
    usable_capacity_wh: float
    cruise_power_w: float
    climb_extra_power_w: float
    reserve_pct: float = 20.0
    safety_factor: float = 1.25


@dataclass(frozen=True)
class BatteryEstimate:
    distance_m: float
    duration_s: float
    estimated_energy_wh: float
    estimated_remaining_pct: float
    feasible: bool


def estimate_battery(
    route: list[Point4D],
    starting_pct: float,
    model: BatteryModel,
) -> BatteryEstimate:
    if len(route) < 2:
        raise ValueError("route requires at least two waypoints")
    values = (
        model.usable_capacity_wh,
        model.cruise_power_w,
        model.climb_extra_power_w,
        model.reserve_pct,
        model.safety_factor,
        starting_pct,
    )
    if not all(math.isfinite(v) for v in values):
        raise ValueError("battery model values must be finite")
    if (
        model.usable_capacity_wh <= 0
        or model.cruise_power_w < 0
        or model.climb_extra_power_w < 0
    ):
        raise ValueError("invalid battery model")
    if not 0 <= model.reserve_pct <= 100:
        raise ValueError("reserve_pct must be in [0, 100]")
    if model.safety_factor < 1:
        raise ValueError("safety factor must be at least 1")
    if not 0 <= starting_pct <= 100:
        raise ValueError("starting battery percentage must be in [0, 100]")

    distance = duration = energy = 0.0
    for a, b in zip(route, route[1:]):
        if not all(math.isfinite(v) for v in (a.x, a.y, a.altitude_m, a.time_s, b.x, b.y, b.altitude_m, b.time_s)):
            raise ValueError("route waypoints must be finite")
        dt = b.time_s - a.time_s
        if dt <= 0:
            raise ValueError("route times must strictly increase")
        horizontal = math.hypot(b.x - a.x, b.y - a.y)
        distance += horizontal
        duration += dt
        climb = max(0.0, b.altitude_m - a.altitude_m)
        energy += (model.cruise_power_w * dt + model.climb_extra_power_w * climb) / 3600.0

    energy *= model.safety_factor
    consumed_pct = (energy / model.usable_capacity_wh) * 100.0
    remaining = max(0.0, starting_pct - consumed_pct)
    feasible = (starting_pct - consumed_pct) >= model.reserve_pct
    return BatteryEstimate(
        distance_m=distance,
        duration_s=duration,
        estimated_energy_wh=energy,
        estimated_remaining_pct=remaining,
        feasible=feasible,
    )


def require_battery_reserve(estimate: BatteryEstimate, reserve_pct: float) -> None:
    validate_battery_reserve(estimate.estimated_remaining_pct, reserve_pct)
    if not estimate.feasible:
        raise ValueError("battery estimate is not feasible")