# Tasks — CHG-0077

| Task | Requirement | Test evidence first | Production/files unlocked | Status |
| --- | --- | --- | --- | --- |
| T1 catalog collection | REQ-0077-001/003 | TEST-0077-001 unit: `tests/seeds/test_seed_hbk_catalog.py`; RED: module/loader absent | `scripts/hbk_catalog.py`, seed JSON files | completed |
| T2 default seed CLI | REQ-0077-001/002/003 | TEST-0077-002 unit/CLI in `tests/seeds/test_seed_missions.py`; RED: default still legacy/missing | `scripts/seed_missions.py` | completed |
| T3 prune dry-run/apply | REQ-0077-004/005 | TEST-0077-003 unit: `tests/seeds/test_seed_prune_mission_catalog.py`; RED: script absent | `scripts/prune_mission_catalog.py` | completed |
| T4 local/preview convergence | REQ-0077-001 | Existing seed-local/scenario tests updated; RED: legacy filenames absent | `scripts/seed_local_missions.py`, `scripts/seed_season_scenarios.py` | completed |
| T5 retire obsolete content | REQ-0077-001 | Focused tests fail while retired files are referenced | remove legacy seed/translation/test files | completed |
| T6 documentation and gates | all | documentation check plus seed suites/workflow contract/py_compile/git diff | `seeds/README.md`, docs as needed | completed |

## Test sequence

1. RED T1: `python3 -m unittest tests.seeds.test_seed_hbk_catalog -v` must fail because
   `scripts/hbk_catalog.py` and canonical HBK seed files are absent.
2. Gate 3-BOUNDARY: confirm failures identify missing behavior/data rather than test defects.
3. GREEN T1 by copying the approved catalog files and implementing the loader.
4. RED T2/T3 through focused CLI/unit tests before changing operator scripts.
5. GREEN/BLUE one script at a time; keep every changed script below 150 physical lines.
6. Update local/preview loaders and retire legacy files only after replacement tests exist.
7. Run `python3 -m unittest discover -s tests/seeds -p 'test_seed_*.py' -v`,
   `python3 -m unittest discover -s tests/unit/seeds -v`, `bash tools/test-workflow-contract.sh`,
   `python3 -m py_compile scripts/*.py`, JSON validation, and `git diff --check`.
8. DynamoDB Local integration is conditional on the dedicated loopback endpoint being available.

## Layer scope

Domain/application/boundary service code: not affected. The executable boundary is the
operator seed CLI and DynamoDB Local integration tooling. Security gate: scoped review of
destructive prune confirmation, target validation, and absence of CI/IAM mutation.

## RED/GATE evidence

- RED TEST-0077-001/002/003, 2026-12-05:
  `python3 -m unittest tests.seeds.test_seed_hbk_catalog tests.seeds.test_seed_hbk_cli tests.seeds.test_seed_prune_mission_catalog -v`
  failed with 6 errors and 2 failures. `hbk_catalog` and `prune_mission_catalog`
  were absent; default staging render produced 72 legacy racing rows instead of
  612 collection rows, and default production render produced 24 legacy rows
  instead of 3 First Blood rows. These are the approved missing behaviors.
- Gate 3-BOUNDARY: passed, 2026-12-05. Scope is operator CLI/catalog boundary.
  Lowest correct evidence is Python unit plus CLI render tests; no service domain,
  application, or public HTTP layer is affected. No production/catalog file was
  changed before RED. Unlocked files are exactly `scripts/hbk_catalog.py`,
  `scripts/seed_missions.py`, `scripts/prune_mission_catalog.py`, canonical seed
  JSON files, and later explicitly tested local/preview loader edits.


## GREEN/BLUE evidence

- GREEN T1/T2/T3, 2026-12-05: focused collection, CLI, prune, local-source,
  translation, and seed mission tests passed after implementation. Collection
  loader evidence: 18 HBK files, 203 unique HBK missions, 203 translation
  records, First Blood appended once, maximum 33 missions in one file.
- Render validation, 2026-12-05:
  `python3 -B scripts/seed_missions.py --environment staging --render --season-id CHECK`
  produced 612 items; `--environment production` produced 3 items.
- Additional RED/GREEN, 2026-12-05:
  `test_collection_apply_rejects_a_season_change_during_planning` first failed
  because collection apply did not reject inconsistent season plans; after the
  fail-closed guard it passed with the other six collection tests.
- `make seed-tests`, 2026-12-05: PASS, 36 tests, with both DynamoDB integration
  tests skipped because `DYNAMODB_SEED_TEST_ENDPOINT` is intentionally empty in
  that target; `bash tools/test-workflow-contract.sh` PASS.
- `python3 -m unittest discover -s tests/unit/seeds -v`, 2026-12-05: PASS,
  67 tests.
