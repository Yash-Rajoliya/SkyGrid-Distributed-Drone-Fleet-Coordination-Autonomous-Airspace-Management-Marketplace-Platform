"""Kafka messaging fault models (consumer lag, broker unavailable, rebalance)."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone


@dataclass(frozen=True)
class KafkaFault:
    fault_id: str
    topic: str
    fault_type: str  # consumer_lag | broker_down | producer_backpressure | rebalance_storm
    consumer_lag_messages: int
    broker_available: bool
    rebalance_active: bool
    injected_at: str


def build_kafka_fault(
    *,
    fault_id: str,
    topic: str,
    fault_type: str = "consumer_lag",
    severity: int = 5,
    timestamp: datetime | None = None,
) -> KafkaFault:
    if not fault_id.strip() or not topic.strip():
        raise ValueError("fault_id and topic are required")
    if severity < 1 or severity > 10:
        raise ValueError("severity must be between 1 and 10")

    kind = fault_type.strip().lower()
    allowed = {"consumer_lag", "broker_down", "producer_backpressure", "rebalance_storm"}
    if kind not in allowed:
        raise ValueError(f"unsupported kafka fault_type '{fault_type}'")

    ts = (timestamp or datetime.now(timezone.utc)).astimezone(timezone.utc).isoformat()
    lag = severity * 2500 if kind in {"consumer_lag", "producer_backpressure"} else severity * 500
    broker_ok = kind != "broker_down"
    rebalancing = kind == "rebalance_storm"

    return KafkaFault(
        fault_id=fault_id.strip(),
        topic=topic.strip(),
        fault_type=kind,
        consumer_lag_messages=lag,
        broker_available=broker_ok,
        rebalance_active=rebalancing,
        injected_at=ts,
    )