"""CLI entrypoint for the weather simulator."""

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

from forecast import generate_forecast
from storms import generate_storm_cells
from weather import sample_weather


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Simulate regional weather, storms, and forecasts.")
    parser.add_argument(
        "--region-id",
        default=os.getenv("SIM_WEATHER_REGION", "ap-south-1"),
        help="Target region ID",
    )
    parser.add_argument(
        "--storms",
        type=int,
        default=int(os.getenv("SIM_WEATHER_STORMS", "2")),
        help="Number of simulated storm cells",
    )
    parser.add_argument(
        "--horizon-minutes",
        type=int,
        default=int(os.getenv("SIM_WEATHER_HORIZON_MINUTES", "30")),
        help="Forecast horizon in minutes",
    )
    parser.add_argument(
        "--step-minutes",
        type=int,
        default=int(os.getenv("SIM_WEATHER_STEP_MINUTES", "10")),
        help="Forecast step interval in minutes",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    current = sample_weather(region_id=args.region_id, step_index=0)
    storms = generate_storm_cells(region_id=args.region_id, count=args.storms)
    forecast = generate_forecast(
        region_id=args.region_id,
        horizon_minutes=args.horizon_minutes,
        step_minutes=args.step_minutes,
        storm_count=args.storms,
    )
    output = {
        "region_id": args.region_id,
        "observation": asdict(current),
        "storms": [asdict(s) for s in storms],
        "forecast": [asdict(f) for f in forecast],
    }
    print(json.dumps(output, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())