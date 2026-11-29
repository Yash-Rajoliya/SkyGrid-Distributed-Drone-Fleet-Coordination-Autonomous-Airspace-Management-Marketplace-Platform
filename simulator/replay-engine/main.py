"""CLI entrypoint for the deterministic replay engine."""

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

from replay import replay_timeline
from timeline import build_timeline


def default_sample_events() -> list[dict[str, object]]:
    return [
        {
            "eventId": "evt-2",
            "droneId": "drone-1",
            "eventType": "battery",
            "timestamp": "2026-11-29T00:00:02Z",
            "batteryPercent": 92.0,
        },
        {
            "eventId": "evt-1",
            "droneId": "drone-1",
            "eventType": "position",
            "timestamp": "2026-11-29T00:00:01Z",
            "position": {"latitude": 18.5204, "longitude": 73.8567, "altitudeM": 60.0},
        },
        {
            "eventId": "evt-1",
            "droneId": "drone-1",
            "eventType": "position",
            "timestamp": "2026-11-29T00:00:01Z",
            "position": {"latitude": 18.5204, "longitude": 73.8567, "altitudeM": 60.0},
        },
    ]


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Replay simulation events deterministically.")
    parser.add_argument(
        "--input-file",
        default=os.getenv("SIM_REPLAY_INPUT_FILE", ""),
        help="Optional path to JSON file containing an array of events",
    )
    parser.add_argument(
        "--max-steps",
        type=int,
        default=None,
        help="Optional maximum number of steps to replay",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    if args.input_file:
        with open(args.input_file, "r", encoding="utf-8") as fh:
            raw_events = json.load(fh)
        if not isinstance(raw_events, list):
            raise ValueError("input JSON must be a list of events")
    else:
        raw_events = default_sample_events()

    ordered = build_timeline(raw_events)
    result = replay_timeline(ordered, max_steps=args.max_steps)
    print(json.dumps(asdict(result), indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())