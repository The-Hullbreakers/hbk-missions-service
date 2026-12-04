# CHG-0075 tasks

Traceability: requirement -> task -> test path/command -> production files.

## T1 — RED: seed unit tests

- Requirements: REQ-0075-001..005.
- Tests:
  - `tests/unit/seeds/test_season_scenarios.py`: `validate_target` rejects
    non-allowlisted remote names (`hbk-missions`, `hbk-missions-local`,
    `hbk-missions-evidence-stg`, `hbk-users-stg`, typos) and accepts
    `hbk-missions-stg`/`hbk-missions-preview-*`; loopback accepts
    `hbk-missions-local`/`hbk-missions-stg`/preview names and rejects others;
    `is_preview_owned` claims `preview-contract-` SKs only.
  - `tests/unit/seeds/test_season_scenario_transport.py`: `converge_rows`
    merges deletes and conditional puts into shared <=100 batches and commits
    divergent same-key deletes first.
  - `tests/unit/seeds/test_mid_season_calendar_cli.py`: remote `--apply`
    without `--confirm-remote` still exits before AWS; non-allowlisted remote
    table exits before AWS; remote apply on a missing table is rejected
  
  without `create-table`; remote happy path applies with
    `--confirm-remote`; post-apply verify divergence raises `RuntimeError`;
    loopback `--table hbk-missions-local` on a missing table is rejected
    without creation while `hbk-missions-preview-*` is still created.
  - `tests/unit/seeds/test_mid_season_calendar.py`: a desired set without the
    mid-season season row raises `ValueError`.
- Command: `python3 -m unittest discover -s tests/unit/seeds -v`
- Expected RED: `converge_rows`, `is_preview_owned`, the name allowlist and
  the new guards do not exist yet.
- Gate 3-BOUNDARY: scoped technical review after RED, before production edits.

## T2 — GREEN: loader and helpers

- Production files: `scripts/season_scenario_model.py`,
  `scripts/season_scenario_local.py`, `scripts/season_scenario_calendar.py`,
  `scripts/seed_season_scenarios.py`.
- Minimum implementation per design.md.
- Verify: `python3 -m unittest discover -s tests/unit/seeds -v` green;
  `python3 -m unittest discover -s tests/seeds -v` green;
  `bash tools/test-workflow-contract.sh` green; `git diff --check` clean.

## T3 — Documentation gate

- `docs/LOCAL-SEASON-PREVIEWS.md`: allowed destination names per endpoint,
  `preview-contract-` ownership prefix, preview-only loopback creation,
  shared-transaction convergence and its residual bound.

## T4 — BLUE, gates and verification

- BLUE review of touched Python scope (physical lines: seed_season_scenarios
  127, season_scenario_model 98, season_scenario_local 160, calendar 57 —
  cohesive transport/model modules, no speculative layers).
- Security scope review: independent `portfolio-security` pass on the
  uncommitted diff; allowlist shrinks the remote write surface;
  `--confirm-remote`, ambient credentials, read-only users tables and
  no-secret rules are unchanged.
- Coverage/mutation gates: not_applicable — no Go production code.
- Final verify-spec evidence and human review before consolidation and push
  to the PR #13 branch.

## Evidence (2026-12-03)

- T1 RED: `python3 -m unittest discover -s tests/unit/seeds` → 73 tests,
  15 failures + 8 errors, all in the new cases (`converge_rows` ImportError,
  `is_preview_owned` AttributeError, unrestricted `validate_target`,
  `StopIteration` on the missing season row, guard bypasses); every
  pre-existing test still passed.
- T2 GREEN: same suite `OK` (73 tests); `python3 -m unittest discover -s
  tests/seeds` `OK` (24, 1 skipped). One pre-existing fixture updated:
  `test_divergent_preview_owned_row_is_replaced` now uses a realistic
  `preview-contract-` SK per REQ-0075-002.
- T3 docs: `docs/LOCAL-SEASON-PREVIEWS.md` records the allowlist, the
  `preview-contract-` prefix, preview-only loopback creation and the
  shared-transaction bound.
- T4 gates: `bash tools/test-workflow-contract.sh` → `Workflow contract OK`;
  `git diff --check` clean; security scope review by `portfolio-security` —
  no blocking findings; its two low residuals were addressed:
  `subprocess.TimeoutExpired` now surfaces as `RuntimeError` inside
  `AWS.call` (`scripts/seed_aws.py`) so it joins the clean-rejection path,
  and adversarial table names (dots, underscores, trailing newlines) are
  pinned in `test_remote_table_names_are_restricted_to_the_allowlist`.
  `insert_missing` remains as a tested transport primitive alongside
  `delete_rows`; stderr echo in the rejection message was reviewed and
  accepted for an operator tool (AWS CLI does not emit credential material).
