"""Telemetry event payload builders."""

from __future__ import annotations

from datetime import datetime, timezone
import math


def build_telemetry_event(
    *,
    event_id: str,
    drone_id: str,
    region_id: str,
    event_type: str,
    tick_index: int,
    timestamp: datetime | None = None,
    starting_battery_pct: float = 95.0,
    emergency_active: bool = False,
) -> dict[str, object]:
    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc)
    angle = tick_index * 0.25
    lat = round(18.5204 + math.sin(angle) * 0.01, 6)
    lon = round(73.8567 + math.cos(angle) * 0.01, 6)
    alt = round(60.0 + (tick_index % 6) * 4.0, 2)
    battery_pct = round(max(5.0, starting_battery_pct - tick_index * 0.35), 2)

    payload: dict[str, object] = {
        "eventId": event_id,
        "droneId": drone_id,
        "regionId": region_id,
        "eventType": event_type,
        "timestamp": ts.isoformat(),
        "batteryPercent": battery_pct,
        "position": {
            "latitude": lat,
            "longitude": lon,
            "altitudeM": alt,
        },
        "health": {
            "gpsLock": True,
            "linkQualityPct": 45 if emergency_active else 96,
            "emergencyActive": emergency_active,
        },
    }

    if event_type == "command_ack":
        payload["commandAck"] = {
            "status": "acknowledged",
            "sequence": tick_index + 1,
        }
    elif event_type == "emergency":
        payload["emergency"] = {
            "active": True,
            "code": "SIM_LOW_BATTERY_OR_HOLD",
        }

    return payload