"""TEST-0065-002: mid-season CLI plans and applies the calendar safely."""

import io
import json
import os
import sys
import unittest
from contextlib import redirect_stdout
from datetime import datetime, timezone
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "scripts"))

import seed_season_scenarios as cli
from seed_values import av, item, key

BASE = {**key("SEASON", "preview-mid-season"), "State": av("ACTIVE"), "Official": {"BOOL": False}}
FIXED = datetime(2026, 11, 28, 20, tzinfo=timezone.utc)
SCHEDULED = {**BASE, "StartsAt": av("2026-11-18T00:00:00Z"),
             "PreviewEndsAt": av("2026-12-09T00:00:00Z")}


class FakeAWS:
    instances = []

    def __init__(self, table, *args):
        self.table = table
        self.calls = []
        FakeAWS.instances.append(self)

    def call(self, operation, payload):
        self.calls.append((operation, payload))
        return {}


class MidSeasonCalendarCliTest(unittest.TestCase):
    def setUp(self):
        FakeAWS.instances = []
        self.definition = item({"PK": "DEFINITION", "SK": "race-a", "DefinitionCode": "race-a"})
        self.desired = [self.definition, dict(BASE)]
        self.insert_missing = mock.Mock()

    def _run(self, scans, apply=False):
        out = io.StringIO()
        patches = mock.patch.multiple(
            cli, AWS=FakeAWS, load_catalog=mock.Mock(return_value=[]),
            translated_definitions=mock.Mock(return_value=[self.definition]),
            active_users=mock.Mock(return_value=["u-1", "u-2", "u-3"]),
            build_scenario=mock.Mock(return_value=[dict(r) for r in self.desired]),
            table_exists=mock.Mock(return_value=True), validate_schema=mock.Mock(),
            scan_rows=mock.Mock(side_effect=[list(s) for s in scans]),
            insert_missing=self.insert_missing)
        argv = ["--scenario", "mid-season"] + (["--apply"] if apply else [])
        with mock.patch.dict(os.environ), patches, mock.patch.object(cli, "datetime", create=True,
                new=mock.Mock(now=lambda tz=None: FIXED)), redirect_stdout(out):
            cli.main(argv)
        destination = next(a for a in FakeAWS.instances if a.table.endswith("mid-season"))
        return json.loads(out.getvalue()), destination

    def test_dry_run_reports_calendar_pending_without_writes(self):
        # Arrange
        scans = [[self.definition, dict(BASE)]]
        # Act
        report, destination = self._run(scans)
        # Assert
        self.assertTrue(report["calendar_pending"])
        self.assertFalse(report["applied"])
        self.assertEqual(report["pending"], 0)
        self.assertFalse(destination.calls)
        self.insert_missing.assert_not_called()

    def test_apply_updates_calendar_then_verifies(self):
        # Arrange
        scans = [[self.definition, dict(BASE)], [self.definition, dict(SCHEDULED)]]
        # Act
        report, destination = self._run(scans, apply=True)
        # Assert
        updates = [payload for name, payload in destination.calls if name == "update-item"]
        self.assertEqual(len(updates), 1)
        self.assertEqual(updates[0]["Key"], key("SEASON", "preview-mid-season"))
        self.assertIn("attribute_not_exists(#field", updates[0]["ConditionExpression"])
        self.insert_missing.assert_called_once()
        self.assertTrue(report["applied"])
        self.assertFalse(report["calendar_pending"])

    def test_scheduled_preview_reports_no_pending_calendar(self):
        # Arrange
        scans = [[self.definition, dict(SCHEDULED)]]
        # Act
        report, destination = self._run(scans)
        # Assert
        self.assertFalse(report["calendar_pending"])
        self.assertEqual(report["pending"], 0)
        self.assertFalse(destination.calls)

    def test_failed_insert_does_not_anchor_calendar(self):
        self.insert_missing.side_effect = RuntimeError("insert failed")
        with self.assertRaisesRegex(RuntimeError, "insert failed"):
            self._run([[dict(BASE)]], apply=True)
        for aws in FakeAWS.instances:
            self.assertFalse(aws.calls)

    def test_unexpected_existing_row_aborts_before_writes(self):
        # Arrange
        extra = item({"PK": "OFFER", "SK": "extra"})
        # Act / Assert
        with self.assertRaises(ValueError):
            self._run([[self.definition, dict(BASE), extra]])
        for aws in FakeAWS.instances:
            self.assertFalse(aws.calls)


if __name__ == "__main__":
    unittest.main()
