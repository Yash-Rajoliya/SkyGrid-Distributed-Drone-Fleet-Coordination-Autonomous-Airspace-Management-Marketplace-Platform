
"""Fleet workload statistics and deterministic imbalance reporting."""

from __future__ import annotations

from collections import Counter
from dataclasses import dataclass
from statistics import mean
from typing import Mapping


@dataclass(frozen=True)
class FleetBalance:
    counts_by_region: dict[str, int]
    average_count: float
    max_region: str | None
    min_region: str | None
    spread: int


def summarize_regions(region_by_drone: Mapping[str, str]) -> FleetBalance:
    if any(not drone_id or not region for drone_id, region in region_by_drone.items()):
        raise ValueError("drone IDs and region IDs must be non-empty")

    counts = Counter(region_by_drone.values())
    if not counts:
        return FleetBalance({}, 0.0, None, None, 0)

    ordered = sorted(counts.items())
    max_region = min(
        (region for region, count in ordered if count == max(counts.values())),
    )
    min_region = min(
        (region for region, count in ordered if count == min(counts.values())),
    )
    values = list(counts.values())
    return FleetBalance(
        counts_by_region=dict(ordered),
        average_count=mean(values),
        max_region=max_region,
        min_region=min_region,
        spread=max(values) - min(values),
    )


def needs_rebalance(summary: FleetBalance, max_allowed_spread: int) -> bool:
    if max_allowed_spread < 0:
        raise ValueError("max_allowed_spread cannot be negative")
    return summary.spread > max_allowed_spread
