"""CLI entrypoint for autonomy and safety scenario simulation."""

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

from decision_simulator import simulate_autonomy_decision
from replanning_simulator import simulate_route_replan
from safety_scenarios import get_safety_scenario
from takeover_simulator import simulate_takeover_cycle


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Simulate autonomy decisions, takeovers, and safety scenarios.")
    parser.add_argument(
        "--scenario",
        default=os.getenv("SIM_SAFETY_SCENARIO", "geofence_boundary_approach"),
        help="Safety scenario name",
    )
    parser.add_argument(
        "--drone-id",
        default=os.getenv("SIM_AUTONOMY_DRONE", "drone-1"),
        help="Target drone ID",
    )
    parser.add_argument(
        "--mission-id",
        default=os.getenv("SIM_AUTONOMY_MISSION", "mission-1"),
        help="Target mission ID",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    scenario = get_safety_scenario(args.scenario)
    decision = simulate_autonomy_decision(
        decision_id="dec-sim-1",
        drone_id=args.drone_id,
        requested_mode="semi_autonomous",
        confidence_score=0.78,
        telemetry_fresh=True,
        human_approved=True,
    )
    takeover_events = simulate_takeover_cycle(
        session_id="takeover-sim-1",
        drone_id=args.drone_id,
        operator_id="pilot-1",
        fencing_token=101,
        previous_fencing_token=100,
    )
    replan = simulate_route_replan(
        plan_id="replan-sim-1",
        mission_id=args.mission_id,
        trigger_hazard=scenario.trigger_signal,
        current_altitude_m=65.0,
    )
    output = {
        "scenario": asdict(scenario),
        "decision": asdict(decision),
        "takeover": [asdict(t) for t in takeover_events],
        "replan": asdict(replan),
    }
    print(json.dumps(output, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())