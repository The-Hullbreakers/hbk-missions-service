"""TEST-SEED-LANG-002: operator render includes reviewed-shape en snapshots."""

import json
import os
import subprocess
import sys
import unittest

from translation_fixture import ROOT, seed


class BilingualSeedRenderTest(unittest.TestCase):
    def test_default_render_keeps_spanish_and_renders_english_on_all_rows(self):
        # Arrange
        command = [sys.executable, "-B", str(ROOT / "scripts/seed_missions.py"),
                   "--environment", "staging", "--season-id", "test-season", "--render"]
        no_credentials = {key: value for key, value in os.environ.items()
                          if not key.startswith("AWS_")}

        # Act
        result = subprocess.run(command, cwd=ROOT, env=no_credentials, capture_output=True, text=True)

        # Assert
        self.assertEqual(result.returncode, 0, result.stderr)
        items = json.loads(result.stdout)["items"]
        self.assertEqual(len(items), 612)
        for offset in range(0, len(items), 3):
            versions = items[offset:offset + 3]
            self.assertEqual(versions[0]["ContentEn"], versions[1]["ContentEn"])
            self.assertEqual(versions[1]["ContentEn"], versions[2]["ContentEn"])
            self.assertTrue(versions[0]["ContentEn"]["M"]["Title"]["S"].strip())
            self.assertTrue(versions[0]["Title"]["S"].strip())

    def test_explicit_hbk_catalog_render_is_bilingual(self):
        # Arrange
        catalog = seed.load_catalog(ROOT / "seeds/hbk-bounty-missions.json")
        spanish = seed.render(seed.definitions(catalog, "staging"), "test-season")
        command = [sys.executable, "-B", str(ROOT / "scripts/seed_missions.py"),
                   "--catalog", str(ROOT / "seeds/hbk-bounty-missions.json"),
                   "--environment", "staging", "--season-id", "test-season", "--render"]

        # Act
        result = subprocess.run(command, cwd=ROOT, capture_output=True, text=True)

        # Assert
        self.assertEqual(result.returncode, 0, result.stderr)
        items = json.loads(result.stdout)["items"]
        self.assertEqual(len(items), 15)
        for original, bilingual in zip(spanish, items):
            self.assertEqual({key: value for key, value in bilingual.items()
                              if key != "ContentEn"}, original)
            self.assertTrue(bilingual["ContentEn"]["M"]["Description"]["S"].strip())


if __name__ == "__main__":
    unittest.main()
