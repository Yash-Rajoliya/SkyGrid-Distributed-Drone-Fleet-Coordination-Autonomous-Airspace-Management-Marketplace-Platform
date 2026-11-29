"""Hyperscale benchmark aggregating multi-region cell capacity."""

from __future__ import annotations


def aggregate_hyperscale_capacity(region_capacities: dict[str, int]) -> dict[str, int]:
    total = sum(region_capacities.values())
    return {
        "regions": len(region_capacities),
        "total_capacity": total,
    }


def test_multi_region_hyperscale_aggregation() -> None:
    res = aggregate_hyperscale_capacity({"region-a": 10000, "region-b": 10000, "region-c": 10000})
    assert res["regions"] == 3
    assert res["total_capacity"] == 30000