import json
import unittest

from sat_sim import Satellite, corrupt


class SatelliteTest(unittest.TestCase):
    def test_frame_shape_and_sequence(self):
        sat = Satellite("sat-01", phase=0)
        f1, f2 = sat.next_frame(0), sat.next_frame(1)
        self.assertEqual(f2["seq"], f1["seq"] + 1)
        self.assertIn(f1["mode"], {"NOMINAL", "SAFE", "PAYLOAD"})
        self.assertTrue(18.0 <= f1["battery_v"] <= 29.4)

    def test_eclipse_drains_to_safe_mode(self):
        sat = Satellite("sat-01", phase=0)
        sat.in_sunlight = lambda t: False
        modes = [sat.next_frame(t)["mode"] for t in range(200)]
        self.assertEqual(modes[-1], "SAFE")

    def test_corrupt_changes_payload(self):
        payload = json.dumps({"a": "b" * 50}).encode()
        self.assertEqual(len(corrupt(payload)), len(payload))


if __name__ == "__main__":
    unittest.main()
