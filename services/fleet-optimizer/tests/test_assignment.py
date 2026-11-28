
import os
import sys
import unittest

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "src")))

from assignment import Drone, Mission, assign_missions, assignment_score


class AssignmentTests(unittest.TestCase):
    def setUp(self):
        self.drones = [
            Drone("drone-a", "region-1", 0, 0, 90, 5),
            Drone("drone-b", "region-1", 100, 0, 80, 2),
            Drone("drone-c", "region-2", 0, 0, 95, 10),
        ]
        self.missions = [
            Mission("mission-a", "region-1", 10, 0, 40, 1, priority=2),
            Mission("mission-b", "region-1", 90, 0, 30, 1, priority=1),
            Mission("mission-c", "region-2", 5, 0, 40, 2, priority=3),
        ]

    def test_assignment_respects_region_and_uniqueness(self):
        assignments = assign_missions(self.drones, self.missions)
        self.assertEqual(len(assignments), 3)
        self.assertEqual(len({a.drone_id for a in assignments}), len(assignments))
        self.assertEqual(len({a.mission_id for a in assignments}), len(assignments))

    def test_incompatible_drone_has_infinite_cost(self):
        mission = Mission("mission-x", "region-1", 10, 0, 95, 1)
        self.assertEqual(assignment_score(self.drones[0], mission), float("inf"))

    def test_assignments_are_deterministic(self):
        first = assign_missions(self.drones, self.missions)
        second = assign_missions(list(reversed(self.drones)), self.missions)
        self.assertEqual(first, second)

    def test_duplicate_ids_rejected(self):
        duplicate = [self.drones[0], self.drones[0]]
        with self.assertRaises(ValueError):
            assign_missions(duplicate, self.missions)


if __name__ == "__main__":
    unittest.main()
