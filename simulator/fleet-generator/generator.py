"""Generate reproducible fleets with synthetic identities and attributes."""

from __future__ import annotations

from dataclasses import asdict, dataclass
import random

try:
    from .distributions import Distributions
    from .profiles import PROFILES, DroneProfile
except ImportError:
    from distributions import Distributions
    from profiles import PROFILES, DroneProfile


@dataclass(frozen=True)
class FleetDrone:
    drone_id: str
    region_id: str
    profile: str
    max_speed_mps: float
    battery_capacity_wh: float
    payload_capacity_kg: float
    battery_percent: float
    status: str
    control_mode: str
    supports_autonomous_navigation: bool


class FleetGenerator:
    def __init__(self, seed: int = 42) -> None:
        self.seed = seed
        self._random = random.Random(seed)
        self._distribution = Distributions(seed + 100)
        self._profiles: tuple[DroneProfile, ...] = PROFILES

    def generate(
        self,
        count: int,
        regions: tuple[str, ...] = ("region-a", "region-b", "region-c"),
    ) -> list[FleetDrone]:
        if count < 0:
            raise ValueError("count cannot be negative")
        if not regions or any(not region.strip() for region in regions):
            raise ValueError("At least one non-empty region is required")

        result: list[FleetDrone] = []
        for index in range(count):
            profile = self._distribution.weighted_choice(
                self._profiles,
                (0.35, 0.45, 0.20),
            )
            battery = round(self._random.uniform(25.0, 100.0), 2)
            status = self._distribution.weighted_choice(
                ("available", "on_mission", "charging", "maintenance"),
                (0.55, 0.25, 0.15, 0.05),
            )
            # Modes describe simulation records only. They do not grant authority.
            mode = self._distribution.weighted_choice(
                ("human_controlled", "semi_autonomous", "fully_autonomous"),
                (0.25, 0.50, 0.25),
            )
            result.append(FleetDrone(
                drone_id=f"drone-{index + 1:07d}",
                region_id=regions[index % len(regions)],
                profile=profile.name,
                max_speed_mps=profile.max_speed_mps,
                battery_capacity_wh=profile.battery_capacity_wh,
                payload_capacity_kg=profile.payload_capacity_kg,
                battery_percent=battery,
                status=status,
                control_mode=mode,
                supports_autonomous_navigation=profile.supports_autonomous_navigation,
            ))
        return result

    @staticmethod
    def to_dicts(fleet: list[FleetDrone]) -> list[dict[str, object]]:
        return [asdict(drone) for drone in fleet]