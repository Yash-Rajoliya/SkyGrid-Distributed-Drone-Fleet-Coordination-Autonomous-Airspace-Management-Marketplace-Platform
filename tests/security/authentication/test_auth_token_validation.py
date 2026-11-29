"""Security tests for bearer token presence, audience/issuer claims, and expiration."""

from __future__ import annotations


def verify_auth_claims(
    claims: dict[str, object] | None,
    *,
    expected_issuer: str,
    expected_audience: str,
    now_epoch: int,
) -> tuple[bool, str]:
    if not claims:
        return (False, "missing_token")
    if claims.get("iss") != expected_issuer:
        return (False, "invalid_issuer")
    if claims.get("aud") != expected_audience:
        return (False, "invalid_audience")
    exp = claims.get("exp")
    if not isinstance(exp, int) or exp <= now_epoch:
        return (False, "token_expired")
    return (True, "valid")


def test_authentication_claim_checks() -> None:
    valid_claims = {
        "sub": "pilot-01",
        "iss": "https://auth.fleet.internal",
        "aud": "drone-fleet-api",
        "exp": 2000000000,
    }
    assert verify_auth_claims(
        valid_claims,
        expected_issuer="https://auth.fleet.internal",
        expected_audience="drone-fleet-api",
        now_epoch=1795996800,
    ) == (True, "valid")

    expired_claims = dict(valid_claims, exp=1700000000)
    assert verify_auth_claims(
        expired_claims,
        expected_issuer="https://auth.fleet.internal",
        expected_audience="drone-fleet-api",
        now_epoch=1795996800,
    ) == (False, "token_expired")