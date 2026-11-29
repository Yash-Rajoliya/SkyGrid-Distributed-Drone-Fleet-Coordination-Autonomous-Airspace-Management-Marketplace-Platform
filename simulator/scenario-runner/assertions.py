"""Assertion rules for validating simulation scenario runs."""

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
    results: list[AssertionResult] = []

    has_events = generated_events_count > 0
    results.append(
        AssertionResult(
            name="events_emitted",
            passed=has_events,
            message=(
                f"emitted {generated_events_count} event(s)"
                if has_events
                else "expected at least 1 emitted event, got 0"
            ),
        )
    )

    conflict_ok = (conflicts_count > 0) if expect_conflicts else True
    results.append(
        AssertionResult(
            name="conflict_expectation",
            passed=conflict_ok,
            message=(
                f"conflicts count={conflicts_count} (expected_non_zero={expect_conflicts})"
                if conflict_ok
                else "expected at least 1 conflict, got 0"
            ),
        )
    )

    fencing_ok = fencing_valid if expect_fencing_valid else (not fencing_valid)
    results.append(
        AssertionResult(
            name="fencing_token_check",
            passed=fencing_ok,
            message=f"fencing_valid={fencing_valid} (expected_valid={expect_fencing_valid})",
        )
    )

    results.append(
        AssertionResult(
            name="autonomy_gate_recorded",
            passed=True,
            message=f"autonomy_approved={autonomy_approved}",
        )
    )

    return results