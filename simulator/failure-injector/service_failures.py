"""Service-level fault models (timeouts, 5xx bursts, circuit breakers)."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class ServiceFault:
    fault_id: str
    service_name: str
    fault_type: str  # timeout | http_5xx | circuit_open | degraded
    error_rate_pct: float
    timeout_ms: int
    circuit_state: str  # closed | half_open | open
    injected_at: str


def build_service_fault(
    *,
    fault_id: str,
    service_name: str,
    fault_type: str = "http_5xx",
    severity: int = 5,
    timestamp: datetime | None = None,
) -> ServiceFault:
    if not fault_id.strip() or not service_name.strip():
        raise ValueError("fault_id and service_name are required")
    if severity < 1 or severity > 10:
        raise ValueError("severity must be between 1 and 10")

    kind = fault_type.strip().lower()
    allowed = {"timeout", "http_5xx", "circuit_open", "degraded"}
    if kind not in allowed:
        raise ValueError(f"unsupported service fault_type '{fault_type}'")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc).isoformat()
    error_rate = round(min(100.0, severity * 10.0), 1) if kind != "timeout" else round(min(100.0, severity * 7.5), 1)
    timeout_ms = 2000 + severity * 500 if kind in {"timeout", "degraded"} else 1000
    circuit_state = "open" if kind == "circuit_open" or severity >= 8 else ("half_open" if severity >= 5 else "closed")

    return ServiceFault(
        fault_id=fault_id.strip(),
        service_name=service_name.strip(),
        fault_type=kind,
        error_rate_pct=error_rate,
        timeout_ms=timeout_ms,
        circuit_state=circuit_state,
        injected_at=ts,
    )