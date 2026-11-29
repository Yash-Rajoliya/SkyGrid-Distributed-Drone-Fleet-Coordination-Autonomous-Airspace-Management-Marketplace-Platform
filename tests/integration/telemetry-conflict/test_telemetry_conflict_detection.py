"""Integration tests for telemetry ingestion feeding airspace conflict detection."""

from __future__ import annotations

from dataclasses import dataclass
import math


@dataclass
class TrackPoint:
    drone_id: str
    lat: float
    lon: float
    alt_m: float
    timestamp_s: float


def detect_pairwise_conflict(
    a: TrackPoint,
    b: TrackPoint,
    *,
    max_time_delta_s: float = 5.0,
    min_horizontal_m: float = 150.0,
    min_vertical_m: float = 20.0,
) -> dict[str, object]:
    if abs(a.timestamp_s - b.timestamp_s) > max_time_delta_s:
        return {"conflict": False, "reason": "stale_track_pair"}

    d_lat_m = (a.lat - b.lat) * 111_000.0
    d_lon_m = (a.lon - b.lon) * 111_000.0 * math.cos(math.radians((a.lat + b.lat) / 2.0))
    horiz_m = math.hypot(d_lat_m, d_lon_m)
    vert_m = abs(a.alt_m - b.alt_m)

    if horiz_m < min_horizontal_m and vert_m < min_vertical_m:
        return {
            "conflict": True,
            "reason": "separation_violation",
            "horizontal_m": round(horiz_m, 2),
            "vertical_m": round(vert_m, 2),
        }

    return {
        "conflict": False,
        "reason": "separated",
        "horizontal_m": round(horiz_m, 2),
        "vertical_m": round(vert_m, 2),
    }


def test_detects_close_proximity_and_ignores_vertically_separated_tracks() -> None:
    t1 = TrackPoint("d-1", 18.5204, 73.8567, 60.0, 100.0)
    t2_close = TrackPoint("d-2", 18.5208, 73.8570, 62.0, 101.0)
    t2_high = TrackPoint("d-2", 18.5208, 73.8570, 120.0, 101.0)

    assert detect_pairwise_conflict(t1, t2_close)["conflict"] is True
    assert detect_pairwise_conflict(t1, t2_high)["conflict"] is False