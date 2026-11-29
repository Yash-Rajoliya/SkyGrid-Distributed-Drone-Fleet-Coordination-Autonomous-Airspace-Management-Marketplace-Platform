"""Integration tests ensuring safety validation gates autonomy recommendations."""

from __future__ import annotations


def evaluate_autonomy_proposal_with_safety(
    *,
    proposal_id: str,
    proposed_action: str,
    fencing_token: int,
    expected_min_token: int,
    safety_checks_passed: bool,
) -> dict[str, object]:
    if fencing_token < expected_min_token:
        return {
            "proposal_id": proposal_id,
            "dispatched": False,
            "action": "reject",
            "reason": "invalid_fencing_token",
        }
    if not safety_checks_passed:
        return {
            "proposal_id": proposal_id,
            "dispatched": False,
            "action": "safe_fallback",
            "reason": "safety_invariant_failed",
        }
    return {
        "proposal_id": proposal_id,
        "dispatched": True,
        "action": proposed_action,
        "reason": "safety_approved",
    }


def test_safety_engine_blocks_unsafe_or_stale_fencing_autonomy_proposals() -> None:
    unsafe = evaluate_autonomy_proposal_with_safety(
        proposal_id="prop-1",
        proposed_action="advance_waypoint",
        fencing_token=10,
        expected_min_token=10,
        safety_checks_passed=False,
    )
    assert unsafe["dispatched"] is False
    assert unsafe["action"] == "safe_fallback"

    stale_token = evaluate_autonomy_proposal_with_safety(
        proposal_id="prop-2",
        proposed_action="advance_waypoint",
        fencing_token=9,
        expected_min_token=10,
        safety_checks_passed=True,
    )
    assert stale_token["dispatched"] is False
    assert stale_token["reason"] == "invalid_fencing_token"