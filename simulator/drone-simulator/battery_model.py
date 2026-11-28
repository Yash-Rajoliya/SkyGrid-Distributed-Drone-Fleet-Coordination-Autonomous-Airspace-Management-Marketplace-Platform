"""Battery state and approximate energy-consumption model."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class BatteryState:
    capacity_wh: float
    remaining_wh: float

    @property
    def percentage(self) -> float:
        return 100.0 * self.remaining_wh / self.capacity_wh


class BatteryModel:
    """Approximate power model intended for comparative software tests."""

    def __init__(
        self,
        capacity_wh: float = 250.0,
        cruise_power_w: float = 180.0,
        hover_power_w: float = 220.0,
        climb_power_w_per_mps: float = 35.0,
    ) -> None:
        if capacity_wh <= 0:
            raise ValueError("capacity_wh must be positive")
        if min(cruise_power_w, hover_power_w, climb_power_w_per_mps) < 0:
            raise ValueError("Power parameters cannot be negative")

        self.state = BatteryState(capacity_wh, capacity_wh)
        self.cruise_power_w = cruise_power_w
        self.hover_power_w = hover_power_w
        self.climb_power_w_per_mps = climb_power_w_per_mps

    def consume(
        self,
        dt_seconds: float,
        speed_mps: float,
        vertical_speed_mps: float,
    ) -> BatteryState:
        if dt_seconds <= 0:
            raise ValueError("dt_seconds must be positive")

        base_power = self.hover_power_w if speed_mps < 0.5 else self.cruise_power_w
        climb_power = max(0.0, vertical_speed_mps) * self.climb_power_w_per_mps
        used_wh = (base_power + climb_power) * dt_seconds / 3600.0

        self.state = BatteryState(
            capacity_wh=self.state.capacity_wh,
            remaining_wh=max(0.0, self.state.remaining_wh - used_wh),
        )
        return self.state

    def recharge(self, energy_wh: float) -> BatteryState:
        if energy_wh < 0:
            raise ValueError("energy_wh cannot be negative")
        self.state = BatteryState(
            capacity_wh=self.state.capacity_wh,
            remaining_wh=min(
                self.state.capacity_wh,
                self.state.remaining_wh + energy_wh,
            ),
        )
        return self.state