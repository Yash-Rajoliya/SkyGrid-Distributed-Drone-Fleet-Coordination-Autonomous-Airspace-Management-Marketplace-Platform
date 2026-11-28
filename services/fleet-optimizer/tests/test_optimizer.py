
import os
import sys
import unittest

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "src")))

from assignment import Drone, Mission
from battery_optimizer import BatteryProfile, evaluate_battery
from batching import Task, batch_tasks
from charging_optimizer import ChargingCandidate, prioritize_charging
from fleet_balance import summarize_regions, needs_rebalance
from optimizer import FleetOptimizationRequest, optimize_fleet
from repositioning import RegionCapacity, suggest_repositioning


class FleetOptimizerTests(unittest.TestCase):
    def test_low_battery_is_ineligible(self):
        decision = evaluate_battery(BatteryProfile(
            current_pct=30,
            estimated_mission_consumption_pct=15,
            return_reserve_pct=20,
            uncertainty_margin_pct=5,
        ))
        self.assertFalse(decision.feasible)

    def test_charging_priority_puts_stranded_risk_first(self):
        candidates = [
            ChargingCandidate("d1", 10, 1, 50, stranded_risk=False),
            ChargingCandidate("d2", 50, 2, 20, stranded_risk=True),
        ]
        result = prioritize_charging(candidates)
        self.assertEqual(result[0].drone_id, "d2")

    def test_region_balance_detects_spread(self):
        summary = summarize_regions({
            "d1": "north", "d2": "north", "d3": "north",
            "d4": "south",
        })
        self.assertTrue(needs_rebalance(summary, max_allowed_spread=1))

    def test_repositioning_suggests_transfer(self):
        suggestions = suggest_repositioning([
            RegionCapacity("north", available_drones=5, forecast_missions=2),
            RegionCapacity("south", available_drones=1, forecast_missions=4),
        ])
        self.assertEqual(len(suggestions), 1)
        self.assertEqual(suggestions[0].source_region, "north")
        self.assertEqual(suggestions[0].destination_region, "south")
        self.assertEqual(suggestions[0].drone_count, 3)

    def test_batching_obeys_payload_and_size_limits(self):
        tasks = [
            Task("t1", "r1", "delivery", 2, 2),
            Task("t2", "r1", "delivery", 3, 1),
            Task("t3", "r1", "delivery", 1, 0),
        ]
        batches = batch_tasks(tasks, max_tasks_per_batch=2, max_payload_kg=4)
        for batch in batches:
            self.assertLessEqual(len(batch.tasks), 2)
            self.assertLessEqual(batch.total_payload_kg, 4)

    def test_orchestration_returns_advisory_result(self):
        request = FleetOptimizationRequest(
            drones=(Drone("d1", "r1", 0, 0, 90, 5),),
            missions=(Mission("m1", "r1", 1, 1, 30, 1),),
            battery_profiles={
                "d1": BatteryProfile(90, 10, 20, uncertainty_margin_pct=5)
            },
            region_by_drone={"d1": "r1"},
        )
        result = optimize_fleet(request)
        self.assertTrue(result.advisory_only)
        self.assertEqual(len(result.assignments), 1)


if __name__ == "__main__":
    unittest.main()
