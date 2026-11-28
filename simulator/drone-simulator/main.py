
## 2. Drone simulator

### `simulator/drone-simulator/main.py`

```python
"""Command-line entry point for the offline drone simulator."""

from __future__ import annotations

import argparse
import json
from dataclasses import asdict
from datetime import datetime, timezone

try:
    from .drone import Drone, DroneConfig
except ImportError:  # Supports direct script execution.
    from drone import Drone, DroneConfig


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--drone-id", default="drone-0001")
    parser.add_argument("--steps", type=int, default=10)
    parser.add_argument("--dt", type=float, default=1.0, help="Step duration in seconds")
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument("--speed", type=float, default=5.0, help="Target speed in m/s")
    return parser.parse_args()


def main() -> None:
    args = parse_args()
    if args.steps < 1:
        raise SystemExit("--steps must be at least 1")
    if args.dt <= 0:
        raise SystemExit("--dt must be greater than zero")

    drone = Drone(
        DroneConfig(drone_id=args.drone_id, target_speed_mps=args.speed),
        seed=args.seed,
    )

    samples = []
    for step in range(args.steps):
        state = drone.step(dt_seconds=args.dt)
        samples.append({
            "step": step,
            "timestamp": datetime.now(timezone.utc).isoformat(),
            **asdict(state),
        })

    print(json.dumps({
        "simulator": "drone-simulator",
        "seed": args.seed,
        "drone_id": args.drone_id,
        "samples": samples,
    }, indent=2))


if __name__ == "__main__":
    main()