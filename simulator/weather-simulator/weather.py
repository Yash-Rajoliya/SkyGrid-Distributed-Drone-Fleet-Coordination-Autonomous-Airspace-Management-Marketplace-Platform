"""Baseline regional weather state and deterministic progression."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
import math


@dataclass(frozen=True)
class WeatherObservation:
    region_id: str
    observed_at: str
    wind_speed_mps: float
    precipitation_mmh: float
    visibility_meters: float
    temperature_c: float
    condition: str


def sample_weather(
    *,
    region_id: str,
    step_index: int,
    timestamp: datetime | None = None,
    base_wind_mps: float = 6.5,
    base_precip_mmh: float = 0.0,
    base_visibility_m: float = 8000.0,
    base_temp_c: float = 24.0,
) -> WeatherObservation:
    if not region_id.strip():
        raise ValueError("region_id is required")
    if step_index < 0:
        raise ValueError("step_index must be non-negative")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc)
    wave = math.sin(step_index * 0.45)
    gust = max(0.0, wave * 2.5)

    wind_mps = round(max(0.0, base_wind_mps + gust), 2)
    precip_mmh = round(max(0.0, base_precip_mmh + max(0.0, math.cos(step_index * 0.35) - 0.6) * 4.0), 2)
    visibility_m = round(max(200.0, base_visibility_m - precip_mmh * 450.0 - max(0.0, -wave) * 600.0), 1)
    temp_c = round(base_temp_c + math.sin(step_index * 0.2) * 1.8, 2)

    if precip_mmh >= 5.0 or wind_mps >= 15.0:
        condition = "severe_weather"
    elif precip_mmh > 0.5 or wind_mps >= 10.0:
        condition = "degraded_weather"
    else:
        condition = "clear"

    return WeatherObservation(
        region_id=region_id.strip(),
        observed_at=ts.isoformat(),
        wind_speed_mps=wind_mps,
        precipitation_mmh=precip_mmh,
        visibility_meters=visibility_m,
        temperature_c=temp_c,
        condition=condition,
    )


def generate_weather_series(
    *,
    region_id: str,
    steps: int = 6,
    step_seconds: float = 300.0,
    start_time: datetime | None = None,
) -> list[WeatherObservation]:
    if steps < 1:
        raise ValueError("steps must be at least 1")
    if step_seconds <= 0:
        raise ValueError("step_seconds must be positive")

    base_ts = (start_time or datetime.now(timezone.utc)).astimezone(timezone.utc)
    return [
        sample_weather(
            region_id=region_id,
            step_index=idx,
            timestamp=base_ts + timedelta(seconds=idx * step_seconds),
        )
        for idx in range(steps)
    ]