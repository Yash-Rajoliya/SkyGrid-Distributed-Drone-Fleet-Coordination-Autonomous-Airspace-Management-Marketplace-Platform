"""Storm cell modeling and hazard impact calculation."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
import math


@dataclass(frozen=True)
class StormCell:
    storm_id: str
    region_id: str
    latitude: float
    longitude: float
    radius_km: float
    severity: int  # 1 (minor) .. 10 (severe)
    drift_lat_deg_per_min: float
    drift_lon_deg_per_min: float
    peak_wind_gust_mps: float
    precipitation_mmh: float
    visibility_meters: float
    updated_at: str


def generate_storm_cells(
    *,
    region_id: str,
    count: int = 2,
    minutes_ahead: float = 0.0,
    start_time: datetime | None = None,
) -> list[StormCell]:
    if not region_id.strip():
        raise ValueError("region_id is required")
    if count < 0:
        raise ValueError("count must be non-negative")

    ts = ((start_time or datetime.now(timezone.utc)).astimezone(timezone.utc)) + timedelta(
        minutes=minutes_ahead
    )
    cells: list[StormCell] = []

    for idx in range(count):
        drift_lat = 0.0012 * (1 if idx % 2 == 0 else -1)
        drift_lon = 0.0015
        lat = round(18.5250 + idx * 0.02 + drift_lat * minutes_ahead, 6)
        lon = round(73.8600 + idx * 0.02 + drift_lon * minutes_ahead, 6)
        severity = min(10, 5 + idx * 2)
        gust = round(12.0 + severity * 1.4 + math.sin(minutes_ahead * 0.2 + idx), 2)
        precip = round(2.5 + severity * 0.9, 2)
        vis = round(max(300.0, 4500.0 - severity * 320.0), 1)

        cells.append(
            StormCell(
                storm_id=f"storm-{region_id.strip()}-{idx + 1}",
                region_id=region_id.strip(),
                latitude=lat,
                longitude=lon,
                radius_km=round(3.5 + idx * 1.5, 2),
                severity=severity,
                drift_lat_deg_per_min=drift_lat,
                drift_lon_deg_per_min=drift_lon,
                peak_wind_gust_mps=gust,
                precipitation_mmh=precip,
                visibility_meters=vis,
                updated_at=ts.isoformat(),
            )
        )

    return cells