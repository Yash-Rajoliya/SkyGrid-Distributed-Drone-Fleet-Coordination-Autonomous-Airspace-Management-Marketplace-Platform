"""Security tests for bearer token validation, clock skew boundaries, and claim integrity."""

from __future__ import annotations


def verify_auth_claims(
    claims: dict[str, object] | None,
    *,
    expected_issuer: str,
    expected_audience: str,
    now_epoch: int,
    clock_skew_seconds: int = 5,
) -> tuple[bool, str]:
    if not claims:
        return (False, "missing_token")
    if not claims.get("sub") or not isinstance(claims.get("sub"), str):
        return (False, "missing_subject")
    if claims.get("iss") != expected_issuer:
        return (False, "invalid_issuer")
    if claims.get("aud") != expected_audience:
        return (False, "invalid_audience")
    exp = claims.get("exp")
    if not isinstance(exp, int) or isinstance(exp, bool):
        return (False, "invalid_expiration_claim")
    if exp + clock_skew_seconds <= now_epoch:
        return (False, "token_expired")
    nbf = claims.get("nbf")
    if nbf is not None and (not isinstance(nbf, int) or isinstance(nbf, bool) or nbf - clock_skew_seconds > now_epoch):
        return (False, "token_not_yet_valid")
    return (True, "valid")


def test_authentication_claims_and_skew_edges() -> None:
    valid_claims = {
        "sub": "pilot-01",
        "iss": "https://auth.fleet.internal",
        "aud": "drone-fleet-api",
        "exp": 1795996803,
        "nbf": 1795996795,
    }
    assert verify_auth_claims(
        valid_claims,
        expected_issuer="https://auth.fleet.internal",
        expected_audience="drone-fleet-api",
        now_epoch=1795996800,
        clock_skew_seconds=5,
    ) == (True, "valid")

    expired_claims = dict(valid_claims, exp=1795996790)
    assert verify_auth_claims(
        expired_claims,
        expected_issuer="https://auth.fleet.internal",
        expected_audience="drone-fleet-api",
        now_epoch=1795996800,
        clock_skew_seconds=5,
    ) == (False, "token_expired")

    missing_sub = {k: v for k, v in valid_claims.items() if k != "sub"}
    assert verify_auth_claims(
        missing_sub,
        expected_issuer="https://auth.fleet.internal",
        expected_audience="drone-fleet-api",
        now_epoch=1795996800,
    ) == (False, "missing_subject")