"""Contract validation suite for asynchronous Kafka/event bus envelopes and domain payloads."""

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
    payload = event.get("payload")
    if isinstance(event_type, str) and isinstance(payload, dict):
        required_payload = DOMAIN_PAYLOAD_REQUIREMENTS.get(event_type)
        if required_payload is None:
            errors.append(f"unregistered_event_type:{event_type}")
        else:
            for p_field, p_type in required_payload.items():
                if p_field not in payload or payload[p_field] is None:
                    errors.append(f"missing_payload:{p_field}")
                elif p_type is int and isinstance(payload[p_field], bool):
                    errors.append(f"invalid_payload_type:{p_field}")
                elif not isinstance(payload[p_field], p_type):
                    errors.append(f"invalid_payload_type:{p_field}")

    return errors


@pytest.mark.parametrize(
    "event",
    [
        {
            "eventId": "evt-tel-001",
            "eventType": "telemetry.position.reported",
            "schemaVersion": "1.0.0",
            "regionId": "ap-south-1",
            "occurredAt": "2026-11-30T00:00:01Z",
            "traceId": "trc-evt-01",
            "partitionKey": "drone-01",
            "payload": {
                "droneId": "drone-01",
                "latitude": 18.5204,
                "longitude": 73.8567,
                "altitudeM": 60.0,
            },
        },
        {
            "eventId": "evt-cnf-001",
            "eventType": "conflict.separation.detected",
            "schemaVersion": "1.0.0",
            "regionId": "ap-south-1",
            "occurredAt": "2026-11-30T00:00:02Z",
            "traceId": "trc-evt-02",
            "partitionKey": "cnf-01",
            "payload": {
                "conflictId": "cnf-01",
                "primaryTrackId": "trk-1",
                "secondaryTrackId": "trk-2",
                "severity": "critical",
            },
        },
        {
            "eventId": "evt-aud-001",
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
            },
        },
    ],
)
def test_valid_domain_event_contracts(event: dict[str, object]) -> None:
    assert validate_event_contract(event) == []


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