"""REQ-0055-001/002: safe local seasonal previews."""

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "scripts"))

from seed_values import item
from season_scenario_model import build_scenario, plan_load, validate_target


class PreviewSafetyTest(unittest.TestCase):
    def test_rejects_remote_or_unapproved_destinations(self):
        for endpoint, scenario in [("https://localhost:8000", "mid-season"),
                                   ("http://localhost.evil.test:8000", "mid-season"),
                                   ("http://localhost:8000/path", "mid-season"),
                                   ("http://user:pass@localhost:8000", "mid-season"),
                                   ("http://@localhost:8000", "mid-season"),
                                   ("http://localhost:8000", "production")]:
            with self.subTest(endpoint=endpoint, scenario=scenario):
                # Arrange
                url, profile = endpoint, scenario
                # Act
                destination = validate_target(url, profile)
                # Assert
                self.assertIsNone(destination)

    def test_explicit_table_targets_ambient_aws_without_endpoint(self):
        # Arrange / Act
        destination = validate_target(None, "mid-season", table="hbk-missions-stg")
        # Assert
        self.assertEqual(destination, "hbk-missions-stg")

    def test_explicit_table_still_requires_a_table_or_loopback(self):
        self.assertIsNone(validate_target(None, "mid-season"))
        self.assertEqual(validate_target("http://localhost:8000", "mid-season",
                                         table="hbk-missions-local"), "hbk-missions-local")

    def test_accepts_loopback_preview_destination(self):
        # Arrange
        endpoint, scenario = "http://127.0.0.1:8000", "mid-season"
        # Act
        destination = validate_target(endpoint, scenario)
        # Assert
        self.assertEqual(destination, "hbk-missions-preview-mid-season")

    def test_repeat_load_only_inserts_missing_rows(self):
        # Arrange
        season = item({"PK": "SEASON", "SK": "preview", "State": "ACTIVE"})
        contract = item({"PK": "CONTRACT", "SK": "preview-1", "State": "COMPLETED"})
        # Act
        pending, stale = plan_load([season], [season, contract])
        # Assert
        self.assertEqual(pending, [contract])
        self.assertEqual(stale, [])

    def test_repeat_load_does_not_duplicate_rows(self):
        # Arrange
        season = item({"PK": "SEASON", "SK": "preview", "State": "ACTIVE"})
        # Act
        plan = plan_load([season], [season])
        # Assert
        self.assertEqual(plan, ([], []))

    def test_changed_row_is_not_overwritten(self):
        # Arrange
        old = item({"PK": "SEASON", "SK": "preview", "State": "FINALIZED"})
        desired = item({"PK": "SEASON", "SK": "preview", "State": "ACTIVE"})
        # Act / Assert
        self.assertIsNone(plan_load([old], [desired]))

    def test_foreign_rows_are_tolerated_and_left_alone(self):
        # Arrange: real contract, read-model and acknowledgement rows
        foreign = [item({"PK": "SEASON", "SK": "other", "State": "ACTIVE"}),
                   item({"PK": "CONTRACT", "SK": "seed-offer:user:1", "State": "IN_PROGRESS"}),
                   item({"PK": "RANKED_ACK#u-1", "SK": "ranked-intro.v1"})]
        desired = item({"PK": "SEASON", "SK": "preview", "State": "ACTIVE"})
        # Act
        pending, stale = plan_load(foreign, [desired])
        # Assert
        self.assertEqual(pending, [desired])
        self.assertEqual(stale, [])

    def test_stale_preview_owned_rows_are_deleted(self):
        # Arrange: preview rows whose identity is no longer desired
        stale_contract = item({"PK": "CONTRACT", "SK": "preview-contract-9-x"})
        stale_credit = item({"PK": "MERIT_CREDIT", "SK": "preview-contract-9-x~o~u~r"})
        desired = item({"PK": "SEASON", "SK": "preview", "State": "ACTIVE"})
        # Act
        pending, stale = plan_load([stale_contract, stale_credit], [desired])
        # Assert
        self.assertEqual(pending, [desired])
        self.assertEqual(stale, [stale_contract, stale_credit])

    def test_divergent_preview_owned_row_is_replaced(self):
        # Arrange
        old = item({"PK": "CONTRACT", "SK": "preview-1", "State": "IN_PROGRESS"})
        desired = item({"PK": "CONTRACT", "SK": "preview-1", "State": "COMPLETED"})
        # Act
        pending, stale = plan_load([old], [desired])
        # Assert
        self.assertEqual(stale, [old])
        self.assertEqual(pending, [desired])


