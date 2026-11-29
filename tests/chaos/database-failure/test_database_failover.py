"""Chaos test verifying read/write degradation and failover behavior during primary DB outage."""

from __future__ import annotations


def handle_db_request(*, primary_healthy: bool, replica_healthy: bool, is_write: bool) -> dict[str, object]:
    if primary_healthy:
        return {"ok": True, "target": "primary"}
    if not is_write and replica_healthy:
        return {"ok": True, "target": "read_replica", "degraded": True}
    return {"ok": False, "retryable": True, "reason": "primary_unavailable"}


def test_db_primary_failure_allows_reads_on_replica_and_rejects_writes_cleanly() -> None:
    read_res = handle_db_request(primary_healthy=False, replica_healthy=True, is_write=False)
    write_res = handle_db_request(primary_healthy=False, replica_healthy=True, is_write=True)

    assert read_res["ok"] is True
    assert read_res["target"] == "read_replica"
    assert write_res["ok"] is False
    assert write_res["retryable"] is True