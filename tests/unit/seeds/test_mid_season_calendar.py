"""TEST-0065-001: plan the fixed mid-season preview calendar."""

import sys
import unittest
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "scripts"))

from seed_values import av, item, key

BASE = {**key("SEASON", "preview-mid-season"), "State": av("ACTIVE"), "Official": {"BOOL": False}}
NOW = datetime(2026, 11, 28, 20, tzinfo=timezone.utc)
START = "2026-11-18T00:00:00Z"


def definition():
    return item({"PK": "DEFINITION", "SK": "race-a", "DefinitionCode": "race-a",
                 "Version": "1", "State": "PUBLISHED", "Mode": "SOLO", "Title": "race-a",
                 "Category": "RACING", "CompletionReward": 10,
                 "Objectives": [{"ObjectiveID": "finish", "Category": "RACING",
                                 "MeritPerUnit": 40, "UnitLimit": 1, "Bonus": 7}]})


class MidSeasonCalendarTest(unittest.TestCase):
    def setUp(self):
        self.desired = [definition(), dict(BASE)]

    def _season(self, rows):
        return next(row for row in rows if row["SK"]["S"] == "preview-mid-season")

    def test_new_preview_is_anchored_near_midpoint(self):
        # Arrange
        existing = []
        # Act
        from season_scenario_calendar import plan_mid_season_load
        planned, pending, stale, upgrade = plan_mid_season_load(existing, self.desired, NOW)
        # Assert
        season = self._season(planned)
        self.assertEqual(season["StartsAt"], av(START))
        self.assertEqual(season, {**BASE, "StartsAt": av(START),
                                 "PreviewEndsAt": av("2026-12-09T00:00:00Z")})
        self.assertEqual(pending, self.desired)
        self.assertEqual(stale, [])
        self.assertEqual(upgrade.before, BASE)
        self.assertEqual(upgrade.after, season)
        self.assertEqual(self.desired[1], BASE)

    def test_legacy_unscheduled_row_gains_calendar_upgrade(self):
        # Arrange
        existing = [definition(), dict(BASE)]
        # Act
        from season_scenario_calendar import plan_mid_season_load
        planned, pending, stale, upgrade = plan_mid_season_load(existing, self.desired, NOW)
        # Assert
        self.assertEqual(pending, [])
        self.assertEqual(upgrade.before, BASE)
        self.assertEqual(upgrade.after, self._season(planned))
        self.assertEqual(self._season(planned)["StartsAt"], av(START))
        self.assertEqual(self.desired[1], BASE)

    def test_legacy_schedule_converts_and_keeps_its_start_past_the_break(self):
        # Arrange
        saved = {**BASE, "StartsAt": av("2026-11-03T00:00:00Z"), "ScheduleActiveDays": av(21),
                 "ScheduleOffDays": av(7), "ScheduleSeriesPrefix": av("preview-mid-season"),
                 "ScheduleSeriesIteration": av(0)}
        existing = [definition(), saved]
        later = datetime(2026, 12, 5, tzinfo=timezone.utc)
        # Act
        from season_scenario_calendar import plan_mid_season_load
        planned, pending, stale, upgrade = plan_mid_season_load(existing, self.desired, later)
        # Assert
        self.assertEqual(pending, [])
        self.assertEqual(upgrade.before, saved)
        self.assertEqual(upgrade.after, {**BASE, "StartsAt": av("2026-11-03T00:00:00Z"),
                                        "PreviewEndsAt": av("2026-11-24T00:00:00Z")})
        self.assertEqual(plan_mid_season_load(planned, self.desired, later), (planned, [], [], None))

    def test_missing_season_row_is_a_clean_rejection(self):
        # Arrange: a desired set without the mid-season season row
        desired = [definition()]
        # Act / Assert
        from season_scenario_calendar import plan_mid_season_load
        with self.assertRaises(ValueError):
            plan_mid_season_load([], desired, NOW)

    def test_divergent_or_unexpected_existing_data_fails_closed(self):
        # Arrange
        scheduled = {**BASE, "StartsAt": av(START), "ScheduleActiveDays": av(21),
                     "ScheduleOffDays": av(7), "ScheduleSeriesPrefix": av("preview-mid-season"),
                     "ScheduleSeriesIteration": av(0)}
        cases = {
            "partial calendar": [{**BASE, "StartsAt": av(START)}],
            "conflicting status": [{**BASE, "State": av("FINALIZED")}],
            "changed active days": [{**scheduled, "ScheduleActiveDays": av(14)}],
            "divergent desired row": [dict(BASE), item({"PK": "DEFINITION", "SK": "race-a",
                                                        "State": "DRAFT"})],
        }
        from season_scenario_calendar import plan_mid_season_load
        for name, seasons in cases.items():
            with self.subTest(case=name):
                # Arrange
                existing = [definition(), *seasons]
                # Act / Assert
                with self.assertRaises(ValueError):
                    plan_mid_season_load(existing, self.desired, NOW)


if __name__ == "__main__":
    unittest.main()
