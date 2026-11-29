"""Chaos test verifying split-brain fencing and post-partition quorum reconciliation."""

from __future__ import annotations


def accept_fencing_write(
    *,
    quorum_reachable: bool,
    token: int,
    current_token: int,
    partition_healed: bool = True,
) -> dict[str, object]:
    if not quorum_reachable:
        return {"accepted": False, "reason": "no_quorum"}
    if not partition_healed:
        return {"accepted": False, "reason": "partition_reconciliation_pending"}
    if token <= current_token:
        return {"accepted": False, "reason": "stale_fencing_token"}
    return {"accepted": True, "reason": "committed", "token": token}


def test_partition_blocks_minority_and_requires_reconciliation_before_write() -> None:
    minority = accept_fencing_write(quorum_reachable=False, token=10, current_token=9, partition_healed=False)
    healing = accept_fencing_write(quorum_reachable=True, token=10, current_token=9, partition_healed=False)
    healed = accept_fencing_write(quorum_reachable=True, token=10, current_token=9, partition_healed=True)

    assert minority["accepted"] is False and minority["reason"] == "no_quorum"
    assert healing["accepted"] is False and healing["reason"] == "partition_reconciliation_pending"
    assert healed["accepted"] is True and healed["token"] == 10