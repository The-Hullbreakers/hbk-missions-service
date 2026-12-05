"""TEST-0077-005: prune preserves current rows and deletes only stale catalog rows."""

import json
import os
import subprocess
import sys
import unittest
from urllib.parse import urlparse
import uuid

from test_seed_missions import ROOT, seed


@unittest.skipUnless(os.getenv("DYNAMODB_SEED_TEST_ENDPOINT"), "DynamoDB Local endpoint not configured")
class PruneIntegrationTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        endpoint = os.environ["DYNAMODB_SEED_TEST_ENDPOINT"]
        parsed = urlparse(endpoint)
        if parsed.hostname not in ("localhost", "127.0.0.1", "::1") or parsed.port != 18000:
            raise ValueError("Prune integration requires the dedicated loopback port 18000")
        os.environ.update(AWS_ACCESS_KEY_ID="dummy", AWS_SECRET_ACCESS_KEY="dummy",
                          AWS_EC2_METADATA_DISABLED="true")
        os.environ.pop("AWS_SESSION_TOKEN", None)
        cls.aws = seed.AWS("hbk-prune-test-" + uuid.uuid4().hex, "us-east-1", endpoint)
        cls.aws.call("create-table", {
            "TableName": cls.aws.table, "BillingMode": "PAY_PER_REQUEST",
            "AttributeDefinitions": [{"AttributeName": k, "AttributeType": "S"} for k in ("PK", "SK")],
            "KeySchema": [{"AttributeName": "PK", "KeyType": "HASH"},
                          {"AttributeName": "SK", "KeyType": "RANGE"}],
        })

    def put(self, row):
        self.aws.call("put-item", {"TableName": self.aws.table, "Item": row})

    def get(self, pk, sk):
        key = seed.key(pk, sk)
        return self.aws.call("get-item", {"TableName": self.aws.table, "ConsistentRead": True,
                                          "Key": key}).get("Item")

    def run_prune(self, *extra):
        command = [sys.executable, "-B", str(ROOT / "scripts/prune_mission_catalog.py"),
                   "--environment", "staging", "--table", self.aws.table,
                   "--region", "us-east-1", "--endpoint-url",
                   os.environ["DYNAMODB_SEED_TEST_ENDPOINT"], *extra]
        return subprocess.run(command, cwd=ROOT, capture_output=True, text=True)

    def test_dry_run_then_apply_deletes_only_stale_definitions_and_offers(self):
        # Arrange
        catalog = seed.load_catalog(ROOT / "seeds/hbk-bounty-missions.json")
        catalog["missions"] = catalog["missions"][:1]
        current = seed.translated_definitions(catalog, "staging", ROOT / "seeds/translations")[0]
        for row in (current, seed.versioned(current), seed.offer_item(current, "season-1")):
            self.put(row)
        legacy = "racing-snake-pit-arrow-cadete"
        for pk, sk, code in (("DEFINITION", legacy, legacy),
                             ("DEFINITION", legacy + "#1", legacy),
                             ("OFFER", "offer-old", legacy)):
            self.put(seed.item({"PK": pk, "SK": sk, "DefinitionCode": code}))
        self.put(seed.item({"PK": "OFFER", "SK": "offer-foreign", "DefinitionCode": "foreign-mission"}))
        self.put(seed.item({"PK": "SEASON", "SK": "season-1", "State": "ACTIVE"}))
        self.put(seed.item({"PK": "CONTRACT", "SK": "contract-1", "State": "IN_PROGRESS"}))

        # Act
        dry = self.run_prune()

        # Assert
        self.assertEqual(dry.returncode, 0, dry.stderr)
        report = json.loads(dry.stdout)
        self.assertEqual((report["applied"], report["stale"], report["deleted"]), (False, 3, 0))
        self.assertEqual(report["skipped_unknown"], 1)
        self.assertIsNotNone(self.get("DEFINITION", legacy))

        # Act
        applied = self.run_prune("--apply")

        # Assert
        self.assertEqual(applied.returncode, 0, applied.stderr)
        report = json.loads(applied.stdout)
        self.assertEqual((report["applied"], report["stale"], report["deleted"]), (True, 3, 3))
        self.assertIsNone(self.get("DEFINITION", legacy))
        self.assertIsNone(self.get("DEFINITION", legacy + "#1"))
        self.assertIsNone(self.get("OFFER", "offer-old"))
        self.assertIsNotNone(self.get("DEFINITION", current["SK"]["S"]))
        self.assertIsNotNone(self.get("OFFER", seed.offer_item(current, "season-1")["SK"]["S"]))
        self.assertIsNotNone(self.get("OFFER", "offer-foreign"))
        self.assertIsNotNone(self.get("SEASON", "season-1"))
        self.assertIsNotNone(self.get("CONTRACT", "contract-1"))


if __name__ == "__main__":
    unittest.main()
