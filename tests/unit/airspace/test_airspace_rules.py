"""Unit tests for geofence checks and airspace reservation rules."""

from __future__ import annotations


def point_in_box(
    lat: float,
    lon: float,
    min_lat: float,
    max_lat: float,
    min_lon: float,
    max_lon: float,
) -> bool:
    return (min_lat <= lat <= max_lat) and (min_lon <= lon <= max_lon)


def evaluate_airspace_request(
    *,
    lat: float,
    lon: float,
    altitude_m: float,
    max_ceiling_m: float,
    in_restricted_geofence: bool,
    slot_available: bool,
) -> tuple[bool, list[str]]:
    reasons: list[str] = []
    if altitude_m < 0 or altitude_m > max_ceiling_m:
        reasons.append("altitude_out_of_bounds")
    if in_restricted_geofence:
        reasons.append("geofence_restricted")
    if not slot_available:
        reasons.append("airspace_slot_unavailable")
    return (len(reasons) == 0, reasons)


def test_airspace_approval_and_denial_reasons() -> None:
    ok, reasons = evaluate_airspace_request(
        lat=18.5204,
        lon=73.8567,
        altitude_m=80.0,
        max_ceiling_m=120.0,
        in_restricted_geofence=False,
        slot_available=True,
    )
    assert ok is True
    assert reasons == []

    denied, deny_reasons = evaluate_airspace_request(
        lat=18.5204,
        lon=73.8567,
        altitude_m=150.0,
        max_ceiling_m=120.0,
        in_restricted_geofence=True,
        slot_available=False,
    )
    assert denied is False
    assert "geofence_restricted" in deny_reasons
    assert "airspace_slot_unavailable" in deny_reasons


def test_bounding_box_check() -> None:
    assert point_in_box(18.54, 73.87, 18.50, 18.60, 73.80, 73.95) is True
    assert point_in_box(18.65, 73.87, 18.50, 18.60, 73.80, 73.95) is False