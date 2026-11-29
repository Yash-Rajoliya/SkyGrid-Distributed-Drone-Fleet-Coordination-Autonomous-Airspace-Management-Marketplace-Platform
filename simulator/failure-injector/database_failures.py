"""Database fault models (pool exhaustion, lock contention, replication lag)."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class DatabaseFault:
    fault_id: str
    database_name: str
    fault_type: str  # pool_exhausted | lock_contention | replication_lag | query_timeout
    replication_lag_ms: int
    lock_wait_ms: int
    pool_utilization_pct: float
    injected_at: str


def build_database_fault(
    *,
    fault_id: str,
    database_name: str,
    fault_type: str = "replication_lag",
    severity: int = 5,
    timestamp: datetime | None = None,
) -> DatabaseFault:
    if not fault_id.strip() or not database_name.strip():
        raise ValueError("fault_id and database_name are required")
    if severity < 1 or severity > 10:
        raise ValueError("severity must be between 1 and 10")

    kind = fault_type.strip().lower()
    allowed = {"pool_exhausted", "lock_contention", "replication_lag", "query_timeout"}
    if kind not in allowed:
        raise ValueError(f"unsupported database fault_type '{fault_type}'")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc).isoformat()
    lag_ms = severity * 450 if kind == "replication_lag" else severity * 100
    lock_ms = severity * 350 if kind in {"lock_contention", "query_timeout"} else 50
    pool_pct = 100.0 if kind == "pool_exhausted" else round(min(98.0, 40.0 + severity * 5.5), 1)

    return DatabaseFault(
        fault_id=fault_id.strip(),
        database_name=database_name.strip(),
        fault_type=kind,
        replication_lag_ms=lag_ms,
        lock_wait_ms=lock_ms,
        pool_utilization_pct=pool_pct,
        injected_at=ts,
    )