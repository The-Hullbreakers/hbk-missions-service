"""TEST-SEED-LANG-001: every published catalog text has one source-bound en."""

import copy
from pathlib import Path
import tempfile
import unittest

from translation_fixture import (
    ROOT, capture_error, one_hbk_mission, reviewed_record, seed, write_manifest,
)


class TranslatedCatalogTest(unittest.TestCase):
    def test_all_published_source_versions_have_complete_english_without_economic_changes(self):
        # Arrange
        groups = seed.mission_catalogs(ROOT, "staging")
        self.assertEqual(len(groups), 19)
        self.assertEqual(sum(len(rows) for _, rows in groups), 204)

        for filename, translated in groups:
            with self.subTest(catalog=filename):
                catalog = seed.load_catalog(ROOT / "seeds" / filename)
                spanish = seed.definitions(catalog, "staging")

                # Act / Assert: the loader output is the same Spanish plus complete English.
                self.assertEqual(len(translated), len(spanish))
                for original, bilingual in zip(spanish, translated):
                    self.assertEqual({k: v for k, v in bilingual.items() if k != "ContentEn"}, original)
                    english = bilingual["ContentEn"]["M"]
                    self.assertTrue(english["Title"]["S"].strip())
                    self.assertTrue(english["Description"]["S"].strip())
                    self.assertEqual(len(english["Rules"]["L"]), len(original["Rules"]["L"]))
                    self.assertTrue(all(rule["S"].strip() for rule in english["Rules"]["L"]))
                    objectives = [o["M"] for o in english["Objectives"]["L"]]
                    self.assertEqual({o["ObjectiveID"]["S"] for o in objectives},
                                     {o["M"]["ObjectiveID"]["S"] for o in original["Objectives"]["L"]})
                    self.assertTrue(all(o["Name"]["S"].strip() and o["Description"]["S"].strip()
                                        for o in objectives))

    def test_production_default_contains_only_first_blood(self):
        # Arrange / Act
        groups = seed.mission_catalogs(ROOT, "production")

        # Assert
        self.assertEqual(len(groups), 1)
        self.assertEqual(groups[0][0], "intro-missions.json")
        self.assertEqual(groups[0][1][0]["DefinitionCode"]["S"], "intro-first-contact")

    def test_invalid_source_identity_or_incomplete_english_never_renders(self):
        # Arrange
        catalog = one_hbk_mission()
        row = seed.definitions(catalog, "staging")[0]
        valid = reviewed_record(row)
        cases = {
            "missing record": [],
            "duplicate record": [valid, copy.deepcopy(valid)],
            "wrong version": [{**valid, "DefinitionVersion": "5"}],
            "stale Spanish": [{**valid, "SourceSpanish": {
                **valid["SourceSpanish"], "Title": "Otro titulo"}}],
            "missing English objective": [{**valid, "English": {
                **valid["English"], "Objectives": []}}],
            "wrong objective ID": [{**valid, "English": {
                **valid["English"], "Objectives": [{
                    **valid["English"]["Objectives"][0], "ObjectiveID": "different-id"}]}}],
            "incomplete English rule": [{**valid, "English": {
                **valid["English"], "Rules": [""] + valid["English"]["Rules"][1:]}}],
        }
        for name, records in cases.items():
            with self.subTest(reason=name), tempfile.TemporaryDirectory() as tmp:
                translations = Path(tmp)
                write_manifest(translations, records)

                # Act
                error = capture_error(lambda: seed.translated_definitions(catalog, "staging", translations))

                # Assert
                self.assertIsInstance(error, ValueError, name)


if __name__ == "__main__":
    unittest.main()
