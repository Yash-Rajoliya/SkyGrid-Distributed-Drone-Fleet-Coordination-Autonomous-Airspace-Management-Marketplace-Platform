
import os
import sys
import unittest

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "src")))

from constraints import Geofence, Point4D, RouteConstraints
from four_d_planner import FourDPlanner
from planner import PlanningMode, PlanningRequest


def make_request(start_time=0, goal_time=20):
    constraints = RouteConstraints(
        geofence=Geofence(0, 0, 1000, 1000, 10, 120),
        max_speed_mps=30,
        max_climb_rate_mps=10,
        max_descent_rate_mps=10,
    )
    return PlanningRequest(
        mission_id="mission-1",
        region_id="region-1",
        start=Point4D(10, 10, 30, start_time),
        goal=Point4D(200, 200, 40, goal_time),
        constraints=constraints,
        mode=PlanningMode.FOUR_D,
    )


class FourDPlannerTests(unittest.TestCase):
    def test_valid_time_aware_route_is_feasible(self):
        result = FourDPlanner().plan(make_request())
        self.assertTrue(result.feasible, result.violations)
        self.assertTrue(result.advisory_only)

    def test_invalid_time_window_is_rejected(self):
        result = FourDPlanner().plan(make_request(start_time=10, goal_time=5))
        self.assertFalse(result.feasible)

    def test_interpolation_preserves_requested_time(self):
        a = Point4D(0, 0, 20, 0)
        b = Point4D(100, 50, 40, 10)
        mid = FourDPlanner.interpolate(a, b, 5)
        self.assertEqual(mid.time_s, 5)
        self.assertAlmostEqual(mid.x, 50)
        self.assertAlmostEqual(mid.y, 25)
        self.assertAlmostEqual(mid.altitude_m, 30)

    def test_interpolation_rejects_time_outside_segment(self):
        with self.assertRaises(ValueError):
            FourDPlanner.interpolate(
                Point4D(0, 0, 20, 0),
                Point4D(100, 50, 40, 10),
                15,
            )


if __name__ == "__main__":
    unittest.main()
