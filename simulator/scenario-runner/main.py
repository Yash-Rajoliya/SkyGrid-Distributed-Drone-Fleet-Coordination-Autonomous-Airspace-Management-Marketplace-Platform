"""CLI entrypoint for the scenario runner."""

from __future__ import annotations

import argparse
import os
import sys
from pathlib import Path

CURRENT_DIR = Path(__file__).resolve().parent
if str(CURRENT_DIR) not in sys.path:
    sys.path.insert(0, str(CURRENT_DIR))

from report import format_json_report, format_markdown_report
from runner import run_scenario


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Execute simulation scenarios and generate reports.")
    parser.add_argument(
        "--scenario",
        default=os.getenv("SIM_RUNNER_SCENARIO", "urban_corridor_delivery"),
        help="Scenario name",
    )
    parser.add_argument(
        "--region-id",
        default=os.getenv("SIM_RUNNER_REGION", "ap-south-1"),
        help="Target region ID",
    )
    parser.add_argument(
        "--seed",
        type=int,
        default=int(os.getenv("SIM_RUNNER_SEED", "42")),
        help="Deterministic run seed",
    )
    parser.add_argument(
        "--duration-seconds",
        type=float,
        default=float(os.getenv("SIM_RUNNER_DURATION", "10.0")),
        help="Simulated duration in seconds",
    )
    parser.add_argument(
        "--drones",
        type=int,
        default=int(os.getenv("SIM_RUNNER_DRONES", "2")),
        help="Number of simulated drones",
    )
    parser.add_argument(
        "--expect-conflicts",
        action="store_true",
        default=os.getenv("SIM_RUNNER_EXPECT_CONFLICTS", "false").lower() == "true",
        help="Assert that conflicts are detected",
    )
    parser.add_argument(
        "--format",
        choices=("json", "markdown"),
        default=os.getenv("SIM_RUNNER_FORMAT", "json"),
        help="Output report format",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    result = run_scenario(
        scenario_name=args.scenario,
        region_id=args.region_id,
        seed=args.seed,
        duration_seconds=args.duration_seconds,
        drone_count=args.drones,
        expect_conflicts=args.expect_conflicts,
    )
    if args.format == "markdown":
        print(format_markdown_report(result))
    else:
        print(format_json_report(result))
    return 0 if result.passed else 1


if __name__ == "__main__":
    raise SystemExit(main())