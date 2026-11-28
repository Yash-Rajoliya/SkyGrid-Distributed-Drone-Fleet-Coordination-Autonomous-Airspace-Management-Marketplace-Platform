"""Telemetry emission rate and scheduling rules."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class StreamRateConfig:
    event_type: str
    interval_seconds: float
    burst_factor: float = 1.0

    def effective_interval(self) -> float:
        if self.interval_seconds <= 0:
            raise ValueError("interval_seconds must be positive")
        factor = max(0.1, self.burst_factor)
        return self.interval_seconds / factor


DEFAULT_STREAM_RATES: dict[str, StreamRateConfig] = {
    "position": StreamRateConfig(event_type="position", interval_seconds=1.0, burst_factor=1.0),
    "battery": StreamRateConfig(event_type="battery", interval_seconds=5.0, burst_factor=1.0),
    "health": StreamRateConfig(event_type="health", interval_seconds=10.0, burst_factor=1.0),
    "command_ack": StreamRateConfig(event_type="command_ack", interval_seconds=15.0, burst_factor=1.0),
    "emergency": StreamRateConfig(event_type="emergency", interval_seconds=2.0, burst_factor=2.0),
}


def scaled_rates(burst_factor: float = 1.0) -> list[StreamRateConfig]:
    if burst_factor <= 0:
        raise ValueError("burst_factor must be positive")
    return [
        StreamRateConfig(
            event_type=cfg.event_type,
            interval_seconds=cfg.interval_seconds,
            burst_factor=cfg.burst_factor * burst_factor,
        )
        for cfg in DEFAULT_STREAM_RATES.values()
    ]