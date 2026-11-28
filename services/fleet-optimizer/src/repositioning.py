
"""Advisory repositioning recommendations based on regional demand."""

from __future__ import annotations

from dataclasses import dataclass
import math


@dataclass(frozen=True)
class RegionCapacity:
    region_id: str
    available_drones: int
    forecast_missions: int
    target_buffer: int = 0


@dataclass(frozen=True)
class RepositioningSuggestion:
    source_region: str
    destination_region: str
    drone_count: int
    estimated_benefit: int


def suggest_repositioning(regions: list[RegionCapacity]) -> list[RepositioningSuggestion]:
    by_id: dict[str, RegionCapacity] = {}
    for region in regions:
        if not region.region_id or region.region_id in by_id:
            raise ValueError("region IDs must be non-empty and unique")
        if region.available_drones < 0 or region.forecast_missions < 0 or region.target_buffer < 0:
            raise ValueError("region counts cannot be negative")
        by_id[region.region_id] = region

    surplus: list[list[object]] = []
    deficit: list[list[object]] = []
    for region in sorted(regions, key=lambda r: r.region_id):
        target = region.forecast_missions + region.target_buffer
        delta = region.available_drones - target
        if delta > 0:
            surplus.append([region.region_id, delta])
        elif delta < 0:
            deficit.append([region.region_id, -delta])

    suggestions: list[RepositioningSuggestion] = []
    i = j = 0
    while i < len(surplus) and j < len(deficit):
        source, available = surplus[i]
        destination, needed = deficit[j]
        count = min(int(available), int(needed))
        if count > 0:
            suggestions.append(
                RepositioningSuggestion(
                    source_region=str(source),
                    destination_region=str(destination),
                    drone_count=count,
                    estimated_benefit=count,
                )
            )
            surplus[i][1] = int(available) - count
            deficit[j][1] = int(needed) - count
        if surplus[i][1] == 0:
            i += 1
        if deficit[j][1] == 0:
            j += 1
    return suggestions
