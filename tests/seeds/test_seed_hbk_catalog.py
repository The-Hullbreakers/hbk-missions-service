"""TEST-0077-001: the canonical HBK collection is complete and environment-safe."""

import copy
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts"))


class HbkCatalogCollectionTest(unittest.TestCase):
    def test_staging_collection_has_204_unique_translated_missions(self):
        # Arrange
        import hbk_catalog

        # Act
        groups = hbk_catalog.mission_catalogs(ROOT, "staging")
        rows = [row for _, selected in groups for row in selected]
        codes = [row["DefinitionCode"]["S"] for row in rows]

        # Assert
        self.assertEqual(len(groups), 19)
        self.assertEqual(len(rows), 204)
        self.assertEqual(len(set(codes)), 204)
        self.assertIn("intro-first-contact", codes)
        self.assertTrue(all(len(selected) <= 33 for _, selected in groups))
        self.assertTrue(all("ContentEn" in row for row in rows))

    def test_production_collection_contains_only_first_blood(self):
        # Arrange
        import hbk_catalog

        # Act
        groups = hbk_catalog.mission_catalogs(ROOT, "production")
        rows = [row for _, selected in groups for row in selected]

        # Assert
        self.assertEqual(len(groups), 1)
        self.assertEqual(groups[0][0], "intro-missions.json")
        self.assertEqual([row["DefinitionCode"]["S"] for row in rows], ["intro-first-contact"])

    def test_duplicate_codes_across_catalogs_are_rejected(self):
        # Arrange
        import hbk_catalog

        # Act / Assert
        with self.assertRaisesRegex(ValueError, "Duplicate definition code"):
            hbk_catalog.reject_duplicates([
                ("a.json", [{"DefinitionCode": {"S": "same-code"}}]),
                ("b.json", [{"DefinitionCode": {"S": "same-code"}}]),
            ])

    def test_collection_apply_validates_every_catalog_before_the_first_write(self):
        # Arrange
        import hbk_catalog
        import seed_missions
        from seed_values import av, item

        first = hbk_catalog.mission_catalogs(ROOT, "production")[0][1][0]
        second = copy.deepcopy(first)
        second["SK"] = second["DefinitionCode"] = av("intro-copy-for-test")
        season = item({"PK": "SEASON", "SK": "season-1", "State": "ACTIVE"})

        class FakeAWS:
            table = "fake-table"

            def __init__(self):
                self.events = []

            def partition(self, partition):
                self.events.append(("read", partition))
                return [season] if partition == "SEASON" else []

            def offer(self, offer):
                self.events.append(("read", offer["SK"]["S"]))
                return None

            def call(self, operation, payload):
                self.events.append(("write", operation))
                return {}

        aws = FakeAWS()
        groups = [("one.json", [first]), ("two.json", [second])]

        # Act
        result = seed_missions.synchronize_collection(aws, groups, True, False)

        # Assert
        writes = [index for index, event in enumerate(aws.events) if event[0] == "write"]
        reads = [index for index, event in enumerate(aws.events) if event[0] == "read"]
        self.assertEqual(len(writes), 2)
        self.assertGreater(min(writes), max(reads))
        self.assertEqual(result["definitions"], 2)
        self.assertEqual([entry["catalog"] for entry in result["catalogs"]],
                         ["one.json", "two.json"])

    def test_collection_apply_writes_nothing_when_a_later_plan_is_invalid(self):
        # Arrange
        import hbk_catalog
        import seed_missions
        from seed_values import av, item

        first = hbk_catalog.mission_catalogs(ROOT, "production")[0][1][0]
        second = copy.deepcopy(first)
        second["SK"] = second["DefinitionCode"] = av("intro-copy-for-test")
        newer = copy.deepcopy(second)
        newer["Version"] = av("2")
        season = item({"PK": "SEASON", "SK": "season-1", "State": "ACTIVE"})

        class DowngradeAWS:
            table = "fake-table"

            def __init__(self):
                self.definition_reads = 0
                self.writes = []

            def partition(self, partition):
                if partition == "SEASON":
                    return [season]
                self.definition_reads += 1
                return [newer] if self.definition_reads == 2 else []

            def offer(self, offer):
                return None

            def call(self, operation, payload):
                self.writes.append(operation)
                return {}

        aws = DowngradeAWS()

        # Act / Assert
        with self.assertRaisesRegex(ValueError, "downgrade"):
            seed_missions.synchronize_collection(
                aws, [("one.json", [first]), ("two.json", [second])], True, False)
        self.assertEqual(aws.writes, [])

    def test_collection_apply_rejects_a_season_change_during_planning(self):
        # Arrange
        import hbk_catalog
        import seed_missions
        from seed_values import av, item

        first = hbk_catalog.mission_catalogs(ROOT, "production")[0][1][0]
        second = copy.deepcopy(first)
        second["SK"] = second["DefinitionCode"] = av("intro-copy-for-test")
        season = item({"PK": "SEASON", "SK": "season-1", "State": "ACTIVE"})

        class FlipAWS:
            table = "fake-table"

            def __init__(self):
                self.season_reads = 0
                self.writes = []

            def partition(self, partition):
                if partition != "SEASON":
                    return []
                self.season_reads += 1
                return [season] if self.season_reads == 1 else []

            def offer(self, offer):
                return None

            def call(self, operation, payload):
                self.writes.append(operation)
                return {}

        aws = FlipAWS()

        # Act / Assert
        with self.assertRaisesRegex(ValueError, "changed during collection validation"):
            seed_missions.synchronize_collection(
                aws, [("one.json", [first]), ("two.json", [second])], True, False)
        self.assertEqual(aws.writes, [])


if __name__ == "__main__":
    unittest.main()
