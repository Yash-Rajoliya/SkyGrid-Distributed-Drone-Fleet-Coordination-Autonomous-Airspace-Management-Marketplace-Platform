"""Short-horizon weather forecast generator incorporating storm cells."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone

from storms import StormCell, generate_storm_cells
from weather import sample_weather


@dataclass(frozen=True)
class ForecastPoint:
    region_id: str
    forecast_at: str
    wind_speed_mps: float
    precipitation_mmh: float
    visibility_meters: float
    temperature_c: float
    flight_safe: bool
    active_storm_count: int


def generate_forecast(
    *,
    region_id: str,
    horizon_minutes: int = 30,
    step_minutes: int = 10,
    storm_count: int = 1,
    start_time: datetime | None = None,
) -> list[ForecastPoint]:
    if not region_id.strip():
        raise ValueError("region_id is required")
    if horizon_minutes <= 0 or step_minutes <= 0:
        raise ValueError("horizon_minutes and step_minutes must be positive")
    if storm_count < 0:
        raise ValueError("storm_count must be non-negative")

    base_ts = (start_time or datetime.now(timezone.utc)).astimezone(timezone.utc)
    points: list[ForecastPoint] = []
    step_idx = 0

    for offset_min in range(step_minutes, horizon_minutes + 1, step_minutes):
        ts = base_ts + timedelta(minutes=offset_min)
        obs = sample_weather(
            region_id=region_id,
            step_index=step_idx + 1,
            timestamp=ts,
        )
        storms: list[StormCell] = generate_storm_cells(
            region_id=region_id,
            count=storm_count,
            minutes_ahead=float(offset_min),
            start_time=base_ts,
        )

        wind = obs.wind_speed_mps
        precip = obs.precipitation_mmh
        vis = obs.visibility_meters

        for cell in storms:
            wind = max(wind, cell.peak_wind_gust_mps)
            precip = max(precip, cell.precipitation_mmh)
            vis = min(vis, cell.visibility_meters)

        safe = wind <= 15.0 and precip <= 5.0 and vis >= 1500.0
        points.append(
            ForecastPoint(
                region_id=region_id.strip(),
                forecast_at=ts.isoformat(),
                wind_speed_mps=round(wind, 2),
                precipitation_mmh=round(precip, 2),
                visibility_meters=round(vis, 1),
                temperature_c=obs.temperature_c,
                flight_safe=safe,
                active_storm_count=len(storms),
            )
        )
        step_idx += 1

    return points