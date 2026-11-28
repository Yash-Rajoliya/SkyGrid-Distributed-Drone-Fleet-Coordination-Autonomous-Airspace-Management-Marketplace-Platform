"""Simple, non-certified kinematic model for offline simulation."""

from __future__ import annotations

from dataclasses import dataclass
import math


@dataclass(frozen=True)
class FlightState:
    x_m: float = 0.0
    y_m: float = 0.0
    altitude_m: float = 30.0
    speed_mps: float = 0.0
    heading_deg: float = 0.0
    vertical_speed_mps: float = 0.0


@dataclass(frozen=True)
class FlightCommand:
    target_speed_mps: float
    target_heading_deg: float
    target_altitude_m: float


class FlightModel:
    """A bounded, deliberately simplified point-mass flight model."""

    def __init__(
        self,
        max_speed_mps: float = 20.0,
        max_acceleration_mps2: float = 2.0,
        max_vertical_speed_mps: float = 2.0,
    ) -> None:
        if min(max_speed_mps, max_acceleration_mps2, max_vertical_speed_mps) <= 0:
            raise ValueError("Flight limits must be positive")
        self.max_speed_mps = max_speed_mps
        self.max_acceleration_mps2 = max_acceleration_mps2
        self.max_vertical_speed_mps = max_vertical_speed_mps

    @staticmethod
    def _clamp(value: float, low: float, high: float) -> float:
        return max(low, min(high, value))

    @staticmethod
    def _heading_error(target: float, current: float) -> float:
        """Return shortest signed angle in degrees."""
        return (target - current + 180.0) % 360.0 - 180.0

    def step(
        self,
        state: FlightState,
        command: FlightCommand,
        dt_seconds: float,
    ) -> FlightState:
        if not math.isfinite(dt_seconds) or dt_seconds <= 0:
            raise ValueError("dt_seconds must be finite and positive")

        target_speed = self._clamp(command.target_speed_mps, 0.0, self.max_speed_mps)
        speed_delta = target_speed - state.speed_mps
        max_delta = self.max_acceleration_mps2 * dt_seconds
        speed = state.speed_mps + self._clamp(speed_delta, -max_delta, max_delta)

        heading_delta = self._heading_error(command.target_heading_deg, state.heading_deg)
        # A simplified turn-rate bound: at most 90 degrees per second.
        heading = (state.heading_deg + self._clamp(
            heading_delta, -90.0 * dt_seconds, 90.0 * dt_seconds
        )) % 360.0

        altitude_delta = command.target_altitude_m - state.altitude_m
        vertical_speed = self._clamp(
            altitude_delta / dt_seconds,
            -self.max_vertical_speed_mps,
            self.max_vertical_speed_mps,
        )
        altitude = max(0.0, state.altitude_m + vertical_speed * dt_seconds)

        radians = math.radians(heading)
        return FlightState(
            x_m=state.x_m + math.sin(radians) * speed * dt_seconds,
            y_m=state.y_m + math.cos(radians) * speed * dt_seconds,
            altitude_m=altitude,
            speed_mps=speed,
            heading_deg=heading,
            vertical_speed_mps=vertical_speed,
        )