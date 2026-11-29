"""CLI entrypoint for infrastructure fault injection."""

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

from injector import FaultScheduleEntry, run_fault_injection


def default_schedule(region_id: str) -> list[FaultScheduleEntry]:
    return [
        FaultScheduleEntry(
            domain="network",
            fault_type="latency_spike",
            source=f"telemetry-ingest-{region_id}",
            target=f"mission-coordinator-{region_id}",
            severity=5,
            offset_seconds=0.0,
            duration_seconds=30.0,
        ),
        FaultScheduleEntry(
            domain="service",
            fault_type="http_5xx",
            target=f"weather-adapter-{region_id}",
            severity=6,
            offset_seconds=5.0,
            duration_seconds=25.0,
        ),
        FaultScheduleEntry(
            domain="database",
            fault_type="replication_lag",
            target=f"fleet-db-{region_id}",
            severity=4,
            offset_seconds=10.0,
            duration_seconds=20.0,
        ),
        FaultScheduleEntry(
            domain="kafka",
            fault_type="consumer_lag",
            target=f"telemetry.events.{region_id}",
            severity=5,
            offset_seconds=2.0,
            duration_seconds=40.0,
        ),
    ]


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Simulate infrastructure fault injection.")
    parser.add_argument(
        "--region-id",
        default=os.getenv("SIM_FAULT_REGION", "ap-south-1"),
        help="Target region ID",
    )
    parser.add_argument(
        "--elapsed-seconds",
        type=float,
        default=float(os.getenv("SIM_FAULT_ELAPSED_SECONDS", "5.0")),
        help="Elapsed simulation seconds for evaluating active faults",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    entries = default_schedule(args.region_id)
    records = run_fault_injection(entries=entries, elapsed_seconds=args.elapsed_seconds)
    print(json.dumps([asdict(r) for r in records], indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())