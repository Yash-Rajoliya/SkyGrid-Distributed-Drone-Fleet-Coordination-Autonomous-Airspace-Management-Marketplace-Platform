"""CLI for generating synthetic drone fleet records."""

from __future__ import annotations

import argparse
import json

try:
    from .generator import FleetGenerator
except ImportError:
    from generator import FleetGenerator


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--count", type=int, default=100)
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument("--regions", default="region-a,region-b,region-c")
    args = parser.parse_args()

    if args.count < 0:
        parser.error("--count cannot be negative")

    regions = tuple(part.strip() for part in args.regions.split(",") if part.strip())
    if not regions:
        parser.error("--regions must contain at least one region")

    fleet = FleetGenerator(seed=args.seed).generate(args.count, regions)
    print(json.dumps({
        "generator": "fleet-generator",
        "seed": args.seed,
        "count": len(fleet),
        "regions": list(regions),
        "drones": FleetGenerator.to_dicts(fleet),
    }, indent=2))


if __name__ == "__main__":
    main()