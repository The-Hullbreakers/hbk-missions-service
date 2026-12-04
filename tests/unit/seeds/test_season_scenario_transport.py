"""In-memory DynamoDB transport contract for local-only scenario loads."""

import os
import sys
import unittest
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "scripts"))
from season_scenario_local import (ATTRIBUTES, INDEXES, KEYS, active_users, create_preview_table,
                                   delete_rows, insert_missing, scan_rows, table_exists)
from seed_aws import AWS as SeedAWS
from seed_values import av, item, key
from season_scenario_calendar import CalendarUpdate

BASE = {**key("SEASON", "preview-mid-season"), "State": av("ACTIVE"), "Official": {"BOOL": False}}
CALENDAR = {"StartsAt": av("2026-11-18T00:00:00Z"), "PreviewEndsAt": av("2026-12-09T00:00:00Z")}


class LocalAWSFake:
    def __init__(self, responses):
        self.table = "hbk-missions-preview-mid-season"
        self.responses = iter(responses)
        self.calls = []

    def call(self, operation, payload):
        self.calls.append((operation, payload))
        return next(self.responses)


class ScenarioTransportTest(unittest.TestCase):
    def test_existing_table_is_found_across_pages(self):
        # Arrange
        aws = LocalAWSFake([{"TableNames": ["unrelated"], "LastEvaluatedTableName": "unrelated"},
                            {"TableNames": ["hbk-missions-preview-mid-season"]}])
        # Act
        found = table_exists(aws)
        # Assert
        self.assertTrue(found)
        self.assertEqual(aws.calls[1][1]["ExclusiveStartTableName"], "unrelated")

    def test_scan_reads_every_page(self):
        # Arrange
        first = item({"PK": "SEASON", "SK": "first"})
        second = item({"PK": "SEASON", "SK": "second"})
        aws = LocalAWSFake([{"Items": [first], "LastEvaluatedKey": {"PK": first["PK"], "SK": first["SK"]}},
                            {"Items": [second]}])
        # Act
        rows = scan_rows(aws)
        # Assert
        self.assertEqual(rows, [first, second])
        self.assertEqual(aws.calls[1][1]["ExclusiveStartKey"], {"PK": first["PK"], "SK": first["SK"]})

    def test_active_users_returns_real_handler_names_not_internal_ids(self):
        # Arrange: active user metadata keyed by immutable internal ids
        rows = [
            {**key("USER#019e22cf-5e57-76ba-9447-c3d68079e717",
                   "METADATA#019e22cf-5e57-76ba-9447-c3d68079e717"),
             "Status": av("active"), "HandlerName": av("xChiro")},
            {**key("USER#01a00685-f97a-75f3-a8da-717758a7036b",
                   "METADATA#01a00685-f97a-75f3-a8da-717758a7036b"),
             "Status": av("active"), "HandlerName": av("Sabu97")},
            {**key("USER#missing", "METADATA#missing"), "Status": av("active")},
        ]
        aws = LocalAWSFake([{"Items": rows}])
        # Act
        users = active_users(aws)
        # Assert
        self.assertEqual(users, ["Sabu97", "xChiro"])
        self.assertEqual(aws.calls[0][1]["ExpressionAttributeNames"]["#handler"], "HandlerName")
        self.assertIn("#handler", aws.calls[0][1]["ProjectionExpression"])
        self.assertNotIn("019e22cf", "".join(users))

    def test_aws_transport_uses_credentials_captured_for_a_remote_users_table(self):
        # Arrange: ambient remote credentials captured before loopback dummy credentials are installed
        captured = {"AWS_ACCESS_KEY_ID": "remote-key", "AWS_SECRET_ACCESS_KEY": "remote-secret"}
        aws = SeedAWS("hbk-users-staging", "us-east-2", env=captured)
        completed = mock.Mock(returncode=0, stdout="{}", stderr="")
        # Act
        with mock.patch.dict(os.environ, {"AWS_ACCESS_KEY_ID": "test",
                                          "AWS_SECRET_ACCESS_KEY": "test"}), \
                mock.patch("seed_aws.subprocess.run", return_value=completed) as run:
            aws.call("list-tables", {"Limit": 1})
        # Assert
        environment = run.call_args.kwargs["env"]
        self.assertEqual(environment["AWS_ACCESS_KEY_ID"], "remote-key")
        self.assertEqual(environment["AWS_SECRET_ACCESS_KEY"], "remote-secret")

    def test_create_table_uses_readers_schema_and_waits_until_active(self):
        # Arrange
        table = {"TableStatus": "ACTIVE", "KeySchema": KEYS,
                 "AttributeDefinitions": ATTRIBUTES, "GlobalSecondaryIndexes": INDEXES}
        aws = LocalAWSFake([{}, {"Table": table}, {"Table": table}])
        # Act
        create_preview_table(aws)
        # Assert
        self.assertEqual([name for name, _ in aws.calls], ["create-table", "describe-table", "describe-table"])
        self.assertEqual(aws.calls[0][1]["GlobalSecondaryIndexes"], INDEXES)
        self.assertEqual(aws.calls[0][1]["BillingMode"], "PAY_PER_REQUEST")

    def test_insert_batches_conditional_puts_without_replacement(self):
        # Arrange
        aws = LocalAWSFake([{}, {}])
        rows = [item({"PK": "OFFER", "SK": f"preview-{index}"}) for index in range(101)]
        # Act
        insert_missing(aws, rows)
        # Assert
        self.assertEqual([len(call[1]["TransactItems"]) for call in aws.calls], [100, 1])
        self.assertTrue(all(action["Put"]["ConditionExpression"] ==
                            "attribute_not_exists(PK) AND attribute_not_exists(SK)"
                            for _, call in aws.calls for action in call["TransactItems"]))

    def test_update_mid_season_calendar_sets_fields_conditionally(self):
        # Arrange
        from season_scenario_local import update_mid_season_calendar
        aws = LocalAWSFake([{}])
        # Act
        update_mid_season_calendar(aws, CalendarUpdate(BASE, {**BASE, **CALENDAR}))
        # Assert
        operation, payload = aws.calls[0]
        self.assertEqual(operation, "update-item")
        self.assertEqual(payload["TableName"], "hbk-missions-preview-mid-season")
        self.assertEqual(payload["Key"], {"PK": {"S": "SEASON"}, "SK": {"S": "preview-mid-season"}})
        names = payload["ExpressionAttributeNames"]
        self.assertEqual(names["#state"], "State")
        fields = ("StartsAt", "PreviewEndsAt", "ScheduleActiveDays", "ScheduleOffDays",
                  "ScheduleSeriesPrefix", "ScheduleSeriesIteration",
                  "ScheduleActiveWeeks", "ScheduleOffWeeks")
        condition = payload["ConditionExpression"]
        self.assertIn("attribute_exists(PK)", condition)
        self.assertIn("#state = :active", condition)
        self.assertIn("Official = :unofficial", condition)
        for index, field in enumerate(fields):
            self.assertEqual(names[f"#field{index}"], field)
            self.assertIn(f"attribute_not_exists(#field{index})", condition)
        values = payload["ExpressionAttributeValues"]
        self.assertEqual(values[":active"], {"S": "ACTIVE"})
        self.assertEqual(values[":unofficial"], {"BOOL": False})
        for index, field in enumerate(CALENDAR):
            self.assertEqual(values[f":value{index}"], CALENDAR[field])
            self.assertIn(f"#field{index} = :value{index}", payload["UpdateExpression"])
        self.assertNotIn("REMOVE", payload["UpdateExpression"])

    def test_migration_compares_the_old_calendar_before_removal(self):
        from season_scenario_local import update_mid_season_calendar
        aws = LocalAWSFake([{}])
        legacy = {**BASE, "StartsAt": CALENDAR["StartsAt"], "ScheduleActiveDays": av(21),
                  "ScheduleOffDays": av(7), "ScheduleSeriesPrefix": av("preview-mid-season"),
                  "ScheduleSeriesIteration": av(0)}
        update_mid_season_calendar(aws, CalendarUpdate(legacy, {**BASE, **CALENDAR}))
        _, payload = aws.calls[0]
        self.assertEqual(payload["UpdateExpression"],
                         "SET #field0 = :value0, #field1 = :value1 REMOVE #field2, #field3, #field4, #field5")
        for index in (0, 2, 3, 4, 5):
            name = payload["ExpressionAttributeNames"][f"#field{index}"]
            self.assertEqual(payload["ExpressionAttributeValues"][f":prior{index}"], legacy[name])
            self.assertIn(f"#field{index} = :prior{index}", payload["ConditionExpression"])

    def test_insert_delete_converges_stale_preview_rows(self):
        # Arrange
        aws = LocalAWSFake([{}, {}])
        rows = [item({"PK": "CONTRACT", "SK": f"preview-contract-{i}"}) for i in range(101)]
        # Act
        delete_rows(aws, rows)
        # Assert
        self.assertEqual([len(call[1]["TransactItems"]) for call in aws.calls], [100, 1])
        self.assertTrue(all(set(action) == {"Delete"} and
                            action["Delete"]["TableName"] == aws.table and
                            set(action["Delete"]["Key"]) == {"PK", "SK"}
                            for _, call in aws.calls for action in call["TransactItems"]))

    def test_converge_rows_shares_batches_and_orders_divergent_deletes(self):
        # Arrange
        from season_scenario_local import converge_rows
        aws = LocalAWSFake([{}, {}])
        divergent = item({"PK": "CONTRACT", "SK": "preview-contract-9-x"})
        removed = item({"PK": "MERIT_CREDIT", "SK": "preview-contract-8-y~o~u~r"})
        pending = [item({"PK": "CONTRACT", "SK": "preview-contract-1-a"}),
                   item({"PK": "CONTRACT", "SK": "preview-contract-9-x"})]
        # Act
        converge_rows(aws, pending, [divergent, removed])
        # Assert: the same-key delete commits before the mixed batch
        self.assertEqual(len(aws.calls), 2)
        first = aws.calls[0][1]["TransactItems"]
        self.assertEqual(first, [{"Delete": {"TableName": aws.table,
                                              "Key": {"PK": divergent["PK"],
                                                      "SK": divergent["SK"]}}}])
        second = aws.calls[1][1]["TransactItems"]
        self.assertEqual(len(second), 3)
        self.assertEqual(second[0]["Delete"]["Key"], {"PK": removed["PK"], "SK": removed["SK"]})
        puts = [action["Put"] for action in second if "Put" in action]
        self.assertEqual(len(puts), 2)
        self.assertTrue(all(action["ConditionExpression"] ==
                            "attribute_not_exists(PK) AND attribute_not_exists(SK)"
                            for action in puts))

    def test_converge_rows_batches_mixed_actions_at_one_hundred(self):
        # Arrange
        from season_scenario_local import converge_rows
        aws = LocalAWSFake([{}, {}])
        pending = [item({"PK": "OFFER", "SK": f"preview-offer-{i}"}) for i in range(99)]
        stale = [item({"PK": "CONTRACT", "SK": f"preview-contract-old-{i}"})
                 for i in range(2)]
        # Act
        converge_rows(aws, pending, stale)
        # Assert
        self.assertEqual([len(call[1]["TransactItems"]) for call in aws.calls], [100, 1])
        self.assertTrue(all(set(action) in ({"Delete"}, {"Put"})
                            for _, call in aws.calls for action in call["TransactItems"]))

    def test_converge_rows_without_stale_only_inserts(self):
        # Arrange
        from season_scenario_local import converge_rows
        aws = LocalAWSFake([{}])
        pending = [item({"PK": "OFFER", "SK": "preview-offer-1"})]
        # Act
        converge_rows(aws, pending, [])
        # Assert
        self.assertEqual(len(aws.calls), 1)
        self.assertEqual(list(aws.calls[0][1]["TransactItems"][0]), ["Put"])

    def test_converge_rows_without_pending_only_deletes(self):
        # Arrange
        from season_scenario_local import converge_rows
        aws = LocalAWSFake([{}])
        stale = [item({"PK": "CONTRACT", "SK": "preview-contract-old-1"})]
        # Act
        converge_rows(aws, [], stale)
        # Assert
        self.assertEqual(len(aws.calls), 1)
        self.assertEqual(list(aws.calls[0][1]["TransactItems"][0]), ["Delete"])

    def test_update_mid_season_calendar_accepts_the_approved_remote_table(self):
        # Arrange
        from season_scenario_local import update_mid_season_calendar
        aws = LocalAWSFake([{}])
        aws.table = "hbk-missions-stg"
        # Act
        update_mid_season_calendar(aws, CalendarUpdate(BASE, {**BASE, **CALENDAR}),
                                   allowed_table="hbk-missions-stg")
        # Assert
        self.assertEqual(aws.calls[0][1]["TableName"], "hbk-missions-stg")

    def test_update_mid_season_calendar_rejects_other_tables(self):
        # Arrange
        from season_scenario_local import update_mid_season_calendar
        aws = LocalAWSFake([{}])
        aws.table = "hbk-missions-local"
        # Act / Assert
        with self.assertRaises(ValueError):
            update_mid_season_calendar(aws, CalendarUpdate(BASE, {**BASE, **CALENDAR}))
        self.assertFalse(aws.calls)
