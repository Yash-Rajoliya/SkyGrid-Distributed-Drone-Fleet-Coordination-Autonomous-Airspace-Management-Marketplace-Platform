"""Security tests for HMAC command signing, payload tampering, and monotonic fencing."""

from __future__ import annotations

import hashlib
import hmac


def sign_command(payload: str, secret: str) -> str:
    return hmac.new(secret.encode("utf-8"), payload.encode("utf-8"), hashlib.sha256).hexdigest()


def verify_command_integrity(
    *,
    payload: str,
    signature: str,
    secret: str,
    fencing_token: int,
    last_token: int,
) -> tuple[bool, str]:
    if not signature or not payload:
        return (False, "missing_signature_or_payload")
    expected = sign_command(payload, secret)
    if not hmac.compare_digest(expected, signature):
        return (False, "invalid_signature")
    if isinstance(fencing_token, bool) or not isinstance(fencing_token, int) or fencing_token <= last_token:
        return (False, "stale_fencing_token")
    return (True, "accepted")


def test_command_signature_tampering_and_fencing_enforcement() -> None:
    secret = "fleet-signing-key-test"
    msg = "drone-01:rtl:tok=12"
    sig = sign_command(msg, secret)

    assert verify_command_integrity(
        payload=msg,
        signature=sig,
        secret=secret,
        fencing_token=12,
        last_token=11,
    ) == (True, "accepted")

    assert verify_command_integrity(
        payload="drone-01:hover:tok=12",
        signature=sig,
        secret=secret,
        fencing_token=12,
        last_token=11,
    ) == (False, "invalid_signature")

    assert verify_command_integrity(
        payload=msg,
        signature=sig,
        secret=secret,
        fencing_token=11,
        last_token=11,
    ) == (False, "stale_fencing_token")