"""TEST-0077-003: stale catalog cleanup is reviewable, scoped, and batched."""

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts"))

from seed_values import item


class PruneMissionCatalogTest(unittest.TestCase):
    def test_classifies_only_stale_definitions_and_offers(self):
        # Arrange
        import prune_mission_catalog as prune
        rows = [
            item({"PK": "DEFINITION", "SK": "racing-snake-pit-arrow-cadete",
                  "DefinitionCode": "racing-snake-pit-arrow-cadete"}),
            item({"PK": "DEFINITION", "SK": "new", "DefinitionCode": "new"}),
            item({"PK": "OFFER", "SK": "offer-old",
                  "DefinitionCode": "racing-snake-pit-arrow-cadete"}),
            item({"PK": "OFFER", "SK": "offer-new", "DefinitionCode": "new"}),
            item({"PK": "OFFER", "SK": "foreign", "DefinitionCode": "foreign-mission"}),
            item({"PK": "OFFER", "SK": "unknown"}),
        ]

        # Act
        stale, skipped = prune.stale_rows(rows, {"new"})

        # Assert
        self.assertEqual([row["SK"]["S"] for row in stale],
                         ["racing-snake-pit-arrow-cadete", "offer-old"])
        self.assertEqual([row["SK"]["S"] for row in skipped], ["foreign", "unknown"])


    def test_retired_cleanup_list_is_exact_and_disjoint_from_the_current_collection(self):
        # Arrange
        import hbk_catalog
        import prune_mission_catalog as prune
        from retired_mission_codes import RETIRED_MISSION_CODES

        # Act
        current = prune.catalog_codes("staging")

        # Assert
        self.assertEqual(len(RETIRED_MISSION_CODES), 48)
        self.assertTrue(RETIRED_MISSION_CODES.isdisjoint(current))
        self.assertIn("intro-first-contact", current)
        self.assertEqual(len(current), 204)

    def test_delete_actions_are_conditioned_and_fit_transaction_limit(self):
        # Arrange
        import prune_mission_catalog as prune
        rows = [item({"PK": "OFFER", "SK": f"old-{index}", "DefinitionCode": "old"})
                for index in range(101)]

        # Act
        batches = prune.delete_batches("table", rows)

        # Assert
        self.assertEqual([len(batch) for batch in batches], [100, 1])
        action = batches[0][0]["Delete"]
        self.assertEqual(action["TableName"], "table")
        self.assertIn("ConditionExpression", action)
        self.assertEqual(action["ExpressionAttributeNames"], {"#code": "DefinitionCode"})
        self.assertEqual(action["ExpressionAttributeValues"], {":code": {"S": "old"}})

    def test_remote_apply_requires_confirmation(self):
        # Arrange
        import prune_mission_catalog as prune

        # Act / Assert
        self.assertIsNotNone(prune.remote_guard_error(True, False, None))
        self.assertIsNone(prune.remote_guard_error(True, True, None))
        self.assertIsNone(prune.remote_guard_error(False, False, None))


if __name__ == "__main__":
    unittest.main()
