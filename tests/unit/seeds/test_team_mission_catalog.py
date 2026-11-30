"""TEST-0064: bilingual TEAM PU/LIVE catalog offers render with declared merits."""

import json
import subprocess
import sys
import unittest

from translation_fixture import ROOT

CATALOG = ROOT / "seeds/team-missions.json"

# code: (category, completion_reward, [(objective_id, per_unit, cap)], team max)
EXPECTED = {
    "team-live-tsg-nyx": ("SECURITY", 0, [("contrato-completado", 1100, 1),
                                          ("participantes-adicionales", 100, 3)], 1400),
    "team-live-bounty-hrt": ("BOUNTY_HUNTING", 30, [("orden-completada", 270, 1)], 300),
    "team-live-bounty-vhrt-ert": ("BOUNTY_HUNTING", 50, [("orden-completada", 450, 1)], 500),
    "team-live-mining": ("MINING", 30, [("depositos-verificados", 90, 3)], 300),
    "team-live-salvage": ("SALVAGE", 30, [("pecios-verificados", 135, 2)], 300),
    "team-live-hauling": ("HAULING", 30, [("entregas-validadas", 135, 2)], 300),
}


def render(environment):
    command = [sys.executable, "-B", str(ROOT / "scripts/seed_missions.py"),
               "--catalog", str(CATALOG), "--environment", environment,
               "--season-id", "test-season", "--render"]
    return subprocess.run(command, cwd=ROOT, capture_output=True, text=True)


def offers(items):
    return {row["DefinitionCode"]["S"]: row for row in items if row["PK"]["S"] == "OFFER"}


class TeamMissionCatalogTest(unittest.TestCase):
    def test_staging_render_is_bilingual_six_team_offers(self):  # TEST-0064-001
        # Arrange
        environment = "staging"

        # Act
        result = render(environment)

        # Assert
        self.assertEqual(result.returncode, 0, result.stderr)
        items = json.loads(result.stdout)["items"]
        self.assertEqual(len(items), 18)
        by_code = {}
        for row in items:
            by_code.setdefault(row["DefinitionCode"]["S"], []).append(row)
        self.assertEqual(sorted(by_code), sorted(EXPECTED))
        for code, rows in by_code.items():
            with self.subTest(code=code):
                category, completion, objectives, maximum = EXPECTED[code]
                self.assertEqual([row["PK"]["S"] for row in rows],
                                 ["DEFINITION", "DEFINITION", "OFFER"])
                self.assertEqual(rows[0]["SK"]["S"], f"{code}#1")
                self.assertEqual(rows[1]["SK"]["S"], code)
                for row in rows:
                    self.assertEqual(row["Mode"]["S"], "TEAM")
                    self.assertEqual(row["Category"]["S"], category)
                    english = row["ContentEn"]["M"]
                    self.assertNotEqual(english["Title"]["S"], row["Title"]["S"])
                    self.assertTrue(english["Rules"]["L"])
                    self.assertTrue(english["Objectives"]["L"])
                self.assertEqual(rows[0]["ContentEn"], rows[1]["ContentEn"])
                self.assertEqual(rows[1]["ContentEn"], rows[2]["ContentEn"])
                offer = rows[2]
                self.assertEqual(offer["SeasonID"]["S"], "test-season")
                self.assertEqual(int(offer["CompletionReward"]["N"]), completion)
                self.assertEqual(len(offer["Objectives"]["L"]), len(objectives))
                total = completion
                for expected, actual in zip(objectives, offer["Objectives"]["L"]):
                    oid, per_unit, cap = expected
                    actual = actual["M"]
                    self.assertEqual(actual["ObjectiveID"]["S"], oid)
                    self.assertEqual(actual["Category"]["S"], category)
                    self.assertEqual(int(actual["MeritPerUnit"]["N"]), per_unit)
                    self.assertEqual(int(actual["Bonus"]["N"]), 0)
                    self.assertEqual(int(actual["UnitLimit"]["N"]), cap)
                    total += per_unit * cap
                self.assertEqual(total, maximum)

    def test_tsg_roster_bonus_terms_are_declared(self):  # TEST-0064-002
        # Arrange
        environment = "staging"

        # Act
        result = render(environment)

        # Assert: team score = base + extra verified members beyond four.
        self.assertEqual(result.returncode, 0, result.stderr)
        offer = offers(json.loads(result.stdout)["items"])["team-live-tsg-nyx"]
        base_obj, bonus_obj = [o["M"] for o in offer["Objectives"]["L"]]
        base = int(base_obj["MeritPerUnit"]["N"])
        increment = int(bonus_obj["MeritPerUnit"]["N"])
        cap = int(bonus_obj["UnitLimit"]["N"])
        scores = [base + min(players - 4, cap) * increment
                  for players in (4, 5, 6, 7, 8)]
        self.assertEqual(scores, [1100, 1200, 1300, 1400, 1400])
        spanish_rules = " ".join(r["S"] for r in offer["Rules"]["L"])
        english_rules = " ".join(
            r["S"] for r in offer["ContentEn"]["M"]["Rules"]["L"])
        self.assertRegex(spanish_rules, r"al menos cuatro|desde cuatro")
        self.assertRegex(english_rules, r"at least four|from four")
        self.assertIn("rechazar toda la entrega", spanish_rules)
        self.assertIn("reject the entire submission", english_rules)

    def test_production_rejects_the_team_catalog(self):  # TEST-0064-003
        # Arrange
        environment = "production"

        # Act
        result = render(environment)

        # Assert
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("not enabled", result.stderr)


if __name__ == "__main__":
    unittest.main()
