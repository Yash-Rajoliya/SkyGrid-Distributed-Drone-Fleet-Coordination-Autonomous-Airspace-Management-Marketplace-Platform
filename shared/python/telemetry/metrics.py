"""Dependency-free metric accumulator."""

from collections import defaultdict
from threading import Lock
from time import perf_counter
from contextlib import contextmanager


class Metrics:
    def __init__(self) -> None:
        self._lock = Lock()
        self._counters = defaultdict(float)
        self._observations = defaultdict(list)

    def increment(
        self,
        name: str,
        amount: float = 1.0,
    ) -> None:
        if amount < 0:
            raise ValueError(
                "counter increments cannot be negative"
            )

        with self._lock:
            self._counters[name] += amount

    def observe(
        self,
        name: str,
        value: float,
    ) -> None:
        with self._lock:
            self._observations[name].append(
                float(value)
            )

    @contextmanager
    def time(self, name: str):
        start = perf_counter()

        try:
            yield
        finally:
            self.observe(
                name + "_seconds",
                perf_counter() - start,
            )

    def snapshot(self) -> dict:
        with self._lock:
            return {
                "counters": dict(self._counters),
                "observations": {
                    key: list(values)
                    for key, values
                    in self._observations.items()
                },
            }

    def prometheus_text(self) -> str:
        snap = self.snapshot()

        lines = [
            f"{name} {value}"
            for name, value
            in sorted(snap["counters"].items())
        ]

        for name, values in sorted(
            snap["observations"].items()
        ):
            if values:
                lines.append(
                    f"{name}_count {len(values)}"
                )
                lines.append(
                    f"{name}_sum {sum(values)}"
                )

        return "\n".join(lines) + (
            "\n" if lines else ""
        )