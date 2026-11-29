"""Contract compatibility and validation suite for REST API schemas, optional fields, and breaking changes."""

from __future__ import annotations

from datetime import datetime
import pytest


REQUIRED_RESPONSE_HEADERS = {"X-Trace-Id", "X-Region-Id", "Content-Type"}

MISSION_CREATE_REQUIRED_FIELDS: dict[str, type] = {
    "missionId": str,
    "droneId": str,
    "regionId": str,
    "autonomyMode": str,
    "waypoints": list,
}

MISSION_CREATE_OPTIONAL_FIELDS: dict[str, type] = {
    "priority": int,
    "corridorId": str,
    "metadata": dict,
    "humanApprovalRequired": bool,
}

ALLOWED_AUTONOMY_MODES = {"human_controlled", "semi_autonomous", "fully_autonomous"}


def _is_type_compatible(val: object, expected_type: type) -> bool:
    if expected_type is int:
        return isinstance(val, int) and not isinstance(val, bool)
    return isinstance(val, expected_type)


def validate_mission_create_request(payload: dict[str, object]) -> list[str]:
    errors: list[str] = []
    for field_name, expected_type in MISSION_CREATE_REQUIRED_FIELDS.items():
        if field_name not in payload or payload[field_name] is None:
            errors.append(f"missing_field:{field_name}")
            continue
        if not _is_type_compatible(payload[field_name], expected_type):
            errors.append(f"invalid_type:{field_name}")

    for opt_field, opt_type in MISSION_CREATE_OPTIONAL_FIELDS.items():
        if opt_field in payload and payload[opt_field] is not None:
            if not _is_type_compatible(payload[opt_field], opt_type):
                errors.append(f"invalid_optional_type:{opt_field}")

    mode = payload.get("autonomyMode")
    if isinstance(mode, str) and mode not in ALLOWED_AUTONOMY_MODES:
        errors.append(f"invalid_enum:autonomyMode:{mode}")

    waypoints = payload.get("waypoints")
    if isinstance(waypoints, list) and len(waypoints) < 2:
        errors.append("constraint_violation:waypoints_min_2")

    return errors


def detect_breaking_api_changes(
    *,
    previous_required: dict[str, type],
    current_required: dict[str, type],
    previous_optional: dict[str, type] | None = None,
    current_optional: dict[str, type] | None = None,
    previous_enums: set[str] | None = None,
    current_enums: set[str] | None = None,
) -> list[str]:
    breaking: list[str] = []
    prev_opt = previous_optional or {}
    curr_opt = current_optional or {}

    # Newly added required fields break existing callers that omit them
    for field_name in sorted(current_required.keys()):
        if field_name not in previous_required and field_name not in prev_opt:
            breaking.append(f"new_required_field:{field_name}")

    # Type changes on existing fields are breaking
    for field_name, prev_type in sorted(previous_required.items()):
        if field_name in current_required and current_required[field_name] is not prev_type:
            breaking.append(f"incompatible_type:{field_name}")
        elif field_name in curr_opt and curr_opt[field_name] is not prev_type:
            breaking.append(f"incompatible_type:{field_name}")

    for field_name, prev_type in sorted(prev_opt.items()):
        if field_name in curr_opt and curr_opt[field_name] is not prev_type:
            breaking.append(f"incompatible_type:{field_name}")
        elif field_name in current_required and current_required[field_name] is not prev_type:
            breaking.append(f"incompatible_type:{field_name}")

    # Removing allowed enum values breaks existing valid requests
    if previous_enums is not None and current_enums is not None:
        for removed_val in sorted(previous_enums - current_enums):
            breaking.append(f"removed_enum_value:{removed_val}")

    return breaking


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
        if "meta" in body and body["meta"] is not None and not isinstance(body["meta"], dict):
            errors.append("invalid_optional_field:meta")
        if "warnings" in body and body["warnings"] is not None and not isinstance(body["warnings"], list):
            errors.append("invalid_optional_field:warnings")
    else:
        err = body.get("error")
        if not isinstance(err, dict):
            errors.append("missing_or_invalid:error")
        else:
            for key in ("code", "message", "retryable"):
                if key not in err:
                    errors.append(f"missing_error_field:{key}")
            if "details" in err and err["details"] is not None and not isinstance(err["details"], (dict, list)):
                errors.append("invalid_optional_error_field:details")

    return errors


def test_mission_create_request_with_optional_fields() -> None:
    payload = {
        "missionId": "msn-contract-001",
        "droneId": "drone-01",
        "regionId": "ap-south-1",
        "autonomyMode": "semi_autonomous",
        "waypoints": [
            {"latitude": 18.5204, "longitude": 73.8567, "altitudeM": 60.0},
            {"latitude": 18.5500, "longitude": 73.9000, "altitudeM": 75.0},
        ],
        "priority": 1,
        "corridorId": "corridor-pune-01",
        "humanApprovalRequired": True,
    }
    assert validate_mission_create_request(payload) == []

    bad_optional = dict(payload, priority="high", humanApprovalRequired="yes")
    errors = validate_mission_create_request(bad_optional)
    assert "invalid_optional_type:priority" in errors
    assert "invalid_optional_type:humanApprovalRequired" in errors


def test_detects_breaking_api_schema_and_enum_changes() -> None:
    breaking = detect_breaking_api_changes(
        previous_required=MISSION_CREATE_REQUIRED_FIELDS,
        current_required={
            **MISSION_CREATE_REQUIRED_FIELDS,
            "missionId": int,
            "tenantId": str,
        },
        previous_optional=MISSION_CREATE_OPTIONAL_FIELDS,
        current_optional=MISSION_CREATE_OPTIONAL_FIELDS,
        previous_enums=ALLOWED_AUTONOMY_MODES,
        current_enums={"human_controlled", "fully_autonomous"},
    )
    assert "incompatible_type:missionId" in breaking
    assert "new_required_field:tenantId" in breaking
    assert "removed_enum_value:semi_autonomous" in breaking


@pytest.mark.parametrize(
    "status_code,body,expected_valid",
    [
        (201, {"data": {"missionId": "msn-1", "status": "planned"}, "meta": {"requestId": "req-1"}}, True),
        (200, {"data": {"missionId": "msn-1"}, "meta": None, "warnings": []}, True),
        (200, {"data": {"missionId": "msn-1"}, "meta": "bad-meta"}, False),
        (422, {"error": {"code": "VALIDATION_ERROR", "message": "bad waypoint", "retryable": False, "details": {"field": "waypoints"}}}, True),
        (500, {"message": "raw internal error"}, False),
    ],
)
def test_api_response_envelope_optional_fields(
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