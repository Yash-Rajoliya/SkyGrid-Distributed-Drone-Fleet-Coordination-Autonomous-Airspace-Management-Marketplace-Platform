"""Chaos test verifying read/write degradation, failover, and post-failover reconciliation."""

from __future__ import annotations


def handle_db_request(
    *,
    primary_healthy: bool,
    replica_healthy: bool,
    is_write: bool,
    pending_writes_reconciled: bool = True,
) -> dict[str, object]:
    if primary_healthy and pending_writes_reconciled:
        return {"ok": True, "target": "primary", "degraded": False}
    if primary_healthy and not pending_writes_reconciled:
        return {"ok": False, "retryable": True, "reason": "recovery_catchup_in_progress"}
    if not is_write and replica_healthy:
        return {"ok": True, "target": "read_replica", "degraded": True}
    return {"ok": False, "retryable": True, "reason": "primary_unavailable"}


def test_db_primary_failure_failover_and_reconciled_recovery() -> None:
    read_res = handle_db_request(primary_healthy=False, replica_healthy=True, is_write=False)
    write_res = handle_db_request(primary_healthy=False, replica_healthy=True, is_write=True)
    catchup_res = handle_db_request(
        primary_healthy=True,
        replica_healthy=True,
        is_write=True,
        pending_writes_reconciled=False,
    )
    recovered_res = handle_db_request(
        primary_healthy=True,
        replica_healthy=True,
        is_write=True,
        pending_writes_reconciled=True,
    )

    assert read_res["ok"] is True and read_res["target"] == "read_replica"
    assert write_res["ok"] is False and write_res["retryable"] is True
    assert catchup_res["ok"] is False and catchup_res["reason"] == "recovery_catchup_in_progress"
    assert recovered_res["ok"] is True and recovered_res["degraded"] is False