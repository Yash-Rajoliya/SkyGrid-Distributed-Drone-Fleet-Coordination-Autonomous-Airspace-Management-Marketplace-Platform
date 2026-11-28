
import os
import sys
import unittest

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "src")))

from constraints import (
    Geofence,
    Point4D,
    RouteConstraints,
    validate_battery_reserve,
    validate_route,
)


class ConstraintTests(unittest.TestCase):
    def setUp(self):
        self.constraints = RouteConstraints(
            geofence=Geofence(
                min_x=0, min_y=0, max_x=1000, max_y=1000,
                min_altitude_m=10, max_altitude_m=120,
            ),
            max_speed_mps=30,
            max_climb_rate_mps=10,
            max_descent_rate_mps=10,
        )

    def test_valid_route_passes(self):
        route = [
            Point4D(10, 10, 30, 0),
            Point4D(100, 100, 40, 10),
            Point4D(200, 200, 40, 20),
        ]
        self.assertEqual(validate_route(route, self.constraints), [])

    def test_outside_geofence_is_reported(self):
        route = [
            Point4D(10, 10, 30, 0),
            Point4D(1200, 100, 40, 10),
        ]
        violations = validate_route(route, self.constraints)
        self.assertTrue(any("outside horizontal geofence" in item for item in violations))

    def test_non_increasing_time_is_reported(self):
        route = [Point4D(10, 10, 30, 5), Point4D(20, 20, 30, 5)]
        violations = validate_route(route, self.constraints)
        self.assertTrue(any("ETA must strictly increase" in item for item in violations))

    def test_battery_reserve_rejects_low_estimate(self):
        with self.assertRaises(ValueError):
            validate_battery_reserve(10, 20)


if __name__ == "__main__":
    unittest.main()