- `AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy DYNAMODB_SEED_TEST_ENDPOINT=http://localhost:18000 make seed-integration-tests`, 2026-12-05: PASS,
  2 tests in 32.210 seconds against isolated `hbk-seed-test-*` and
  `hbk-prune-test-*` tables on the dedicated loopback endpoint. Evidence covered
  immutable versions, season transitions, transaction cancellation, contract
  preservation, prune dry-run no-op, conditioned stale deletion, and preservation
  of current definitions/offers plus CONTRACT/SEASON rows.
- `go test ./tests/unit/missions/infrastructure/dynamodb -run 'TestLocalBackfill|TestReviewed'`, 2026-12-05: PASS. This confirms the historical
  backfill guard still compiles/passes; the backfill remains outside the new
  catalog path because its legacy source files were retired.
- `python3 -m py_compile scripts/*.py`: PASS. `git diff --check`: PASS.

## Final verification evidence

- Full default collection apply, 2026-12-05: against an isolated
  `hbk-collection-test-*` table on `http://localhost:18000`,
  `python3 -B scripts/seed_missions.py --environment staging --table <table> --region us-east-1 --endpoint-url http://localhost:18000 --apply`
  passed in 99.17 seconds with `definitions=204`, `offers=204`,
  `status=synchronized`, and 19 catalog results. Post-verification found 408
  DEFINITION rows, 204 OFFER rows, English content on every row, two First Blood
  definition rows plus one offer, and 406 HBK definition rows plus 203 offers.
- Optimized local bootstrap smoke, 2026-12-05:
  `python3 -B scripts/seed_local_missions.py --endpoint-url http://localhost:18000 --table <isolated-table> --apply`
  passed in 94.92 seconds with 19 catalogs, 408 definitions and 204 offers.
- Bilingual preservation integration, 2026-12-05:
  `PYTHONPATH=tests/integration/infrastructure/dynamodb python3 -m unittest test_seed_translation_local_cli.BilingualLocalBootstrapTest.test_local_bootstrap_preserves_spanish_only_legacy_rows_on_redeploy -v`
  with `DYNAMODB_SEED_TEST_ENDPOINT=http://localhost:18000` passed in 91.284
  seconds; pre-existing Spanish-only rows remained unchanged.
- Final integration target, 2026-12-05:
  `AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy DYNAMODB_SEED_TEST_ENDPOINT=http://localhost:18000 make seed-integration-tests`
  passed 2 tests in 28.290 seconds.
- Security gate, 2026-12-05: independent `portfolio-security` review PASS. The
  first review found no blocking issues and recommended bounding prune deletion;
  the exact 48-code retired allowlist and partial-batch disclosure were then
  implemented with RED evidence (`foreign-mission` was initially classified as
  deletion-eligible) and GREEN unit/integration evidence. Re-review PASS: M1 and
  L1 resolved, no new blocking security issues.
- Final suites after hardening, 2026-12-05: `make seed-tests` PASS (38 tests,
  2 integration tests skipped without endpoint in that target plus workflow
  contract PASS); `python3 -m unittest discover -s tests/unit/seeds -v` PASS
  (67 tests); `python3 -m py_compile scripts/*.py` PASS; `git diff --check` PASS.

- Post-rebase verification on `6203e84`, 2026-12-05: `make seed-tests` PASS
  (38 tests, 2 endpoint-dependent integration tests skipped in that target,
  workflow contract PASS); `python3 -m unittest discover -s tests/unit/seeds -v`
  PASS (67 tests); `AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy DYNAMODB_SEED_TEST_ENDPOINT=http://localhost:18000 make seed-integration-tests`
  PASS (2 tests in 31.451 seconds); `python3 -m py_compile scripts/*.py` PASS;
  `git diff --check origin/staging...HEAD` PASS.
- CI reconciliation for PR #15, 2026-12-05: the first SDD-policy run failed in
  `TestSeasonPreviewJourney/leaderboard` because the test hard-coded `PVP_AIR`;
  the expanded catalog sorts that category fifth, while the four-user preview
  roster exercises only the first four categories. RED evidence is GitHub Actions
  run `47545445890`. The integration journey now derives the leaderboard category
  from the seeded preview contract, preserving the public-route assertion without
  depending on catalog ordering. Focused `TestSeasonPreviewJourney` PASS in
  22.988 seconds; full `go test -tags=integration ./tests/integration/http -count=1`
  PASS in 118.233 seconds. No production code changed.

## Final-review status

Final human review was approved by the requester on 2026-12-05 ("all good").
The change was consolidated and archived; commit/PR delivery followed the approved
lifecycle. CI then exposed the catalog-ordering assumption above, which was
corrected in test code without changing production behavior. Independent
`portfolio-pr-reviewer` review of the pre-correction diff reported no blocking
findings. Deployment, merge, and any real-table seed/prune execution still
require separate human action.
