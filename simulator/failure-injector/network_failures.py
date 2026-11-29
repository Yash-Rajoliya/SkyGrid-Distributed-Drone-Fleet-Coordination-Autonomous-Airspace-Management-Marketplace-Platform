"""Network fault models for infrastructure simulation."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class NetworkFault:
    fault_id: str
    fault_type: str  # packet_loss | latency_spike | partition | dns_error
    source: str
    target: str
    packet_loss_pct: float = 0.0
    extra_latency_ms: int = 0
    partitioned: bool = False
    dns_failed: bool = False
    injected_at: str = ""


def build_network_fault(
    *,
    fault_id: str,
    fault_type: str,
    source: str,
    target: str,
    severity: int = 5,
    timestamp: datetime | None = None,
) -> NetworkFault:
    if not fault_id.strip() or not source.strip() or not target.strip():
        raise ValueError("fault_id, source, and target are required")
    if severity < 1 or severity > 10:
        raise ValueError("severity must be between 1 and 10")

    kind = fault_type.strip().lower()
    allowed = {"packet_loss", "latency_spike", "partition", "dns_error"}
    if kind not in allowed:
        raise ValueError(f"unsupported network fault_type '{fault_type}'")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc).isoformat()
    loss_pct = round(min(95.0, severity * 8.5), 1) if kind == "packet_loss" else 0.0
    latency_ms = severity * 120 if kind in {"latency_spike", "packet_loss"} else 0
    partitioned = kind == "partition"
    dns_failed = kind == "dns_error"

    return NetworkFault(
        fault_id=fault_id.strip(),
        fault_type=kind,
        source=source.strip(),
        target=target.strip(),
        packet_loss_pct=loss_pct,
        extra_latency_ms=latency_ms,
        partitioned=partitioned,
        dns_failed=dns_failed,
        injected_at=ts,
    )