"""Synthetic sensor readings with seeded measurement noise."""

from __future__ import annotations

from dataclasses import dataclass
import random

from flight_model import FlightState


@dataclass(frozen=True)
class SensorReading:
    x_m: float
    y_m: float
    altitude_m: float
    speed_mps: float
    heading_deg: float
    position_accuracy_m: float


class SensorModel:
    def __init__(self, seed: int = 42, position_noise_m: float = 1.0) -> None:
        if position_noise_m < 0:
            raise ValueError("position_noise_m cannot be negative")
        self._rng = random.Random(seed)
        self.position_noise_m = position_noise_m

    def read(self, state: FlightState) -> SensorReading:
        noise = self.position_noise_m
        return SensorReading(
            x_m=state.x_m + self._rng.gauss(0.0, noise),
            y_m=state.y_m + self._rng.gauss(0.0, noise),
            altitude_m=state.altitude_m + self._rng.gauss(0.0, noise * 0.25),
            speed_mps=max(0.0, state.speed_mps + self._rng.gauss(0.0, 0.1)),
            heading_deg=state.heading_deg,
            position_accuracy_m=noise,
        )