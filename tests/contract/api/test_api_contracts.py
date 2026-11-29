"""Contract validation suite for REST API request/response schemas and headers."""

from __future__ import annotations

from datetime import datetime
import pytest


REQUIRED_RESPONSE_HEADERS = {"X-Trace-Id", "X-Region-Id", "Content-Type"}

MISSION_CREATE_REQUIRED_FIELDS = {
    "missionId": str,
    "droneId": str,
    "regionId": str,
    "autonomyMode": str,
    "waypoints": list,
}

ALLOWED_AUTONOMY_MODES = {"human_controlled", "semi_autonomous", "fully_autonomous"}


def validate_mission_create_request(payload: dict[str, object]) -> list[str]:
    errors: list[str] = []
    for field_name, expected_type in MISSION_CREATE_REQUIRED_FIELDS.items():
        if field_name not in payload or payload[field_name] is None:
            errors.append(f"missing_field:{field_name}")
            continue
        if not isinstance(payload[field_name], expected_type):
            errors.append(f"invalid_type:{field_name}")

    mode = payload.get("autonomyMode")
    if isinstance(mode, str) and mode not in ALLOWED_AUTONOMY_MODES:
        errors.append(f"invalid_enum:autonomyMode:{mode}")

    waypoints = payload.get("waypoints")
    if isinstance(waypoints, list) and len(waypoints) < 2:
        errors.append("constraint_violation:waypoints_min_2")

    return errors


def validate_api_response_envelope(
    *,
    status_code: int,
    headers: dict[str, str],
    body: dict[str, object],
) -> list[str]:
    errors: list[str] = []
    missing_headers = REQUIRED_RESPONSE_HEADERS - set(headers.keys())
    for h in sorted(missing_headers):
        errors.append(f"missing_header:{h}")

    if 200 <= status_code < 300:
        if "data" not in body or not isinstance(body["data"], dict):
            errors.append("missing_or_invalid:data")
    else:
        err = body.get("error")
        if not isinstance(err, dict):
            errors.append("missing_or_invalid:error")
        else:
            for key in ("code", "message", "retryable"):
                if key not in err:
                    errors.append(f"missing_error_field:{key}")

    return errors


def test_mission_create_request_contract() -> None:
    valid_payload = {
        "missionId": "msn-contract-001",
        "droneId": "drone-01",
        "regionId": "ap-south-1",
        "autonomyMode": "semi_autonomous",
        "waypoints": [
            {"latitude": 18.5204, "longitude": 73.8567, "altitudeM": 60.0},
            {"latitude": 18.5500, "longitude": 73.9000, "altitudeM": 75.0},
        ],
    }
    assert validate_mission_create_request(valid_payload) == []

    invalid_payload = {
        "missionId": "msn-contract-002",
        "droneId": 12345,
        "autonomyMode": "unsupervised_ai",
        "waypoints": [{"latitude": 18.5204, "longitude": 73.8567, "altitudeM": 60.0}],
    }
    errors = validate_mission_create_request(invalid_payload)
    assert "invalid_type:droneId" in errors
    assert "missing_field:regionId" in errors
    assert "invalid_enum:autonomyMode:unsupervised_ai" in errors
    assert "constraint_violation:waypoints_min_2" in errors


@pytest.mark.parametrize(
    "status_code,body,expected_valid",
    [
        (201, {"data": {"missionId": "msn-1", "status": "planned"}}, True),
        (422, {"error": {"code": "VALIDATION_ERROR", "message": "bad waypoint", "retryable": False}}, True),
        (500, {"message": "raw internal error"}, False),
    ],
)
def test_api_response_envelope_contract(
    status_code: int,
    body: dict[str, object],
    expected_valid: bool,
) -> None:
    headers = {
        "X-Trace-Id": "trc-abc123",
        "X-Region-Id": "ap-south-1",
        "Content-Type": "application/json",
    }
    errors = validate_api_response_envelope(status_code=status_code, headers=headers, body=body)
    assert (len(errors) == 0) is expected_valid


def test_timestamp_iso8601_contract_helper() -> None:
    parsed = datetime.fromisoformat("2026-11-30T00:00:00+00:00")
    assert parsed.tzinfo is not None