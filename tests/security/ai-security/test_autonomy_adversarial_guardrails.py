"""AI security tests guarding autonomy models against out-of-bounds, poisoned, or unverified inputs."""

from __future__ import annotations


def validate_autonomy_input(
    *,
    confidence: float,
    proposed_altitude_m: float,
    max_altitude_m: float,
    contains_untrusted_override: bool,
) -> tuple[bool, str]:
    if contains_untrusted_override:
        return (False, "prompt_or_payload_override_rejected")
    if not (0.0 <= confidence <= 1.0):
        return (False, "invalid_confidence_bounds")
    if proposed_altitude_m < 0.0 or proposed_altitude_m > max_altitude_m:
        return (False, "altitude_envelope_violation")
    return (True, "safe_to_evaluate")


def test_ai_security_rejects_override_and_altitude_violations() -> None:
    assert validate_autonomy_input(
        confidence=0.95,
        proposed_altitude_m=80.0,
        max_altitude_m=120.0,
        contains_untrusted_override=False,
    ) == (True, "safe_to_evaluate")

    assert validate_autonomy_input(
        confidence=0.99,
        proposed_altitude_m=90.0,
        max_altitude_m=120.0,
        contains_untrusted_override=True,
    ) == (False, "prompt_or_payload_override_rejected")

    assert validate_autonomy_input(
        confidence=0.90,
        proposed_altitude_m=500.0,
        max_altitude_m=120.0,
        contains_untrusted_override=False,
    ) == (False, "altitude_envelope_violation")