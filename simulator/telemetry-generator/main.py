"""CLI entrypoint for the telemetry generator."""

from __future__ import annotations

import argparse
import json
import os
import sys
from pathlib import Path

CURRENT_DIR = Path(__file__).resolve().parent
if str(CURRENT_DIR) not in sys.path:
    sys.path.insert(0, str(CURRENT_DIR))

from generator import generate_telemetry_stream


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Generate simulated drone telemetry events.")
    parser.add_argument(
        "--region-id",
        default=os.getenv("SIM_TELEMETRY_REGION", "ap-south-1"),
        help="Target region ID",
    )
    parser.add_argument(
        "--drones",
        default=os.getenv("SIM_TELEMETRY_DRONES", "drone-1,drone-2"),
        help="Comma-separated drone IDs",
    )
    parser.add_argument(
        "--duration-seconds",
        type=float,
        default=10.0,
        help="Simulation duration in seconds",
    )
    parser.add_argument(
        "--burst-factor",
        type=float,
        default=1.0,
        help="Rate multiplier for telemetry intervals",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    drones = [d.strip() for d in args.drones.split(",") if d.strip()]
    events = generate_telemetry_stream(
        drone_ids=drones,
        region_id=args.region_id,
        duration_seconds=args.duration_seconds,
        burst_factor=args.burst_factor,
    )
    print(json.dumps(events, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())