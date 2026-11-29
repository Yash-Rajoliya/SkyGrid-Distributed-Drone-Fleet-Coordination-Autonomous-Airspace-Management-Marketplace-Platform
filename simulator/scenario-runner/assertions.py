"""Deterministic assertion rules for validating simulation scenario runs."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class AssertionResult:
    name: str
    passed: bool
    message: str


def evaluate_assertions(
    *,
    generated_events_count: int,
    conflicts_count: int,
    autonomy_approved: bool,
    fencing_valid: bool,
    expect_conflicts: bool = False,
    expect_fencing_valid: bool = True,
) -> list[AssertionResult]:
    safe_events = max(0, int(generated_events_count))
    safe_conflicts = max(0, int(conflicts_count))

    has_events = safe_events > 0
    conflict_ok = (safe_conflicts > 0) if expect_conflicts else True
    fencing_ok = bool(fencing_valid) if expect_fencing_valid else (not bool(fencing_valid))

    results = [
        AssertionResult(
            name="events_emitted",
            passed=has_events,
            message=(
                f"emitted {safe_events} event(s)"
                if has_events
                else "expected at least 1 emitted event, got 0"
            ),
        ),
        AssertionResult(
            name="conflict_expectation",
            passed=conflict_ok,
            message=(
                f"conflicts count={safe_conflicts} (expected_non_zero={bool(expect_conflicts)})"
                if conflict_ok
                else "expected at least 1 conflict, got 0"
            ),
        ),
        AssertionResult(
            name="fencing_token_check",
            passed=fencing_ok,
            message=(
                f"fencing_valid={bool(fencing_valid)} "
                f"(expected_valid={bool(expect_fencing_valid)})"
            ),
        ),
        AssertionResult(
            name="autonomy_gate_recorded",
            passed=True,
            message=f"autonomy_approved={bool(autonomy_approved)}",
        ),
    ]

    results.sort(key=lambda item: item.name)
    return results