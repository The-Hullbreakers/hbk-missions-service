"""TEST-0065-002: mid-season CLI plans and applies the calendar safely."""

import io
import json
import os
import sys
import unittest
from contextlib import redirect_stderr, redirect_stdout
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

    def __init__(self, table, *args, **kwargs):
        self.table = table
        self.args = args
        self.kwargs = kwargs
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
        self.create_table = mock.Mock()

    def _run(self, scans, apply=False, extra_argv=(), roster=None, exists=True,
             dest_endswith="mid-season"):
        out = io.StringIO()
        actives = mock.Mock(return_value=list(roster or ["xChiro", "Sabu97", "ZINVARO"]))
        self.build = mock.Mock(return_value=[dict(r) for r in self.desired])
        patches = mock.patch.multiple(
            cli, AWS=FakeAWS, catalog_definitions=mock.Mock(return_value=[self.definition]),
            active_users=actives,
            build_scenario=self.build,
            table_exists=mock.Mock(return_value=exists), validate_schema=mock.Mock(),
            create_preview_table=self.create_table,
            scan_rows=mock.Mock(side_effect=[list(s) for s in scans]))
        argv = ["--scenario", "mid-season"] + (["--apply"] if apply else []) + list(extra_argv)
        with mock.patch.dict(os.environ), patches, mock.patch.object(cli, "datetime", create=True,
                new=mock.Mock(now=lambda tz=None: FIXED)), redirect_stdout(out):
            cli.main(argv)
        destination = next(a for a in FakeAWS.instances if a.table.endswith(dest_endswith))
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
        self.assertEqual((report["pending"], report["stale"]), (0, 0))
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
        with mock.patch.object(cli, "converge_rows",
                               side_effect=RuntimeError("insert failed")):
            with self.assertRaisesRegex(RuntimeError, "insert failed"):
                self._run([[dict(BASE)]], apply=True)
        for aws in FakeAWS.instances:
            self.assertFalse(aws.calls)

    def test_divergent_desired_row_aborts_before_writes(self):
        # Arrange: same identity, foreign divergence on a non-preview row
        bad = dict(self.definition, State=av("DRAFT"))
        # Act / Assert
        with self.assertRaises(ValueError):
            self._run([[bad, dict(BASE)]])
        for aws in FakeAWS.instances:
            self.assertFalse(aws.calls)

    def test_foreign_rows_are_preserved_and_stale_preview_rows_deleted(self):
        # Arrange: real activity plus a stale preview contract
        real_contract = item({"PK": "CONTRACT", "SK": "seed-offer:u-1:1"})
        ack = item({"PK": "RANKED_ACK#u-1", "SK": "ranked-intro.v1"})
        stale = item({"PK": "CONTRACT", "SK": "preview-contract-9-x"})
        scans = [[self.definition, dict(SCHEDULED), real_contract, ack, stale],
                 [self.definition, dict(SCHEDULED), real_contract, ack]]
        # Act
        report, destination = self._run(scans, apply=True)
        # Assert
        deletes = [a["Delete"]["Key"] for name, payload in destination.calls
                   if name == "transact-write-items"
                   for a in payload["TransactItems"] if "Delete" in a]
        self.assertEqual(deletes, [{"PK": stale["PK"], "SK": stale["SK"]}])
        self.assertEqual(report["stale"], 1)

    def test_users_flag_restricts_the_roster_to_verified_active_usernames(self):
        # Act: only Sabu97 pinned out of three active members
        self._run([[self.definition, dict(SCHEDULED)]], extra_argv=["--users", "Sabu97"])
        # Assert
        self.assertEqual(self.build.call_args[0][2], ["Sabu97"])

    def test_users_flag_rejects_usernames_not_active_in_the_users_table(self):
        with self.assertRaises(ValueError):
            self._run([[self.definition, dict(SCHEDULED)]], extra_argv=["--users", "ghost-9"])
        for aws in FakeAWS.instances:
            self.assertFalse(aws.calls)

    def test_loopback_can_read_the_real_roster_from_ambient_aws(self):
        # Act: local destination, but real roster read remotely from staging users
        self._run([[self.definition, dict(SCHEDULED)]],
                  extra_argv=["--endpoint-url", "http://localhost:8000",
                              "--table", "hbk-missions-local",
                              "--users-table", "hbk-users-staging",
                              "--users-remote", "--users-region", "us-east-2"],
                  dest_endswith="local")
        # Assert
        users = next(aws for aws in FakeAWS.instances if aws.table == "hbk-users-staging")
        destination = next(aws for aws in FakeAWS.instances if aws.table == "hbk-missions-local")
        self.assertEqual(users.args, ("us-east-2", None))
        self.assertIsInstance(users.kwargs.get("env"), dict)
        self.assertEqual(destination.args, ("us-east-1", "http://localhost:8000"))

    def test_users_remote_env_strips_endpoint_overrides(self):
        # Arrange: ambient env tries to redirect the "remote" users read
        with mock.patch.dict(os.environ, {"AWS_ENDPOINT_URL_DYNAMODB":
                                          "http://localhost:4566"}):
            # Act
            self._run([[self.definition, dict(SCHEDULED)]],
                      extra_argv=["--endpoint-url", "http://localhost:8000",
                                  "--table", "hbk-missions-local",
                                  "--users-table", "hbk-users-staging",
                                  "--users-remote"],
                      dest_endswith="local")
        # Assert
        users = next(aws for aws in FakeAWS.instances if aws.table == "hbk-users-staging")
        self.assertNotIn("AWS_ENDPOINT_URL_DYNAMODB", users.kwargs["env"])

    def test_apply_rejects_a_second_active_season_before_any_write(self):
        # Arrange: the local bootstrap season is ACTIVE next to the preview season
        foreign = {**key("SEASON", "local-training"), "State": av("ACTIVE"),
                   "Official": {"BOOL": False}}
        scans = [[self.definition, dict(SCHEDULED), foreign]]
        # Act / Assert
        with self.assertRaisesRegex(ValueError, "second active season"):
            self._run(scans, apply=True)
        for aws in FakeAWS.instances:
            self.assertFalse(aws.calls)
        self.create_table.assert_not_called()

    def test_remote_roster_and_destination_share_endpoint_overrides(self):
        # Arrange: an ambient endpoint override must reach both AWS transports
        with mock.patch.dict(os.environ, {"AWS_ENDPOINT_URL_DYNAMODB":
                                          "http://localhost:4566"}):
            # Act: remote destination, local roster source (no --users-remote)
            self._run([[self.definition, dict(SCHEDULED)]],
                      extra_argv=["--table", "hbk-missions-stg", "--region", "us-east-2",
                                  "--users-table", "hbk-users-staging"],
                      dest_endswith="stg")
        # Assert: both inherit the live environment, override included
        users = next(aws for aws in FakeAWS.instances if aws.table == "hbk-users-staging")
        destination = next(aws for aws in FakeAWS.instances if aws.table == "hbk-missions-stg")
        self.assertIsNone(users.kwargs.get("env"))
        self.assertIsNone(destination.kwargs.get("env"))
        self.assertEqual(users.args, ("us-east-2", None))
        self.assertEqual(destination.args, ("us-east-2", None))

    def test_users_table_outside_hbk_users_is_rejected_before_aws(self):
        # Arrange
        err = io.StringIO()
        # Act / Assert
        with self.assertRaises(SystemExit), redirect_stderr(err):
            self._run([], extra_argv=["--users-table", "hbk-missions-stg"])
        self.assertIn("hbk-users", err.getvalue())
        self.assertFalse(FakeAWS.instances)

    def test_remote_apply_requires_confirm_remote_before_any_aws_call(self):
        # Arrange
        err = io.StringIO()
        # Act / Assert
        with self.assertRaises(SystemExit), redirect_stderr(err):
            self._run([], apply=True, extra_argv=["--table", "hbk-missions-stg",
                                                  "--region", "us-east-2"])
        self.assertIn("--confirm-remote", err.getvalue())
        self.assertFalse(FakeAWS.instances)

    def test_remote_apply_rejects_a_non_allowlisted_table_before_aws(self):
        # Arrange
        err = io.StringIO()
        # Act / Assert
        with self.assertRaises(SystemExit), redirect_stderr(err):
            self._run([], apply=True, extra_argv=["--table", "hbk-missions",
                                                  "--region", "us-east-2",
                                                  "--confirm-remote"])
        self.assertFalse(FakeAWS.instances)

    def test_remote_apply_rejects_a_missing_table_without_creating_it(self):
        # Act / Assert
        with self.assertRaisesRegex(ValueError, "does not exist"):
            self._run([], apply=True, exists=False,
                      extra_argv=["--table", "hbk-missions-stg", "--region", "us-east-2",
                                  "--confirm-remote"], dest_endswith="stg")
        self.create_table.assert_not_called()
        for aws in FakeAWS.instances:
            self.assertFalse(any(name == "create-table" for name, _ in aws.calls))

    def test_remote_apply_with_confirm_remote_converges_on_stg(self):
        # Arrange: only the definition exists; the season row is pending
        scans = [[self.definition], [self.definition, dict(SCHEDULED)]]
        # Act
        report, destination = self._run(
            scans, apply=True,
            extra_argv=["--table", "hbk-missions-stg", "--region", "us-east-2",
                        "--confirm-remote"], dest_endswith="stg")
        # Assert
        self.assertTrue(report["applied"])
        self.assertEqual(report["pending"], 1)
        self.assertEqual(destination.table, "hbk-missions-stg")
        puts = [action["Put"] for name, payload in destination.calls
                if name == "transact-write-items"
                for action in payload["TransactItems"] if "Put" in action]
        self.assertEqual(len(puts), 1)
        self.assertEqual(puts[0]["Item"]["SK"]["S"], "preview-mid-season")
        self.assertTrue(any(name == "update-item" for name, _ in destination.calls))
        self.create_table.assert_not_called()

    def test_apply_verify_divergence_is_a_runtime_error(self):
        # Arrange: the post-apply scan still shows an unscheduled season row
        scans = [[self.definition, dict(BASE)],
                 [self.definition, dict(BASE),
                  item({"PK": "CONTRACT", "SK": "preview-contract-9-x"})]]
        # Act / Assert
        with self.assertRaisesRegex(RuntimeError, "verification"):
            self._run(scans, apply=True)

    def test_loopback_apply_creates_a_missing_preview_table(self):
        # Arrange: the post-create verify scan sees the fully desired state
        scans = [[self.definition, dict(SCHEDULED)]]
        # Act
        report, _ = self._run(scans, apply=True, exists=False)
        # Assert
        self.assertTrue(report["applied"])
        self.create_table.assert_called_once()

    def test_loopback_apply_refuses_to_create_a_non_preview_table(self):
        # Act / Assert
        with self.assertRaisesRegex(ValueError, "does not exist"):
            self._run([], apply=True, exists=False,
                      extra_argv=["--endpoint-url", "http://localhost:8000",
                                  "--table", "hbk-missions-local"])
        self.create_table.assert_not_called()
        for aws in FakeAWS.instances:
            self.assertFalse(any(name == "create-table" for name, _ in aws.calls))


if __name__ == "__main__":
    unittest.main()