class PreviewPhasesTest(unittest.TestCase):
    def setUp(self):
        self.definitions = [item({
            "PK": "DEFINITION", "SK": code, "DefinitionCode": code,
            "Version": "1", "State": "PUBLISHED", "Mode": "SOLO",
            "Title": code, "Category": category, "CompletionReward": 10,
            "Objectives": [{"ObjectiveID": "finish", "Category": category,
                            "MeritPerUnit": 40, "UnitLimit": 1, "Bonus": 7}],
        }) for code, category in (("race-a", "RACING"), ("duel-a", "PVP_DUEL"))]
        self.users = ["player-1", "player-2", "player-3"]

    def test_off_season_has_no_active_work(self):
        # Arrange
        definitions = self.definitions
        # Act
        rows = build_scenario("off-season", definitions, [])
        # Assert
        self.assertFalse(self._partition(rows, "SEASON"))
        self.assertFalse(self._partition(rows, "OFFER"))
        self.assertFalse(self._partition(rows, "MERIT_CREDIT"))

    def test_fresh_start_has_offers_without_merits(self):
        # Arrange
        definitions = self.definitions
        # Act
        rows = build_scenario("fresh-start", definitions, [])
        # Assert
        self.assertEqual(len(self._partition(rows, "SEASON")), 1)
        self.assertEqual(len(self._partition(rows, "OFFER")), 2)
        self.assertFalse(self._partition(rows, "MERIT_CREDIT"))

    def test_mid_season_has_connected_contracts_and_rankings(self):
        # Arrange
        definitions, users = self.definitions, self.users
        # Act
        rows = build_scenario("mid-season", definitions, users)
        # Assert
        contracts = self._partition(rows, "CONTRACT")
        credits = self._partition(rows, "MERIT_CREDIT")
        self.assertTrue({"IN_PROGRESS", "COMPLETED"} <=
                        {row["State"]["S"] for row in contracts})
        self.assertGreaterEqual(len(credits), 3)
        self.assertGreaterEqual(len({c["RecipientID"]["S"] for c in credits}), 3)
        self.assertTrue({"RACING", "PVP_DUEL"} <= {c["Category"]["S"] for c in credits})
        self.assertTrue(all(c["ContractID"]["S"] in {r["SK"]["S"] for r in contracts}
                            for c in credits))
        self.assertTrue(all("GSI1PK" in c and "GSI2PK" in c for c in credits))
        by_id = {r["SK"]["S"]: r for r in contracts}
        for credit in credits:
            contract = by_id[credit["ContractID"]["S"]]
            if credit["ObjectiveID"]["S"] == "COMPLETION":
                self.assertEqual(int(credit["Amount"]["N"]), int(contract["CompletionReward"]["N"]))
            else:
                self.assertEqual(int(credit["Amount"]["N"]), 47)
        self.assertTrue(any(c["ObjectiveID"]["S"] == "COMPLETION" for c in credits))
        keys = [(r["PK"]["S"], r["SK"]["S"]) for r in rows]
        self.assertEqual(len(keys), len(set(keys)))

    def test_mid_season_builds_with_a_single_real_user(self):
        # Arrange
        definitions, users = self.definitions, self.users[:1]
        # Act
        rows = build_scenario("mid-season", definitions, users)
        # Assert
        self.assertEqual(len([r for r in rows if r["PK"]["S"] == "CONTRACT"]), 1)
        self.assertTrue(all("player-1" == r["Roster"]["L"][0]["S"]
                            for r in rows if r["PK"]["S"] == "CONTRACT"))

    def test_mid_season_requires_at_least_one_user(self):
        # Arrange
        definitions = self.definitions
        # Act
        rows = build_scenario("mid-season", definitions, [])
        # Assert
        self.assertIsNone(rows)

    @staticmethod
    def _partition(rows, name):
        return [row for row in rows if row["PK"]["S"] == name]
