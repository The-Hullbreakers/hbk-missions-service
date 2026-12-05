import copy
import importlib.util
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('seed_missions', ROOT / 'scripts/seed_missions.py')
seed = importlib.util.module_from_spec(spec)
spec.loader.exec_module(seed)


class CatalogTest(unittest.TestCase):
    def setUp(self):
        self.catalog = seed.load_catalog(ROOT / 'seeds/hbk-bounty-missions.json')

    def test_hbk_catalog_counts_and_shape(self):
        rows = seed.definitions(self.catalog, 'staging')
        self.assertEqual(len(rows), 5)
        self.assertEqual(len(seed.render(rows, 'season-1')), 15)
        for row in rows:
            self.assertEqual(row['Category'], {'S': 'BOUNTY_HUNTING'})
            self.assertEqual(row['Mode'], {'S': 'SOLO'})
            self.assertEqual(row['State'], {'S': 'PUBLISHED'})
            self.assertEqual(row['Version'], {'S': '1'})
            self.assertTrue(row['DefinitionCode']['S'].startswith('hbk-bounty-'))
            self.assertEqual(len(row['Objectives']['L']), 1)

    def test_duplicate_and_invalid_values_rejected(self):
        self.catalog['missions'].append(copy.deepcopy(self.catalog['missions'][0]))
        with self.assertRaises(ValueError):
            seed.definitions(self.catalog, 'staging')

    def test_changed_immutable_version_rejected(self):
        row = seed.definitions(self.catalog, 'staging')[0]
        old = copy.deepcopy(row)
        old['Title'] = {'S': 'Previously published'}
        with self.assertRaisesRegex(ValueError, 'version'):
            seed.definition_actions('table', row, old, old)

    def test_downgrade_rejected(self):
        row = seed.definitions(self.catalog, 'staging')[0]
        old = copy.deepcopy(row)
        old['Version'] = {'S': '2'}
        with self.assertRaisesRegex(ValueError, 'downgrade'):
            seed.definition_actions('table', row, old, None)

    def test_offer_carries_no_capacity_fields(self):
        row = seed.definitions(self.catalog, 'staging')[0]
        offer = seed.offer_item(row, 'season-1')
        self.assertNotIn('Capacity', offer)
        self.assertNotIn('remaining_capacity', offer)
        expression = seed.offer_action('table', offer)['Update']['UpdateExpression']
        self.assertNotIn('if_not_exists', expression)

    def test_offer_item_carries_frozen_objectives(self):
        row = seed.definitions(self.catalog, 'staging')[0]
        offer = seed.offer_item(row, 'season-1')
        self.assertEqual(offer['Objectives'], row['Objectives'])

    def test_intro_live_catalog(self):
        catalog = seed.load_catalog(ROOT / 'seeds/intro-missions.json')
        self.assertEqual(catalog['environments'], ['staging', 'production'])
        staging = seed.definitions(catalog, 'staging')
        self.assertEqual(staging, seed.definitions(catalog, 'production'))
        row = staging[0]
        self.assertEqual(row['DefinitionCode']['S'], 'intro-first-contact')
        self.assertEqual(row['Mode']['S'], 'SOLO')
        self.assertEqual(row['Category']['S'], 'PVP_FPS')
        self.assertEqual(row['Version']['S'], '1')
        self.assertEqual(len(seed.render(staging, 'season-1')), 3)


if __name__ == '__main__':
    unittest.main()
