"""CLI entrypoint for the mission workload generator."""

from __future__ import annotations

import argparse
from dataclasses import asdict
import json
import os
import sys
from pathlib import Path

CURRENT_DIR = Path(__file__).resolve().parent
if str(CURRENT_DIR) not in sys.path:
    sys.path.insert(0, str(CURRENT_DIR))

from generator import generate_missions
from scenarios import get_scenario
from workloads import get_workload_profile


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Generate simulated fleet missions.")
    parser.add_argument(
        "--workload",
        default=os.getenv("SIM_MISSION_WORKLOAD", "steady_dispatch"),
        help="Workload profile name",
    )
    parser.add_argument(
        "--scenario",
        default=os.getenv("SIM_MISSION_SCENARIO", "urban_corridor_delivery"),
        help="Mission scenario name",
    )
    parser.add_argument(
        "--count",
        type=int,
        default=None,
        help="Optional override for mission count",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    workload = get_workload_profile(args.workload)
    scenario = get_scenario(args.scenario)
    missions = generate_missions(workload, scenario, count_override=args.count)
    print(json.dumps([asdict(m) for m in missions], indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())