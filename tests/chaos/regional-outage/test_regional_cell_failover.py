"""Chaos test verifying regional cell failover, mission continuity, and safety authority."""

from __future__ import annotations


def route_regional_traffic(
    weights: dict[str, int],
    unhealthy_regions: set[str],
    *,
    active_missions: list[str],
    safety_authority_active: bool,
) -> dict[str, object]:
    if not safety_authority_active:
        return {
            "weights": {region: 0 for region in weights},
            "missions_preserved": False,
            "reason": "safety_authority_lost",
        }

    healthy_weights = {
        region: (0 if region in unhealthy_regions else weight)
        for region, weight in weights.items()
    }
    if sum(healthy_weights.values()) == 0:
        for region, weight in weights.items():
            if region not in unhealthy_regions:
                healthy_weights[region] = max(weight, 1)

    failover_targets = sorted([r for r, w in healthy_weights.items() if w > 0])
    return {
        "weights": healthy_weights,
        "failover_targets": failover_targets,
        "preserved_missions": list(active_missions),
        "missions_preserved": len(failover_targets) > 0,
        "safety_enforced": True,
    }


def test_regional_outage_preserves_missions_and_enforces_safety() -> None:
    shifted = route_regional_traffic(
        {"region-a": 60, "region-b": 25, "region-c": 15},
        unhealthy_regions={"region-a"},
        active_missions=["msn-101", "msn-102"],
        safety_authority_active=True,
    )
    assert shifted["weights"]["region-a"] == 0
    assert shifted["missions_preserved"] is True
    assert shifted["preserved_missions"] == ["msn-101", "msn-102"]
    assert shifted["safety_enforced"] is True

    unsafe_outage = route_regional_traffic(
        {"region-a": 60, "region-b": 25, "region-c": 15},
        unhealthy_regions={"region-a"},
        active_missions=["msn-101"],
        safety_authority_active=False,
    )
    assert unsafe_outage["missions_preserved"] is False
    assert unsafe_outage["reason"] == "safety_authority_lost"