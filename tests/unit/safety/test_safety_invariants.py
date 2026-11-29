"""Unit tests for deterministic safety checks and monotonic fencing tokens."""

from __future__ import annotations


def validate_fencing_and_separation(
    *,
    incoming_token: int,
    last_accepted_token: int,
    horizontal_separation_m: float,
    vertical_separation_m: float,
    min_horizontal_m: float = 150.0,
    min_vertical_m: float = 20.0,
) -> tuple[bool, list[str]]:
    violations: list[str] = []
    if incoming_token <= last_accepted_token:
        violations.append("stale_or_non_monotonic_fencing_token")
    if horizontal_separation_m < min_horizontal_m and vertical_separation_m < min_vertical_m:
        violations.append("separation_minimum_breached")
    return (len(violations) == 0, violations)


def test_fencing_token_monotonicity() -> None:
    valid, issues = validate_fencing_and_separation(
        incoming_token=12,
        last_accepted_token=11,
        horizontal_separation_m=220.0,
        vertical_separation_m=30.0,
    )
    assert valid is True
    assert issues == []

    stale_valid, stale_issues = validate_fencing_and_separation(
        incoming_token=11,
        last_accepted_token=11,
        horizontal_separation_m=220.0,
        vertical_separation_m=30.0,
    )
    assert stale_valid is False
    assert "stale_or_non_monotonic_fencing_token" in stale_issues


def test_separation_breach_detection() -> None:
    ok, issues = validate_fencing_and_separation(
        incoming_token=15,
        last_accepted_token=14,
        horizontal_separation_m=80.0,
        vertical_separation_m=5.0,
    )
    assert ok is False
    assert "separation_minimum_breached" in issues