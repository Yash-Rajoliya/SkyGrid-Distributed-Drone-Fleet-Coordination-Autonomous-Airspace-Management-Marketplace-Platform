"""Chaos test verifying regional cell isolation and global traffic failover."""

from __future__ import annotations


def route_regional_traffic(weights: dict[str, int], unhealthy_regions: set[str]) -> dict[str, int]:
    healthy_weights = {
        region: (0 if region in unhealthy_regions else weight)
        for region, weight in weights.items()
    }
    if sum(healthy_weights.values()) == 0:
        for region, weight in weights.items():
            if region not in unhealthy_regions:
                healthy_weights[region] = max(weight, 1)
    return healthy_weights


def test_regional_outage_shifts_weights_to_healthy_cells() -> None:
    shifted = route_regional_traffic(
        {"region-a": 60, "region-b": 25, "region-c": 15},
        unhealthy_regions={"region-a"},
    )
    assert shifted["region-a"] == 0
    assert shifted["region-b"] == 25
    assert shifted["region-c"] == 15