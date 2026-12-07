# CHG-0084 tasks

Traceability: requirement -> task -> test path/command -> production files.

## T1 — RED: seed unit tests

- Requirements: REQ-0084-001..005.
- Tests:
  - `tests/unit/seeds/test_season_scenario_transport.py`:
    `test_active_users_returns_real_handler_names_not_internal_ids`;
    `test_aws_transport_uses_credentials_captured_for_a_remote_users_table`.
  - `tests/unit/seeds/test_mid_season_calendar_cli.py`:
    `test_loopback_can_read_the_real_roster_from_ambient_aws`;
    `--users` cases re-pointed at usernames.
- Command: `python3.13 -m unittest discover -s tests/unit/seeds -v`
- RED evidence (2026-12-07): the three new/updated tests run against
  `origin/staging` production scripts fail — CLI errors on the unknown
  `--users-remote` flag, `TypeError` on the missing `env` parameter, and
  `active_users` returning internal ids — while the remaining 28 tests pass.

## T2 — GREEN: loader helpers (pre-existing implementation, verified)

- Production files: `scripts/seed_season_scenarios.py`,
  `scripts/season_scenario_local.py`, `scripts/seed_aws.py`.
- Implementation landed as commit `861b3f3` on
  `feature/seed-preview-real-usernames`, rebased onto `bc2789e`; the single
  rebase conflict in `seed_season_scenarios.py` was resolved keeping the
  CHG-0077 `catalog_definitions` loader and `user_ids` naming.
- Verify: `python3.13 -m unittest discover -s tests/unit/seeds -v` — 72 tests
  OK; `python3.13 -m unittest discover -s tests/seeds -v` green;
  `bash tools/validate-sdd-change.sh` green.
- Integration fixture repair: `tests/integration/testsupport/preview/seed.go`
  user rows gained `HandlerName` (equal to the previous PK-derived id, so the
  roster is unchanged) after `active_users` switched to `HandlerName`;
  `TestSeasonPreviewJourney` and `TestSeasonScenarioReaders` verified green.

## T3 — Documentation gate

- `docs/LOCAL-SEASON-PREVIEWS.md`: `--users-remote`/`--users-region` usage and
  `HandlerName` roster semantics (commit `861b3f3`).
- `docs/AI-MISSION-CATALOG-AUTHORING.md` (new, L0), `docs/INDEX.md`,
  `seeds/README.md` pointers (commit `d1e7350`).

## T4 — BLUE, gates and final validation

- BLUE review of touched Python/doc scope.
- Security scope review: `portfolio-security` reported no Critical/High; two
  Low findings repaired in scope — `--users-table` is constrained to
  `hbk-users*` names and `AWS_ENDPOINT_URL*` overrides are stripped from the
  captured ambient env so `--users-remote` cannot be silently redirected.
  Remote users reads use ambient AWS CLI credentials behind an explicit flag;
  users tables remain read-only; dummy credentials stay confined to loopback
  destinations; no secrets, IAM, CI or dependency changes.
- Coverage/mutation gates: not_applicable — no Go production code.
- `tools/validate-sdd-change.sh` in the PR; independent
  `portfolio-pr-reviewer` on the diff; final human review before
  consolidation.

## Evidence (2026-12-07)

- T1 RED: the three new seed tests fail against `origin/staging` production
  scripts (unknown `--users-remote` flag, missing `env` parameter,
  `active_users` returning internal ids); remaining 28 pass.
- T2 GREEN: `python3.13 -m unittest discover -s tests/unit/seeds` — 72 tests
  OK; `python3.13 -m unittest discover -s tests/seeds` — 38 tests OK
  (2 skipped); `bash tools/validate-sdd-change.sh` — PASSED (gofmt, vet,
  unit, integration, race, project coverage 90.10%).
- Review repairs: `portfolio-security` (no Critical/High) -> `hbk-users*`
  `--users-table` constraint (REQ-0084-006) and `AWS_ENDPOINT_URL*` stripping
  (REQ-0084-007); `portfolio-pr-reviewer` Critical C1 ->
  `tools/test-mid-season-preview.sh` and `tests/integration/testsupport/
  preview/seed.go` fixtures gained `HandlerName`, verified by running the
  real CI script `bash tools/test-mid-season-preview.sh
  http://127.0.0.1:18000` end-to-end (seed + `TestMidSeasonPreviewCalendar`
  PASS); Lows -> `PVP_DUEL` removed from the authoring guide, `__pycache__/`
  gitignored, `user_ids` renamed to `usernames`.
