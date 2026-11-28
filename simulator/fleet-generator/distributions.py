"""Seeded sampling distributions for fleet and region attributes."""

from __future__ import annotations

import random
from collections.abc import Sequence
from typing import TypeVar

T = TypeVar("T")


class Distributions:
    def __init__(self, seed: int = 42) -> None:
        self._rng = random.Random(seed)

    def weighted_choice(
        self,
        values: Sequence[T],
        weights: Sequence[float],
    ) -> T:
        if not values or len(values) != len(weights):
            raise ValueError("Values and weights must be non-empty and equally sized")
        if any(weight < 0 for weight in weights) or sum(weights) <= 0:
            raise ValueError("Weights must be non-negative with a positive total")
        return self._rng.choices(list(values), weights=list(weights), k=1)[0]

    def uniform_float(self, minimum: float, maximum: float) -> float:
        if maximum < minimum:
            raise ValueError("maximum must be >= minimum")
        return self._rng.uniform(minimum, maximum)

    def integer(self, minimum: int, maximum: int) -> int:
        if maximum < minimum:
            raise ValueError("maximum must be >= minimum")
        return self._rng.randint(minimum, maximum)

    def shuffled(self, values: Sequence[T]) -> list[T]:
        result = list(values)
        self._rng.shuffle(result)
        return result