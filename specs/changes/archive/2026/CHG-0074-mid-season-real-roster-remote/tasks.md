# CHG-0074 tasks

Traceability: requirement -> task -> test path/command -> production files.

## T1 — RED: seed unit tests

- Requirements: REQ-0074-001..007.
- Tests:
  - `tests/unit/seeds/test_season_scenarios.py`: mid-season builds with one
    user and rejects zero; `plan_load` tolerates foreign rows, marks stale
    preview-owned rows, replaces divergent preview-owned rows and still
    rejects divergent non-preview rows; `validate_target` with an explicit
    table.
  - `tests/unit/seeds/test_season_scenario_transport.py`: `delete_rows`
    batched deletes; `update_mid_season_calendar` honours `allowed_table`.
  - `tests/unit/seeds/test_mid_season_calendar_cli.py`: `--users` roster is
    verified against scanned actives; remote `--apply` without
    `--confirm-remote` exits non-zero before AWS calls.
- Command: `python3 -m unittest discover -s tests/unit/seeds -v`
- Expected RED: `plan_load`, `delete_rows`, `allowed_table` and the new CLI
  arguments do not exist yet.
- Gate 3-BOUNDARY: scoped technical review after RED, before production edits.

## T2 — GREEN: loader and helpers

- Production files: `scripts/seed_season_scenarios.py`,
  `scripts/season_scenario_model.py`, `scripts/season_scenario_local.py`,
  `scripts/season_scenario_calendar.py`.
- Minimum implementation per design.md.
- Verify: `python3 -m unittest discover -s tests/unit/seeds -v` green;
  `python3 -m unittest discover -s tests/seeds -v` and
  `bash tools/test-workflow-contract.sh` green (workflow untouched).

## T3 — Documentation gate

- `docs/LOCAL-SEASON-PREVIEWS.md`: remote usage (`--table`, `--users-table`,
  `--region`, `--confirm-remote`), explicit `--users` rosters, minimum roster
  of one, stale preview-row convergence, foreign-row preservation.

## T4 — BLUE, gates and data application

- BLUE review of touched Python scope.
- Security scope review: remote writes use ambient credentials behind
  `--confirm-remote`; users tables are read-only; no secrets in scripts.
- Coverage/mutation gates: not_applicable — no Go production code.
- Approved data operations (manual verification evidence):
  - Local: `--scenario mid-season --users 019e22cf-5e57-76ba-9447-c3d68079e717 --apply`
  - Staging: `--scenario mid-season --table hbk-missions-stg --users-table hbk-users-staging --region us-east-2 --apply --confirm-remote`
- Final verify-spec evidence and human review before consolidation.

## Evidence (2026-12-03)

- T1 RED: `python3 -m unittest discover -s tests/unit/seeds -v` failed with
  `ImportError: plan_load` / `delete_rows`, 3-tuple unpack errors and the
  `--confirm-remote` guard message absent (4 CLI + model + transport + calendar
  failures), before any production edit.
- T2 GREEN: same suite `OK` (59 tests); `python3 -m unittest discover -s
  tests/seeds -v` `OK` (24, 1 skipped); `bash tools/test-workflow-contract.sh`
  `Workflow contract OK`; `git diff --check` clean.
- T3 docs: `docs/LOCAL-SEASON-PREVIEWS.md` updated; stale offer/definition
  counts corrected to 37/74.
- T4 data operations executed:
  - Local `hbk-missions-preview-mid-season`: `--users
    019e22cf-5e57-76ba-9447-c3d68079e717 --apply` -> `stale=46` (11 leftover
    contracts + 35 credits of generated accounts deleted), `pending=0`; kept
    xChiro's real `seed-*` contract and `PLAYER_*` rows.
  - Staging `hbk-missions-stg`: `--table hbk-missions-stg --users-table
    hbk-users-staging --region us-east-2 --apply --confirm-remote` ->
    `stale=20`, `pending=18`; final state verified by scan: 7 preview contracts,
    one per active member (xChiro, Loco_Dan, ZINVARO, xLacker,
    Suspectedsaturn, Sabu97, Kasike); departed member's contract gone;
    `RANKED_ACK` row preserved. Re-run dry-run reports `pending=0, stale=0`.
- Security scope: remote writes use ambient AWS CLI credentials behind
  `--confirm-remote`; `--users` rosters verified active in `--users-table`;
  no secrets, IAM, CI or dependency changes.
- Coverage/mutation gates: not_applicable — no Go production code.
