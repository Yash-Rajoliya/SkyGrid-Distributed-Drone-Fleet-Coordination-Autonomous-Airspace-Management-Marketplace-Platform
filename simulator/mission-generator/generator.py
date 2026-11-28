"""Generate reproducible synthetic mission requests."""

from __future__ import annotations

from dataclasses import asdict, dataclass
import random
import uuid

try:
    from .scenarios import SCENARIOS, Scenario
    from .workloads import WORKLOADS, WorkloadProfile
except ImportError:
    from scenarios import SCENARIOS, Scenario
    from workloads import WORKLOADS, WorkloadProfile


@dataclass(frozen=True)
class Waypoint:
    x_m: float
    y_m: float
    altitude_m: float


@dataclass(frozen=True)
class MissionRequest:
    mission_id: str
    region_id: str
    priority: str
    autonomy_mode: str
    waypoints: tuple[Waypoint, ...]
    payload_kg: float
    requested_at_offset_seconds: int
    scenario: str


class MissionGenerator:
    PRIORITIES = ("emergency", "high", "normal", "low")
    MODES = ("human_controlled", "semi_autonomous", "fully_autonomous")

    def __init__(self, seed: int = 42) -> None:
        self.seed = seed
        self._rng = random.Random(seed)
        # Deterministic IDs make a seed reproducible across runs.
        self._namespace = uuid.UUID("c15f0d8a-0e25-4ed1-9c6c-93db61b5a927")

    def generate(
        self,
        count: int,
        scenario_name: str = "normal_operations",
    ) -> list[MissionRequest]:
        if count < 0:
            raise ValueError("count cannot be negative")
        if scenario_name not in SCENARIOS:
            raise ValueError(f"Unknown scenario: {scenario_name}")

        scenario: Scenario = SCENARIOS[scenario_name]
        workload: WorkloadProfile = WORKLOADS[scenario.workload]
        missions: list[MissionRequest] = []

        for index in range(count):
            waypoint_count = max(
                2,
                int(self._rng.gauss(workload.average_waypoints, 1.5)),
            )
            waypoints = tuple(
                Waypoint(
                    x_m=round(self._rng.uniform(-5000, 5000), 2),
                    y_m=round(self._rng.uniform(-5000, 5000), 2),
                    altitude_m=round(self._rng.uniform(30, 100), 2),
                )
                for _ in range(waypoint_count)
            )
            mission_id = str(uuid.uuid5(
                self._namespace,
                f"{self.seed}:{scenario_name}:{index}",
            ))
            missions.append(MissionRequest(
                mission_id=mission_id,
                region_id=f"region-{index % scenario.region_count + 1}",
                priority=self._rng.choices(
                    self.PRIORITIES,
                    weights=workload.priority_weights,
                    k=1,
                )[0],
                autonomy_mode=self._rng.choice(self.MODES),
                waypoints=waypoints,
                payload_kg=round(self._rng.uniform(0.0, 3.0), 2),
                requested_at_offset_seconds=int(
                    index * 60 / max(1, workload.missions_per_minute)
                ),
                scenario=scenario_name,
            ))

        return missions

    @staticmethod
    def to_dicts(missions: list[MissionRequest]) -> list[dict[str, object]]:
        return [asdict(mission) for mission in missions]