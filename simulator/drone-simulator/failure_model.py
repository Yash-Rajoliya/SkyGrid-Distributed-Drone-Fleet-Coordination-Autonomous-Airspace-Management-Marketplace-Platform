"""Seeded failure injection for resilience tests."""

from __future__ import annotations

import random
from dataclasses import dataclass


@dataclass(frozen=True)
class FailureState:
    motor_degraded: bool = False
    navigation_degraded: bool = False
    sensor_degraded: bool = False
    communication_degraded: bool = False

    @property
    def has_failure(self) -> bool:
        return any((
            self.motor_degraded,
            self.navigation_degraded,
            self.sensor_degraded,
            self.communication_degraded,
        ))


class FailureModel:
    FAILURE_TYPES = (
        "motor_degraded",
        "navigation_degraded",
        "sensor_degraded",
        "communication_degraded",
    )

    def __init__(self, seed: int = 42, per_step_probability: float = 0.001) -> None:
        if not 0 <= per_step_probability <= 1:
            raise ValueError("per_step_probability must be in [0, 1]")
        self._rng = random.Random(seed)
        self.per_step_probability = per_step_probability
        self._active: set[str] = set()

    def step(self) -> FailureState:
        if self._rng.random() < self.per_step_probability:
            self._active.add(self._rng.choice(self.FAILURE_TYPES))
        return FailureState(**{
            name: name in self._active for name in self.FAILURE_TYPES
        })

    def reset(self) -> None:
        self._active.clear()