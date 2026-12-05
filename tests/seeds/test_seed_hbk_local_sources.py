"""TEST-0077-004: local and preview loaders consume the shared HBK collection."""

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts"))


class LocalSourceConvergenceTest(unittest.TestCase):
    def test_local_bootstrap_uses_the_default_hbk_collection(self):
        # Arrange
        import hbk_catalog
        import seed_local_missions

        # Act
        groups = seed_local_missions.local_catalog_groups(ROOT)

        # Assert
        self.assertEqual(groups, hbk_catalog.mission_catalogs(ROOT, "staging"))
        self.assertEqual(sum(len(rows) for _, rows in groups), 204)

    def test_season_scenarios_use_the_same_definitions(self):
        # Arrange
        import hbk_catalog
        import seed_season_scenarios
        expected = [row for _, rows in hbk_catalog.mission_catalogs(ROOT, "staging")
                    for row in rows]

        # Act
        definitions = seed_season_scenarios.catalog_definitions(ROOT)

        # Assert
        self.assertEqual(definitions, expected)
        self.assertEqual(len(definitions), 204)

    def test_preview_scenario_shape_scales_to_the_full_collection(self):
        # Arrange
        import seed_season_scenarios
        from season_scenario_model import build_scenario

        definitions = seed_season_scenarios.catalog_definitions(ROOT)

        # Act
        off_season = build_scenario("off-season", definitions, [])
        fresh_start = build_scenario("fresh-start", definitions, [])

        # Assert
        self.assertEqual(len(off_season), 408)
        self.assertEqual(sum(row["PK"]["S"] == "OFFER" for row in fresh_start), 204)
        self.assertEqual(sum(row["PK"]["S"] == "SEASON" for row in fresh_start), 1)


if __name__ == "__main__":
    unittest.main()
