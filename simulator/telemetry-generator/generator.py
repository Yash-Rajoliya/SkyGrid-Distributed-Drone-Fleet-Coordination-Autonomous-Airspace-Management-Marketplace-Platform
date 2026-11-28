"""Multi-drone telemetry stream generator."""

from __future__ import annotations

from datetime import datetime, timedelta, timezone

from payloads import build_telemetry_event
from rates import StreamRateConfig, scaled_rates


def generate_telemetry_stream(
    *,
    drone_ids: list[str],
    region_id: str,
    duration_seconds: float = 15.0,
    burst_factor: float = 1.0,
    start_time: datetime | None = None,
    rates: list[StreamRateConfig] | None = None,
    emergency_drone_id: str | None = None,
) -> list[dict[str, object]]:
    if not drone_ids:
        raise ValueError("at least one drone_id is required")
    if not region_id.strip():
        raise ValueError("region_id is required")
    if duration_seconds <= 0:
        raise ValueError("duration_seconds must be positive")

    base_time = (start_time or datetime.now(timezone.utc)).astimezone(timezone.utc)
    active_rates = rates if rates is not None else scaled_rates(burst_factor=burst_factor)
    events: list[dict[str, object]] = []

    for d_idx, raw_drone_id in enumerate(drone_ids):
        drone_id = raw_drone_id.strip()
        if not drone_id:
            continue
        is_emergency = emergency_drone_id == drone_id

        for rate in active_rates:
            step = rate.effective_interval()
            tick = 0
            elapsed = 0.0
            while elapsed <= duration_seconds + 1e-9:
                ts = base_time + timedelta(seconds=elapsed)
                event_id = f"tel-{drone_id}-{rate.event_type}-{d_idx}-{tick}"
                events.append(
                    build_telemetry_event(
                        event_id=event_id,
                        drone_id=drone_id,
                        region_id=region_id.strip(),
                        event_type=rate.event_type,
                        tick_index=tick + d_idx,
                        timestamp=ts,
                        emergency_active=is_emergency and rate.event_type in {"emergency", "health"},
                    )
                )
                tick += 1
                elapsed = tick * step

    events.sort(key=lambda item: (str(item["timestamp"]), str(item["eventId"])))
    return events