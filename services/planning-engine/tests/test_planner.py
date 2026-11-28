
import os
import sys
import unittest

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "src")))

from constraints import Geofence, Point4D, RouteConstraints
from global_planner import GlobalPlanner
from planner import BaselinePlanner, PlanningError, PlanningRequest
from regional_planner import RegionalPlanner
from weather_replanner import WeatherAssessment, WeatherReplanner, assess_weather
from battery_planner import BatteryModel, estimate_battery
from rl_planner import RLPlanner


def make_request(candidates=()):
    return PlanningRequest(
        mission_id="mission-1",
        region_id="region-1",
        start=Point4D(10, 10, 30, 0),
        goal=Point4D(200, 200, 40, 30),
        constraints=RouteConstraints(
            geofence=Geofence(0, 0, 1000, 1000, 10, 120),
            max_speed_mps=30,
            max_climb_rate_mps=10,
            max_descent_rate_mps=10,
            min_battery_reserve_pct=20,
        ),
        candidate_waypoints=tuple(candidates),
    )


class PlannerTests(unittest.TestCase):
    def test_baseline_planner_returns_advisory_result(self):
        result = BaselinePlanner().plan(make_request())
        self.assertTrue(result.feasible, result.violations)
        self.assertTrue(result.advisory_only)
        self.assertEqual(result.mission_id, "mission-1")

    def test_global_planner_returns_feasible_candidate(self):
        candidates = (
            Point4D(100, 100, 35, 15),
            Point4D(150, 150, 35, 20),
        )
        result = GlobalPlanner().plan(make_request(candidates))
        self.assertTrue(result.feasible, result.violations)

    def test_regional_planner_rejects_unowned_region(self):
        planner = RegionalPlanner({"region-2"})
        with self.assertRaises(PlanningError):
            planner.plan(make_request())

    def test_stale_weather_blocks_replanning(self):
        weather = WeatherAssessment(
            observed_at_s=1,
            max_wind_mps=2,
            precipitation_mm_per_hour=0,
            visibility_m=1000,
            max_allowed_wind_mps=10,
            min_allowed_visibility_m=200,
            max_allowed_precipitation_mm_per_hour=5,
        )
        safe, reason = assess_weather(weather, now_s=100, max_age_s=10)
        self.assertFalse(safe)
        self.assertIn("stale", reason)

        with self.assertRaises(PlanningError):
            WeatherReplanner().plan(make_request(), weather, now_s=100, max_age_s=10)

    def test_battery_estimate_includes_reserve(self):
        route = [
            Point4D(0, 0, 20, 0),
            Point4D(100, 0, 30, 20),
        ]
        estimate = estimate_battery(
            route,
            starting_pct=100,
            model=BatteryModel(
                usable_capacity_wh=200,
                cruise_power_w=100,
                climb_extra_power_w=20,
                reserve_pct=20,
                safety_factor=1.25,
            ),
        )
        self.assertGreaterEqual(estimate.estimated_remaining_pct, 20)
        self.assertTrue(estimate.feasible)

    def test_rl_policy_output_is_revalidated(self):
        class Policy:
            def propose(self, _request):
                return [Point4D(5000, 5000, 30, 15)]

        result = RLPlanner(Policy()).plan(make_request())
        self.assertFalse(result.feasible)
        self.assertTrue(result.advisory_only)


if __name__ == "__main__":
    unittest.main()
