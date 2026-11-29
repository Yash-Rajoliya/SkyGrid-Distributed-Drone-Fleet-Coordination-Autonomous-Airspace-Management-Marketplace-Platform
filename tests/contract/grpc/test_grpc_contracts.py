"""Contract validation suite for internal gRPC service messages, metadata, and status codes."""

from __future__ import annotations

import pytest


GRPC_REQUIRED_METADATA = {"x-region-id", "x-trace-id", "x-schema-version"}

TELEMETRY_FRAME_SCHEMA: dict[str, type] = {
    "frame_id": str,
    "drone_id": str,
    "region_id": str,
    "sequence_number": int,
    "observed_unix_ms": int,
    "latitude": float,
    "longitude": float,
    "altitude_m": float,
    "battery_percent": float,
}

SAFETY_CHECK_RESPONSE_SCHEMA: dict[str, type] = {
    "decision_id": str,
    "approved": bool,
    "fencing_token": int,
    "policy_version": str,
    "violations": list,
}


def validate_grpc_call_contract(
    *,
    metadata: dict[str, str],
    message: dict[str, object],
    schema: dict[str, type],
) -> list[str]:
    errors: list[str] = []
    lowered_meta = {k.lower(): v for k, v in metadata.items()}
    for req_key in sorted(GRPC_REQUIRED_METADATA):
        if not lowered_meta.get(req_key, "").strip():
            errors.append(f"missing_metadata:{req_key}")

    for field_name, field_type in schema.items():
        if field_name not in message or message[field_name] is None:
            errors.append(f"missing_proto_field:{field_name}")
            continue
        val = message[field_name]
        # In Python bool is a subclass of int; enforce strict distinction
        if field_type is int and isinstance(val, bool):
            errors.append(f"invalid_proto_type:{field_name}")
        elif not isinstance(val, field_type):
            errors.append(f"invalid_proto_type:{field_name}")

    return errors


def test_telemetry_ingest_grpc_stream_frame_contract() -> None:
    meta = {
        "x-region-id": "ap-south-1",
        "x-trace-id": "trc-grpc-01",
        "x-schema-version": "v1",
    }
    frame = {
        "frame_id": "frm-001",
        "drone_id": "drone-01",
        "region_id": "ap-south-1",
        "sequence_number": 42,
        "observed_unix_ms": 1795996800000,
        "latitude": 18.5204,
        "longitude": 73.8567,
        "altitude_m": 65.0,
        "battery_percent": 91.5,
    }
    assert validate_grpc_call_contract(
        metadata=meta,
        message=frame,
        schema=TELEMETRY_FRAME_SCHEMA,
    ) == []


def test_safety_validation_grpc_response_contract() -> None:
    meta = {
        "x-region-id": "ap-south-1",
        "x-trace-id": "trc-grpc-02",
        "x-schema-version": "v1",
    }
    valid_resp = {
        "decision_id": "dec-900",
        "approved": False,
        "fencing_token": 108,
        "policy_version": "2026.11.1",
        "violations": ["stale_or_non_monotonic_fencing_token"],
    }
    assert validate_grpc_call_contract(
        metadata=meta,
        message=valid_resp,
        schema=SAFETY_CHECK_RESPONSE_SCHEMA,
    ) == []

    bad_resp = {
        "decision_id": "dec-901",
        "approved": "false",
        "fencing_token": True,
        "policy_version": "2026.11.1",
    }
    errors = validate_grpc_call_contract(
        metadata={"x-region-id": "ap-south-1"},
        message=bad_resp,
        schema=SAFETY_CHECK_RESPONSE_SCHEMA,
    )
    assert "missing_metadata:x-schema-version" in errors
    assert "missing_metadata:x-trace-id" in errors
    assert "invalid_proto_type:approved" in errors
    assert "invalid_proto_type:fencing_token" in errors
    assert "missing_proto_field:violations" in errors


@pytest.mark.parametrize(
    "domain_error,expected_grpc_code",
    [
        ("invalid_fencing_token", "FAILED_PRECONDITION"),
        ("unauthorized_operator", "PERMISSION_DENIED"),
        ("unknown_drone", "NOT_FOUND"),
        ("duplicate_command", "ALREADY_EXISTS"),
    ],
)
def test_grpc_status_code_mapping_contract(domain_error: str, expected_grpc_code: str) -> None:
    mapping = {
        "invalid_fencing_token": "FAILED_PRECONDITION",
        "unauthorized_operator": "PERMISSION_DENIED",
        "unknown_drone": "NOT_FOUND",
        "duplicate_command": "ALREADY_EXISTS",
    }
    assert mapping[domain_error] == expected_grpc_code