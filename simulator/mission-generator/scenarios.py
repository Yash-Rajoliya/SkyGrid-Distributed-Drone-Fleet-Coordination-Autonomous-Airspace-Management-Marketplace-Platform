"""Named test scenarios for reliability and safety-control integration tests."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class Scenario:
    name: str
    description: str
    workload: str
    duration_seconds: int
    region_count: int
    injected_conditions: tuple[str, ...]


SCENARIOS: dict[str, Scenario] = {
    "normal_operations": Scenario(
        name="normal_operations",
        description="Nominal workload across multiple regions",
        workload="steady",
        duration_seconds=600,
        region_count=3,
        injected_conditions=(),
    ),
    "peak_traffic": Scenario(
        name="peak_traffic",
        description="High arrival rate and queue pressure",
        workload="peak",
        duration_seconds=300,
        region_count=3,
        injected_conditions=("queue_pressure",),
    ),
    "regional_outage": Scenario(
        name="regional_outage",
        description="Simulate one regional service becoming unavailable",
        workload="steady",
        duration_seconds=600,
        region_count=3,
        injected_conditions=("regional_api_outage", "failover_observation"),
    ),
    "communications_degradation": Scenario(
        name="communications_degradation",
        description="Synthetic loss and latency on telemetry links",
        workload="steady",
        duration_seconds=300,
        region_count=2,
        injected_conditions=("communication_loss", "high_latency"),
    ),
    "low_battery": Scenario(
        name="low_battery",
        description="Generate missions involving low-battery drone records",
        workload="steady",
        duration_seconds=300,
        region_count=2,
        injected_conditions=("low_battery", "reserve_policy_check"),
    ),
    "airspace_conflict": Scenario(
        name="airspace_conflict",
        description="Generate overlapping route intents for conflict-engine tests",
        workload="steady",
        duration_seconds=300,
        region_count=1,
        injected_conditions=("overlapping_route_intents", "separation_policy_check"),
    ),
}