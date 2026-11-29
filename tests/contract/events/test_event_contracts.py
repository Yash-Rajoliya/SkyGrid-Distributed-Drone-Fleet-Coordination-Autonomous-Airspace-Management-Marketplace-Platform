"""Contract compatibility and version validation suite for event bus messages."""

from __future__ import annotations

from datetime import datetime
import pytest


ENVELOPE_SCHEMA: dict[str, type] = {
    "eventId": str,
    "eventType": str,
    "schemaVersion": str,
    "regionId": str,
    "occurredAt": str,
    "traceId": str,
    "partitionKey": str,
    "payload": dict,
}

SUPPORTED_MAJOR_VERSIONS: dict[str, set[int]] = {
    "telemetry.position.reported": {1},
    "conflict.separation.detected": {1},
    "audit.takeover.recorded": {1},
}

DOMAIN_PAYLOAD_REQUIREMENTS: dict[str, dict[str, type]] = {
    "telemetry.position.reported": {
        "droneId": str,
        "latitude": float,
        "longitude": float,
        "altitudeM": float,
    },
    "conflict.separation.detected": {
        "conflictId": str,
        "primaryTrackId": str,
        "secondaryTrackId": str,
        "severity": str,
    },
    "audit.takeover.recorded": {
        "operatorId": str,
        "droneId": str,
        "fencingToken": int,
        "action": str,
    },
}

DOMAIN_OPTIONAL_PAYLOAD_FIELDS: dict[str, dict[str, type]] = {
    "telemetry.position.reported": {
        "headingDeg": float,
        "speedMps": float,
        "batteryPercent": float,
    },
    "conflict.separation.detected": {
        "horizontalDistanceM": float,
        "verticalSeparationM": float,
    },
    "audit.takeover.recorded": {
        "reason": str,
        "previousFencingToken": int,
    },
}


def parse_semver(version: str) -> tuple[int, int, int]:
    parts = version.strip().split(".")
    if len(parts) != 3 or not all(p.isdigit() for p in parts):
        raise ValueError(f"invalid_semver:{version}")
    return (int(parts[0]), int(parts[1]), int(parts[2]))


def _is_type_compatible(val: object, expected_type: type) -> bool:
    if expected_type is int:
        return isinstance(val, int) and not isinstance(val, bool)
    return isinstance(val, expected_type)


def validate_event_version_compatibility(event_type: str, schema_version: str) -> list[str]:
    errors: list[str] = []
    try:
        major, _, _ = parse_semver(schema_version)
    except ValueError:
        return [f"invalid_schema_version:{schema_version}"]

    allowed_majors = SUPPORTED_MAJOR_VERSIONS.get(event_type)
    if allowed_majors is None:
        return [f"unregistered_event_type:{event_type}"]

    if major not in allowed_majors:
        errors.append(f"incompatible_major_version:{event_type}:v{major}")
    return errors


def validate_event_contract(event: dict[str, object]) -> list[str]:
    errors: list[str] = []
    for field_name, expected_type in ENVELOPE_SCHEMA.items():
        if field_name not in event or event[field_name] is None:
            errors.append(f"missing_envelope:{field_name}")
            continue
        if not isinstance(event[field_name], expected_type):
            errors.append(f"invalid_envelope_type:{field_name}")

    occurred_at = event.get("occurredAt")
    if isinstance(occurred_at, str):
        try:
            dt = datetime.fromisoformat(occurred_at.replace("Z", "+00:00"))
            if dt.tzinfo is None:
                errors.append("invalid_timestamp_tz:occurredAt")
        except ValueError:
            errors.append("invalid_timestamp_format:occurredAt")

    event_type = event.get("eventType")
    schema_version = event.get("schemaVersion")
    if isinstance(event_type, str) and isinstance(schema_version, str):
        errors.extend(validate_event_version_compatibility(event_type, schema_version))

    payload = event.get("payload")
    if isinstance(event_type, str) and isinstance(payload, dict):
        required_payload = DOMAIN_PAYLOAD_REQUIREMENTS.get(event_type)
        optional_payload = DOMAIN_OPTIONAL_PAYLOAD_FIELDS.get(event_type, {})
        if required_payload is not None:
            for p_field, p_type in required_payload.items():
                if p_field not in payload or payload[p_field] is None:
                    errors.append(f"missing_payload:{p_field}")
                elif not _is_type_compatible(payload[p_field], p_type):
                    errors.append(f"invalid_payload_type:{p_field}")

            for opt_field, opt_type in optional_payload.items():
                if opt_field in payload and payload[opt_field] is not None:
                    if not _is_type_compatible(payload[opt_field], opt_type):
                        errors.append(f"invalid_optional_payload_type:{opt_field}")

    return errors


def test_minor_version_compatible_and_major_version_rejected() -> None:
    minor_ok = {
        "eventId": "evt-tel-002",
        "eventType": "telemetry.position.reported",
        "schemaVersion": "1.2.0",
        "regionId": "ap-south-1",
        "occurredAt": "2026-11-30T00:00:01Z",
        "traceId": "trc-evt-01",
        "partitionKey": "drone-01",
        "payload": {
            "droneId": "drone-01",
            "latitude": 18.5204,
            "longitude": 73.8567,
            "altitudeM": 60.0,
            "speedMps": 14.5,
        },
    }
    assert validate_event_contract(minor_ok) == []

    major_break = dict(minor_ok, schemaVersion="2.0.0")
    errors = validate_event_contract(major_break)
    assert "incompatible_major_version:telemetry.position.reported:v2" in errors


def test_optional_payload_field_type_check() -> None:
    event = {
        "eventId": "evt-aud-002",
        "eventType": "audit.takeover.recorded",
        "schemaVersion": "1.0.0",
        "regionId": "ap-south-1",
        "occurredAt": "2026-11-30T00:00:03Z",
        "traceId": "trc-evt-03",
        "partitionKey": "drone-01",
        "payload": {
            "operatorId": "pilot-01",
            "droneId": "drone-01",
            "fencingToken": 42,
            "action": "acquire",
            "previousFencingToken": "forty-one",
        },
    }
    errors = validate_event_contract(event)
    assert "invalid_optional_payload_type:previousFencingToken" in errors


def test_rejects_missing_timezone_and_invalid_payload_fields() -> None:
    bad_event = {
        "eventId": "evt-bad-001",
        "eventType": "audit.takeover.recorded",
        "schemaVersion": "1.0.0",
        "regionId": "ap-south-1",
        "occurredAt": "2026-11-30T00:00:03",
        "traceId": "trc-evt-99",
        "partitionKey": "drone-01",
        "payload": {
            "operatorId": "pilot-01",
            "fencingToken": "not-an-int",
            "action": "acquire",
        },
    }
    errors = validate_event_contract(bad_event)
    assert "invalid_timestamp_tz:occurredAt" in errors
    assert "missing_payload:droneId" in errors
    assert "invalid_payload_type:fencingToken" in errors