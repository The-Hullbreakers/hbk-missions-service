"""TEST-0077-002: the default seed CLI publishes the environment-eligible collection."""

import json
import subprocess
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def render_default(environment):
    command = [sys.executable, "-B", str(ROOT / "scripts/seed_missions.py"),
               "--environment", environment, "--season-id", "test-season", "--render"]
    return subprocess.run(command, cwd=ROOT, capture_output=True, text=True)


class DefaultSeedCliTest(unittest.TestCase):
    def test_staging_default_render_contains_the_hbk_collection_and_first_blood(self):
        # Arrange / Act
        result = render_default("staging")

        # Assert
        self.assertEqual(result.returncode, 0, result.stderr)
        payload = json.loads(result.stdout)
        items = payload["items"]
        codes = {row["DefinitionCode"]["S"] for row in items}
        self.assertEqual(len(items), 612)
        self.assertEqual(len(codes), 204)
        self.assertIn("intro-first-contact", codes)
        self.assertIn("hbk-bounty-first", codes)
        self.assertNotIn("pvp-live-fps-5", codes)
        self.assertNotIn("racing-snake-pit-arrow-cadete", codes)

    def test_production_default_render_contains_only_first_blood(self):
        # Arrange / Act
        result = render_default("production")

        # Assert
        self.assertEqual(result.returncode, 0, result.stderr)
        items = json.loads(result.stdout)["items"]
        self.assertEqual(len(items), 3)
        self.assertEqual({row["DefinitionCode"]["S"] for row in items}, {"intro-first-contact"})


if __name__ == "__main__":
    unittest.main()
