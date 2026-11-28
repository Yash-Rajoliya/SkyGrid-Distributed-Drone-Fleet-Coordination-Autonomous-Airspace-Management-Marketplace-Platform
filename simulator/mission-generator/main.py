"""CLI for generating synthetic mission workloads and scenarios."""

from __future__ import annotations

import argparse
import json

try:
    from .generator import MissionGenerator
    from .scenarios import SCENARIOS
except ImportError:
    from generator import MissionGenerator
    from scenarios import SCENARIOS


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--count", type=int, default=50)
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument(
        "--scenario",
        choices=sorted(SCENARIOS),
        default="normal_operations",
    )
    args = parser.parse_args()

    if args.count < 0:
        parser.error("--count cannot be negative")

    missions = MissionGenerator(seed=args.seed).generate(
        args.count,
        scenario_name=args.scenario,
    )
    scenario = SCENARIOS[args.scenario]

    print(json.dumps({
        "generator": "mission-generator",
        "seed": args.seed,
        "scenario": {
            "name": scenario.name,
            "description": scenario.description,
            "duration_seconds": scenario.duration_seconds,
            "injected_conditions": list(scenario.injected_conditions),
        },
        "count": len(missions),
        "missions": MissionGenerator.to_dicts(missions),
    }, indent=2))


if __name__ == "__main__":
    main()