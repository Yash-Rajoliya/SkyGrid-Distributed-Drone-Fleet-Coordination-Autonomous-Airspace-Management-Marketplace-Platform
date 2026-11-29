"""Infrastructure fault injection orchestrator."""

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timedelta, timezone

from database_failures import build_database_fault
from kafka_failures import build_kafka_fault
from network_failures import build_network_fault
from service_failures import build_service_fault


@dataclass(frozen=True)
class FaultScheduleEntry:
    domain: str  # network | service | database | kafka
    fault_type: str
    target: str
    source: str = "simulator"
    severity: int = 5
    offset_seconds: float = 0.0
    duration_seconds: float = 30.0


@dataclass(frozen=True)
class InjectedFaultRecord:
    schedule_index: int
    domain: str
    active: bool
    starts_at: str
    ends_at: str
    details: dict[str, object]


def run_fault_injection(
    *,
    entries: list[FaultScheduleEntry],
    elapsed_seconds: float = 0.0,
    start_time: datetime | None = None,
) -> list[InjectedFaultRecord]:
    if elapsed_seconds < 0:
        raise ValueError("elapsed_seconds must be non-negative")

    base_ts = (start_time or datetime.now(timezone.utc)).astimezone(timezone.utc)
    records: list[InjectedFaultRecord] = []

    for idx, entry in enumerate(entries):
        fid = f"flt-{entry.domain}-{idx + 1}"
        fault_start = base_ts + timedelta(seconds=entry.offset_seconds)
        fault_end = fault_start + timedelta(seconds=max(1.0, entry.duration_seconds))
        active = entry.offset_seconds <= elapsed_seconds <= (entry.offset_seconds + max(1.0, entry.duration_seconds))

        dom = entry.domain.strip().lower()
        if dom == "network":
            obj = build_network_fault(
                fault_id=fid,
                fault_type=entry.fault_type,
                source=entry.source,
                target=entry.target,
                severity=entry.severity,
                timestamp=fault_start,
            )
        elif dom == "service":
            obj = build_service_fault(
                fault_id=fid,
                service_name=entry.target,
                fault_type=entry.fault_type,
                severity=entry.severity,
                timestamp=fault_start,
            )
        elif dom == "database":
            obj = build_database_fault(
                fault_id=fid,
                database_name=entry.target,
                fault_type=entry.fault_type,
                severity=entry.severity,
                timestamp=fault_start,
            )
        elif dom == "kafka":
            obj = build_kafka_fault(
                fault_id=fid,
                topic=entry.target,
                fault_type=entry.fault_type,
                severity=entry.severity,
                timestamp=fault_start,
            )
        else:
            raise ValueError(f"unsupported fault domain '{entry.domain}'")

        records.append(
            InjectedFaultRecord(
                schedule_index=idx,
                domain=dom,
                active=active,
                starts_at=fault_start.isoformat(),
                ends_at=fault_end.isoformat(),
                details=asdict(obj),
            )
        )

    return records