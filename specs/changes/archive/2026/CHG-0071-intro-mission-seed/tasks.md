# CHG-0071 - Intro mission seed tasks

| Task - outcome | Owner / wave | Test/verification | Next |
| --- | --- | --- | --- |
| T-0071-001 - Specify intro catalog contract | Lead | This dossier + approved plan | Done |
| T-0071-002 - RED: intro catalog contract test | Tester | `python3 -m unittest tests.seeds.test_seed_missions -v` fails: catalog file missing | Gate 3 |
| T-0071-003 - GREEN: catalog + translation + local tuple | Coder | Same test passes; `python3 -B scripts/seed_local_missions.py` validates without writing | Human review |
| T-0071-004 - Consolidate (L1, no canonical spec) | Lead | Archive evidence once | Done |

## RED evidence

- Command: `python3 -m unittest tests.seeds.test_seed_missions -v`
- Result: `test_intro_live_catalog` ERROR —
  `FileNotFoundError: seeds/intro-missions.json`. Intended RED: the
  catalog contract test exists before the catalog it specifies.

## GREEN/BLUE evidence

- `python3 -m unittest tests.seeds.test_seed_missions -v` → 9 tests OK
  (new `test_intro_live_catalog` asserts environments, SOLO/PVP_FPS,
  PUBLISHED v1, single UnitLimit-1 objective, 3-item render).
- `python3 -m unittest discover -s tests/seeds -p 'test_seed_*.py'` →
  all seed suites pass (endpoint guard, missions catalog, integration).
- `translated_definitions(load_catalog('seeds/intro-missions.json'),
  'staging', 'seeds/translations')` resolves 1 row with `ContentEn`.
- `scripts/seed_local_missions.py` catalog tuple extended with
  `intro-missions.json`.
- Not run: `seed_local_missions.py --apply` — local DynamoDB at
  `localhost:8000` has no `hbk-missions-local` table, so the
  validate-only pass fails on table lookup, not on catalog content.
  The catalog itself is validated by the unit tests above.

